// Package reviewer is openlog-reviewer (docs/contracts/security-review.md §11, D-184): it asks openlog for a review that somebody wants, starts
// a tool of the operator's own for it, passes the questions of that tool on to openlog, and gives the answer back. It decides nothing:
// what the tool is told, what it may ask and what becomes of its answer is openlog's.
//
// Layout: config.go (OPENLOG_REVIEWER_*), client.go (the API), runner.go (the loop, one review at a time), questions.go (the questions as an MCP
// server), claude.go (Claude Code), install.go (getting Claude Code from Anthropic), signin.go (its own sign-in), command.go (any other
// program), program.go (how a tool is started).
//
// A hard rule: this program never sees, asks for, stores or passes on a credential of the tool. The person signs in with the tool itself, which
// keeps what it needs in its home directory; nothing here opens those files, and no environment variable leads there.
//
// What the tool reads was partly written by attackers. It is therefore started without anything it could do harm with (claude.go,
// program.go), and what openlog has to keep from it is not within its reach.
package reviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/confine"
)

// Tools.
const (
	ToolClaude  = "claude-code"
	ToolCommand = "command"
)

// Config is parsed from OPENLOG_REVIEWER_* (docs/contracts/config.md "openlog-reviewer").
type Config struct {
	APIURL string
	// Token is the installation's: openlog has the same one. Empty: there is nothing to do.
	Token    string
	Instance string
	LogLevel string
	Poll     time.Duration
	// StateDir is the volume: Claude Code and its own files are in its directory home.
	StateDir string

	Tool string
	// Command is the program of ToolCommand with its arguments. There is no shell.
	Command []string
	// Model is given to Claude Code; "" = its own default.
	Model string
	// Ports are the TCP ports the tool can connect to, where the kernel can limit that.
	Ports    []uint16
	Pressure confine.PressureLimits
}

// LoadConfig reads the environment.
func LoadConfig(getenv func(string) string) (Config, error) {
	var errs []error
	str := func(name, def string) string {
		if v := strings.TrimSpace(getenv(name)); v != "" {
			return v
		}
		return def
	}
	number := func(name string, def, low, high int) int {
		n, err := strconv.Atoi(str(name, strconv.Itoa(def)))
		if err != nil || n < low || n > high {
			errs = append(errs, fmt.Errorf("%s must be a number from %d to %d", name, low, high))
			return def
		}
		return n
	}
	host, _ := os.Hostname()
	c := Config{APIURL: strings.TrimRight(str("OPENLOG_REVIEWER_API_URL", "http://openlog:8080"), "/"), Token: str("OPENLOG_REVIEWER_TOKEN", ""), Instance: str("OPENLOG_REVIEWER_INSTANCE", host),
		LogLevel: str("OPENLOG_LOG_LEVEL", "info"), StateDir: str("OPENLOG_REVIEWER_STATE_DIR", "/var/lib/openlog-reviewer"), Tool: str("OPENLOG_REVIEWER_TOOL", ToolClaude),
		Model: str("OPENLOG_REVIEWER_MODEL", ""), Poll: time.Duration(number("OPENLOG_REVIEWER_POLL_SECONDS", 5, 1, 60)) * time.Second,
		Pressure: confine.PressureLimits{CPU: float64(number("OPENLOG_REVIEWER_MAX_CPU_PRESSURE", 70, 1, 100)), Memory: float64(number("OPENLOG_REVIEWER_MAX_MEMORY_PRESSURE", 10, 1, 100)),
			IO: float64(number("OPENLOG_REVIEWER_MAX_IO_PRESSURE", 50, 1, 100))}}
	if c.Token == "" {
		if f := str("OPENLOG_REVIEWER_TOKEN_FILE", ""); f != "" {
			b, err := os.ReadFile(f)
			if err != nil {
				errs = append(errs, fmt.Errorf("OPENLOG_REVIEWER_TOKEN_FILE: %w", err))
			}
			c.Token = strings.TrimSpace(string(b))
		}
	}
	if u, err := url.Parse(c.APIURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		errs = append(errs, errors.New("OPENLOG_REVIEWER_API_URL must be an http(s) address without credentials"))
	}
	for _, p := range strings.Split(str("OPENLOG_REVIEWER_PORTS", "443"), ",") {
		n, err := strconv.ParseUint(strings.TrimSpace(p), 10, 16)
		if err != nil || n == 0 {
			errs = append(errs, errors.New("OPENLOG_REVIEWER_PORTS must be TCP ports separated by commas"))
			break
		}
		c.Ports = append(c.Ports, uint16(n))
	}
	switch c.Tool {
	case ToolClaude:
	case ToolCommand:
		if err := json.Unmarshal([]byte(str("OPENLOG_REVIEWER_COMMAND", "[]")), &c.Command); err != nil || len(c.Command) == 0 || !filepath.IsAbs(c.Command[0]) {
			errs = append(errs, errors.New(`OPENLOG_REVIEWER_COMMAND must be a JSON list that begins with the full path of a program, such as ["/opt/tool/review","--fast"]`))
		}
	default:
		errs = append(errs, fmt.Errorf("OPENLOG_REVIEWER_TOOL must be %s or %s", ToolClaude, ToolCommand))
	}
	return c, errors.Join(errs...)
}

// home is HOME of the tool.
func (c Config) home() string { return filepath.Join(c.StateDir, "home") }
