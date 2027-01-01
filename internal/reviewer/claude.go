package reviewer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Claude Code, unmodified and as its documentation describes the use in scripts (https://code.claude.com/docs/en/headless). It runs as the person
// signed in to it (signin.go). The flags are from https://code.claude.com/docs/en/cli-reference and need version 2.1.259.
type claudeCode struct {
	home  string
	model string
	ports []uint16
	log   *slog.Logger
	// start is how this program starts itself, for the MCP server.
	self string
}

// outcome is how a tool ended: with an answer, or with the code of why there is none.
type outcome struct {
	Answer json.RawMessage
	Code   string
	Model  string
	Usage  Usage
}

// Codes of why there is no answer. openlog has a text for each; details stay in the log here.
const (
	codeSignedOut = "signed_out"
	codeLimit     = "tool_limit"
	codeFailed    = "tool_failed"
	codeTimeout   = "timeout"
	codeInvalid   = "invalid_answer"
	codeRefused   = "refused"
)

func (c *claudeCode) path() string { return filepath.Join(c.home, ".local", "bin", "claude") }

// maxTurns ends a conversation that does not find an end. openlog's own limits come first.
const maxTurns = 40

// args are the arguments of one review.
func (c *claudeCode) args(w *Work, mcpConfig string) []string {
	args := []string{
		"-p", "--output-format", "json",
		"--json-schema", string(w.AnswerSchema),
		// openlog's text takes the place of the one that makes Claude Code a programmer.
		"--system-prompt", w.System,
		// None of its own tools: no shell, no files, no web.
		"--tools", "",
		// Whatever would need a permission is denied, and nobody is asked.
		"--permission-mode", "dontAsk", "--permission-prompts", "none",
		// No settings of a user or a project, no MCP server but the one below, no skills, no browser.
		"--restricted", "--strict-mcp-config", "--disable-slash-commands", "--no-chrome",
		"--no-session-persistence", "--max-turns", strconv.Itoa(maxTurns),
	}
	if mcpConfig != "" {
		var names []string
		for _, q := range w.Questions {
			names = append(names, "mcp__"+serverName+"__"+q.Name)
		}
		args = append(args, "--mcp-config", mcpConfig, "--allowedTools", strings.Join(names, ","))
	}
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	return args
}

// claudeEnv are its switches (https://code.claude.com/docs/en/env-vars).
var claudeEnv = []string{
	// "@path" in a text would otherwise become the content of that file, and attackers write parts of the text.
	"CLAUDE_CODE_DISABLE_ATTACHMENTS=1",
	"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1", "CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1",
	// Only the questions, and all of them from the start.
	"ENABLE_CLAUDEAI_MCP_SERVERS=false", "ENABLE_TOOL_SEARCH=false",
	// Updates are made by install.go, which checks the signature. This also turns off telemetry and error reports.
	"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1", "DISABLE_AUTOUPDATER=1",
}

func (c *claudeCode) program(dir string, args ...string) program {
	return program{path: c.path(), args: args, env: toolEnv(c.home, dir, claudeEnv...), dir: dir, ports: c.ports}
}

// signedIn asks Claude Code whether somebody is signed in. Only the exit code is looked at: what it prints is about the account.
func (c *claudeCode) signedIn(ctx context.Context) (bool, error) {
	dir, remove, err := workDir()
	if err != nil {
		return false, err
	}
	defer remove()
	cmd := c.program(dir, "auth", "status").command(ctx)
	err = cmd.Run() // standard output and error go nowhere
	if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 {
		return false, nil
	}
	return err == nil, err
}

// run makes one review.
func (c *claudeCode) run(ctx context.Context, w *Work, ask Ask) outcome {
	dir, remove, err := workDir()
	if err != nil {
		c.log.Error("cannot start Claude Code", "err", err)
		return outcome{Code: codeFailed}
	}
	defer remove()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	config := ""
	if len(w.Questions) > 0 {
		socket, err := serveQuestions(ctx, dir, w.Questions, ask, c.log)
		if err == nil {
			config = filepath.Join(dir, "mcp.json")
			b, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{serverName: map[string]any{"type": "stdio", "command": c.self, "args": []string{QuestionsArg, socket}}}})
			err = os.WriteFile(config, b, 0o600)
		}
		if err != nil {
			c.log.Error("cannot offer the questions", "err", err)
			return outcome{Code: codeFailed}
		}
	}
	// The text goes through standard input: arguments can be read by every process of the container.
	stdout, stderr, err := c.program(dir, c.args(w, config)...).run(ctx, w.Prompt)
	return c.read(ctx, stdout, stderr, err)
}

// result is the message of --output-format json.
type result struct {
	Type             string          `json:"type"`
	Subtype          string          `json:"subtype"`
	IsError          bool            `json:"is_error"`
	APIErrorStatus   int             `json:"api_error_status"`
	NumTurns         int             `json:"num_turns"`
	Result           string          `json:"result"`
	StopReason       string          `json:"stop_reason"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	Usage            struct {
		Input         int64 `json:"input_tokens"`
		CacheCreation int64 `json:"cache_creation_input_tokens"`
		CacheRead     int64 `json:"cache_read_input_tokens"`
		Output        int64 `json:"output_tokens"`
	} `json:"usage"`
	ModelUsage map[string]struct {
		Output int64 `json:"outputTokens"`
	} `json:"modelUsage"`
	PermissionDenials []struct {
		Tool string `json:"tool_name"`
	} `json:"permission_denials"`
}

var (
	saysSignedOut = regexp.MustCompile(`(?i)(not logged in|/login|login (expired|reached)|invalid api key|failed to authenticate|authentication|oauth token)`)
	saysLimit     = regexp.MustCompile(`(?i)(hit your .{0,20}limit|usage limit|rate limit|credit balance|overloaded)`)
)

func (c *claudeCode) read(ctx context.Context, stdout []byte, stderr string, err error) outcome {
	if ctx.Err() != nil {
		return outcome{Code: codeTimeout}
	}
	if errors.Is(err, errOutput) {
		c.log.Warn("Claude Code wrote too much")
		return outcome{Code: codeInvalid}
	}
	var r result
	if json.Unmarshal(bytes.TrimSpace(stdout), &r) != nil || r.Type != "result" {
		c.log.Error("Claude Code did not answer", "err", err, "stderr", stderr)
		if saysSignedOut.MatchString(stderr) {
			return outcome{Code: codeSignedOut}
		}
		return outcome{Code: codeFailed}
	}
	out := outcome{Usage: Usage{Requests: r.NumTurns, InputTokens: r.Usage.Input + r.Usage.CacheCreation + r.Usage.CacheRead, CachedTokens: r.Usage.CacheRead, OutputTokens: r.Usage.Output}}
	most := int64(-1)
	for name, u := range r.ModelUsage {
		if u.Output > most || (u.Output == most && name < out.Model) {
			out.Model, most = name, u.Output
		}
	}
	for _, d := range r.PermissionDenials {
		// It could not do it, but it tried: that is worth a line, because something it read may have asked for it.
		c.log.Warn("Claude Code wanted to use a tool it does not have", "tool", clip(d.Tool, 100))
	}
	if len(r.StructuredOutput) > 0 && string(r.StructuredOutput) != "null" && !r.IsError {
		out.Answer = r.StructuredOutput
		return out
	}
	said := forLog([]byte(r.Result))
	switch {
	case r.StopReason == "refusal":
		out.Code = codeRefused
	case r.APIErrorStatus == 401 || r.APIErrorStatus == 403 || (r.IsError && saysSignedOut.MatchString(r.Result)):
		out.Code = codeSignedOut
	case r.APIErrorStatus == 429 || r.APIErrorStatus == 529 || (r.IsError && saysLimit.MatchString(r.Result)):
		out.Code = codeLimit
	case !r.IsError && json.Valid([]byte(strings.TrimSpace(r.Result))) && strings.HasPrefix(strings.TrimSpace(r.Result), "{"):
		out.Answer = json.RawMessage(strings.TrimSpace(r.Result)) // in the right form, though not through the schema; openlog checks it
		return out
	case strings.HasPrefix(r.Subtype, "error_max") || !r.IsError:
		out.Code = codeInvalid
	default:
		out.Code = codeFailed
	}
	c.log.Warn("Claude Code gave no answer that can be used", "code", out.Code, "subtype", clip(r.Subtype, 60), "said", clip(said, 300))
	return out
}
