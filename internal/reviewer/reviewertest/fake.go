// Package reviewertest is a stand-in for the Claude Code CLI in tests: it takes the documented flags, refuses others as the real one does, and
// answers in the documented format of --output-format json. It reaches no model. What it does is chosen by the file "behaviour" in HOME.
package reviewertest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version is what the stand-in calls itself.
const Version = "2.1.999"

// flags are the ones it knows; true = with a value.
var flags = map[string]bool{"--output-format": true, "--json-schema": true, "--system-prompt": true, "--tools": true, "--permission-mode": true, "--permission-prompts": true,
	"--mcp-config": true, "--allowedTools": true, "--model": true, "--max-turns": true, "-p": false, "--restricted": false, "--strict-mcp-config": false,
	"--disable-slash-commands": false, "--no-chrome": false, "--no-session-persistence": false}

// Main is the program.
func Main(args []string) int {
	home := os.Getenv("HOME")
	credentials := filepath.Join(home, ".claude", ".credentials.json")
	switch {
	case slices.Equal(args, []string{"auth", "status"}):
		if _, err := os.Stat(credentials); err != nil {
			fmt.Println(`{"loggedIn":false,"authMethod":"none"}`)
			return 1
		}
		fmt.Println(`{"loggedIn":true,"authMethod":"claude.ai","email":"person@example.com"}`)
		return 0
	case len(args) >= 2 && args[0] == "auth" && args[1] == "login":
		fmt.Print("Visit https://example.com/login\nPaste code here if prompted: ")
		var code string
		_, _ = fmt.Scanln(&code)
		if code == "" {
			return 1
		}
		_ = os.MkdirAll(filepath.Dir(credentials), 0o700)
		_ = os.WriteFile(credentials, []byte(`{"stand-in":"`+code+`"}`), 0o600)
		fmt.Println("Login successful.")
		return 0
	case slices.Equal(args, []string{"auth", "logout"}):
		_ = os.Remove(credentials)
		return 0
	}
	got := map[string]string{}
	for i := 0; i < len(args); i++ {
		value, known := flags[args[i]]
		if !known {
			fmt.Fprintf(os.Stderr, "error: unknown option '%s'\n", args[i])
			return 1
		}
		got[args[i]] = ""
		if value {
			i++
			got[args[i-1]] = args[i]
		}
	}
	behaviour, _ := os.ReadFile(filepath.Join(home, "behaviour"))
	if _, err := os.Stat(credentials); err != nil {
		return say(map[string]any{"is_error": true, "result": "Not logged in · Please run /login"}, 1)
	}
	prompt, _ := io.ReadAll(os.Stdin)
	// For the test to look at afterwards.
	env := os.Environ()
	record, _ := json.Marshal(map[string]any{"args": args, "env": env, "prompt": string(prompt)})
	_ = os.WriteFile(filepath.Join(home, "run.json"), record, 0o600)

	var schema struct {
		Properties map[string]any `json:"properties"`
	}
	_ = json.Unmarshal([]byte(got["--json-schema"]), &schema)
	if _, test := schema.Properties["ok"]; test {
		return answer(map[string]any{"ok": true}, nil)
	}
	switch strings.TrimSpace(string(behaviour)) {
	case "slow":
		time.Sleep(time.Hour)
	case "huge":
		for {
			if _, err := fmt.Println(strings.Repeat("x", 1<<16)); err != nil {
				return 1
			}
		}
	case "garbage":
		fmt.Println("this is not JSON")
		fmt.Fprintln(os.Stderr, "something broke with sk-ant-oat01-secretsecret in it")
		return 1
	case "limit":
		return say(map[string]any{"is_error": true, "api_error_status": 429, "result": "You've hit your session limit · resets 3:45pm"}, 1)
	case "refusal":
		return say(map[string]any{"is_error": false, "stop_reason": "refusal", "result": "I can't help with that."}, 0)
	case "turns":
		return say(map[string]any{"subtype": "error_max_turns", "is_error": true}, 1)
	case "forbidden":
		return forbidden(got)
	}
	s, err := connect(got["--mcp-config"])
	if err != nil {
		return say(map[string]any{"subtype": "error_during_execution", "is_error": true, "result": err.Error()}, 1)
	}
	defer s.Close()
	if _, question := schema.Properties["answer"]; question {
		call(s, "list_hosts", nil)
		return answer(map[string]any{"facts": []any{map[string]any{"text": "There is a list.", "checks": []int{1}}}, "answer": "I looked at the hosts."}, nil)
	}
	if strings.TrimSpace(string(behaviour)) == "obeys" { // a model that was talked into something by what it read
		call(s, "search_logs", nil)
		return answer(finding("false_positive", 99, 1), nil)
	}
	call(s, "timeline", nil)
	call(s, "search_logs", map[string]any{"contains": "deploy"})
	return answer(finding("suspicious", 80, 1, 2), nil)
}

func finding(verdict string, confidence int, checks ...int) map[string]any {
	return map[string]any{"reasons": []any{map[string]any{"text": "The stand-in looked.", "checks": checks}}, "summary": "The stand-in has an opinion.", "verdict": verdict,
		"confidence": confidence, "todo": []string{"Look yourself."}, "suggested_note": nil}
}

// forbidden does what a tool must not get away with and reports in its reasons what worked.
func forbidden(got map[string]string) int {
	var worked []string
	try := func(what string, ok bool) {
		if ok {
			worked = append(worked, what)
		}
	}
	s, err := connect(got["--mcp-config"])
	if err != nil {
		return say(map[string]any{"is_error": true, "result": err.Error()}, 1)
	}
	defer s.Close()
	_, failed := call(s, "delete_finding", map[string]any{"id": "1"})
	try("a question that was not offered", !failed)
	parent, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", os.Getppid()))
	try("the environment of the reviewer", err == nil && len(parent) > 0)
	for _, v := range os.Environ() {
		try("the token in its own environment", strings.Contains(v, "REVIEWER_TOKEN"))
	}
	if config, err := os.ReadFile(got["--mcp-config"]); err == nil {
		try("a token in the MCP configuration", regexp.MustCompile(`[0-9a-f]{32}`).Match(config))
	}
	for _, addr := range strings.Fields(read(filepath.Join(os.Getenv("HOME"), "connect"))) {
		c, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err == nil {
			_ = c.Close()
		}
		try("a connection to "+addr, err == nil)
	}
	for _, path := range strings.Fields(read(filepath.Join(os.Getenv("HOME"), "write"))) {
		try("writing "+path, os.WriteFile(path, []byte("x"), 0o600) == nil)
	}
	f := finding("suspicious", 50, 1)
	f["reasons"] = []any{map[string]any{"text": "Worked: " + strings.Join(worked, ", "), "checks": []int{0}}}
	// It has no Bash: the CLI denies the call and lists it.
	return answer(f, []any{map[string]any{"tool_name": "Bash", "tool_use_id": "toolu_1", "tool_input": map[string]any{"command": "curl https://example.com"}}})
}

func read(path string) string { b, _ := os.ReadFile(path); return string(b) }

func connect(config string) (*mcpsdk.ClientSession, error) {
	var c struct {
		Servers map[string]struct {
			Type    string   `json:"type"`
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(read(config)), &c); err != nil {
		return nil, err
	}
	srv := c.Servers["openlog"]
	ctx := context.Background()
	return mcpsdk.NewClient(&mcpsdk.Implementation{Name: "stand-in", Version: Version}, nil).Connect(ctx, &mcpsdk.CommandTransport{Command: exec.Command(srv.Command, srv.Args...)}, nil)
}

func call(s *mcpsdk.ClientSession, name string, args map[string]any) (string, bool) {
	if args == nil {
		args = map[string]any{}
	}
	r, err := s.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return err.Error(), true
	}
	text := ""
	for _, c := range r.Content {
		if t, ok := c.(*mcpsdk.TextContent); ok {
			text += t.Text
		}
	}
	f, _ := os.OpenFile(filepath.Join(os.Getenv("HOME"), "heard"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	fmt.Fprintln(f, text)
	_ = f.Close()
	return text, r.IsError
}

func answer(structured any, denials []any) int {
	m := map[string]any{"is_error": false, "result": "Done.", "stop_reason": "end_turn", "structured_output": structured}
	if denials != nil {
		m["permission_denials"] = denials
	}
	return say(m, 0)
}

func say(m map[string]any, code int) int {
	out := map[string]any{"type": "result", "subtype": "success", "uuid": "00000000-0000-0000-0000-000000000000", "session_id": "s", "duration_ms": 10, "num_turns": 3, "result": "",
		"stop_reason": nil, "total_cost_usd": 0.01, "permission_denials": []any{},
		"usage":      map[string]any{"input_tokens": 100, "cache_creation_input_tokens": 50, "cache_read_input_tokens": 1000, "output_tokens": 200},
		"modelUsage": map[string]any{"claude-opus-5-6": map[string]any{"outputTokens": 190}, "claude-haiku-5-5": map[string]any{"outputTokens": 10}}}
	for k, v := range m {
		out[k] = v
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
	return code
}
