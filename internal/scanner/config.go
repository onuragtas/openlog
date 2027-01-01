// Package scanner is openlog-scanner (docs/contracts/scanner.md, D-162): it asks openlog for the scan that is due, runs it and sends
// back what it found. It decides nothing about targets, time or schedule, opens no port that others can reach, and knows no database.
//
// Layout: config.go (OPENLOG_SCANNER_*), identity.go (its key and the code it gets it for), client.go (the API), remote.go (settings from the
// console), runner.go (the loop, one scan at a time), internal/confine (when not to, and what its programs cannot open),
// proxy.go (the only way out for programs that resolve names themselves), and one file per scan: trivy.go, nuclei.go, openvas.go,
// github.go, domain.go, discovery.go.
//
// Everything a scan reads was written by the machine that was scanned. The programs run with an environment of their own, without the
// API key, and what they print is bounded before it is parsed.
package scanner

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/confine"
)

// Config is parsed from OPENLOG_SCANNER_* (docs/contracts/config.md "openlog-scanner").
type Config struct {
	APIURL string
	// APIKey is the key from the environment. Without one the scanner uses what it got for a code (identity.go).
	APIKey string
	// EnrollCode is a one-time code to exchange for a key; StateDir is where that key is kept.
	EnrollCode string
	StateDir   string
	// Environment are the settings that the environment has and the console therefore does not decide, as they are reported to openlog:
	// with their value, or without it when they are secret.
	Environment  map[string]string
	Instance     string
	LogLevel     string
	PollInterval time.Duration
	// Scans limits what this scanner offers; empty = everything it is able to do.
	Scans map[string]bool
	// WorkDir is for temporary files, CacheDir for Trivy's vulnerability database.
	WorkDir, CacheDir string
	// AliveFile is touched while the loop turns; `openlog-scanner -healthcheck` reads it.
	AliveFile string

	TrivyPath       string
	NucleiPath      string
	NucleiTemplates string
	// TemplatesURL is where newer templates come from, "" = nowhere (templates.go).
	TemplatesURL string
	// NucleiRate is requests per second.
	NucleiRate int

	OpenVASURL     string
	OpenVASKey     string
	OpenVASFeedDir string

	GitHubURL   string
	GitHubToken string
	CTURL       string // "" = certificate logs are not asked

	Pressure confine.PressureLimits
}

// LoadConfig parses the configuration. A secret NAME can be given as a file, NAME_FILE.
func LoadConfig(getenv func(string) string) (Config, error) {
	var errs []error
	str := func(name, def string) string {
		if v := strings.TrimSpace(getenv(name)); v != "" {
			return v
		}
		return def
	}
	secret := func(name string) string {
		v, file := str(name, ""), str(name+"_FILE", "")
		if v != "" || file == "" {
			return v
		}
		b, err := os.ReadFile(file)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s_FILE: %w", name, err))
		}
		return strings.TrimSpace(string(b))
	}
	number := func(name string, def, low, high int) int {
		v := str(name, "")
		if v == "" {
			return def
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < low || n > high {
			errs = append(errs, fmt.Errorf("%s: must be between %d and %d, got %q", name, low, high, v))
			return def
		}
		return n
	}
	webURL := func(name, def string, required bool) string {
		v := strings.TrimRight(str(name, def), "/")
		if v == "" || v == "off" {
			if required {
				errs = append(errs, fmt.Errorf("%s is required", name))
			}
			return ""
		}
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			errs = append(errs, fmt.Errorf("%s: must be an http(s) address without credentials, query or fragment", name))
		}
		return v
	}
	host, _ := os.Hostname()
	c := Config{
		APIURL: webURL("OPENLOG_SCANNER_API_URL", "", true), APIKey: secret("OPENLOG_SCANNER_API_KEY"), Instance: str("OPENLOG_SCANNER_INSTANCE", host),
		LogLevel: str("OPENLOG_LOG_LEVEL", "info"), WorkDir: str("OPENLOG_SCANNER_WORK_DIR", os.TempDir()), CacheDir: str("OPENLOG_SCANNER_CACHE_DIR", os.TempDir()),
		AliveFile: str("OPENLOG_SCANNER_ALIVE_FILE", os.TempDir()+"/openlog-scanner-alive"),
		TrivyPath: str("OPENLOG_SCANNER_TRIVY_PATH", ""), NucleiPath: str("OPENLOG_SCANNER_NUCLEI_PATH", ""), NucleiTemplates: str("OPENLOG_SCANNER_NUCLEI_TEMPLATES", ""),
		TemplatesURL: webURL("OPENLOG_SCANNER_NUCLEI_TEMPLATES_URL", DefaultTemplatesURL, false),
		NucleiRate:   number("OPENLOG_SCANNER_NUCLEI_RATE", 30, 1, 500),
		OpenVASURL:   webURL("OPENLOG_SCANNER_OPENVAS_URL", "", false), OpenVASKey: secret("OPENLOG_SCANNER_OPENVAS_API_KEY"),
		OpenVASFeedDir: str("OPENLOG_SCANNER_OPENVAS_FEED_DIR", ""),
		GitHubURL:      webURL("OPENLOG_SCANNER_GITHUB_API_URL", "https://api.github.com", false), GitHubToken: secret("OPENLOG_SCANNER_GITHUB_TOKEN"),
		CTURL: webURL("OPENLOG_SCANNER_CT_URL", "https://crt.sh", false),
		Pressure: confine.PressureLimits{Setting: "OPENLOG_SCANNER_PRESSURE_REQUIRED", CPU: float64(number("OPENLOG_SCANNER_MAX_CPU_PRESSURE", 40, 1, 100)), Memory: float64(number("OPENLOG_SCANNER_MAX_MEMORY_PRESSURE", 5, 1, 100)),
			IO: float64(number("OPENLOG_SCANNER_MAX_IO_PRESSURE", 30, 1, 100)), Required: str("OPENLOG_SCANNER_PRESSURE_REQUIRED", "true") != "false"},
	}
	c.PollInterval = time.Duration(number("OPENLOG_SCANNER_POLL_SECONDS", 60, 5, 3600)) * time.Second
	c.EnrollCode, c.StateDir = secret("OPENLOG_SCANNER_ENROLL_CODE"), str("OPENLOG_SCANNER_STATE_DIR", "/var/lib/openlog-scanner")
	c.Environment = map[string]string{}
	for key, name := range map[string]string{"scans": "OPENLOG_SCANNER_SCANS", "nuclei_rate": "OPENLOG_SCANNER_NUCLEI_RATE", "ct_url": "OPENLOG_SCANNER_CT_URL",
		"nuclei_templates_url": "OPENLOG_SCANNER_NUCLEI_TEMPLATES_URL", "github_api_url": "OPENLOG_SCANNER_GITHUB_API_URL"} {
		if v := str(name, ""); v != "" {
			c.Environment[key] = v
		}
	}
	for key, v := range map[string]string{"api_key": c.APIKey, "github_token": c.GitHubToken} {
		if v != "" {
			c.Environment[key] = ""
		}
	}
	if c.Instance == "" {
		c.Instance = "scanner"
	}
	if v := str("OPENLOG_SCANNER_SCANS", ""); v != "" {
		c.Scans = map[string]bool{}
		for _, name := range strings.Split(v, ",") {
			switch name = strings.TrimSpace(name); name {
			case "trivy", "nuclei", "openvas", "github", "domain", "discovery":
				c.Scans[name] = true
			default:
				errs = append(errs, fmt.Errorf("OPENLOG_SCANNER_SCANS: unknown scan %q", name))
			}
		}
	}
	return c, errors.Join(errs...)
}
