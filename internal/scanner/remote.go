package scanner

import (
	"context"
	"path/filepath"

	"github.com/onuragtas/openlog/internal/security"
)

// The settings from the console (docs/contracts/scanner.md §2, D-170). Whatever the environment sets wins, and is reported to openlog so
// that the console can say so.

// configure takes over the settings when openlog has others than the engines were made with, and reports whether it did.
func (r *Runner) configure(ctx context.Context, revision string) bool {
	if revision == "" || revision == r.remote || r.identity == nil {
		return false
	}
	c, err := r.client.Config(ctx)
	if err != nil {
		r.log.Warn("cannot read the settings from the console; going on with those it has", "err", err)
		return false
	}
	r.engines, r.remote = newEngines(r.cfg, c), revision
	r.log.Info("settings from the console taken over", "revision", c.Revision) // not their values: one is a token
	return true
}

// newEngines creates the engines of cfg; remote nil = the console's settings are not known.
func newEngines(cfg Config, remote *RemoteConfig) map[string]Engine {
	engines := map[string]Engine{}
	add := func(scan string, e Engine, possible bool) {
		if possible && (cfg.Scans == nil || cfg.Scans[scan]) {
			engines[scan] = e
		}
	}
	rate, ct, templates := cfg.NucleiRate, cfg.CTURL, cfg.TemplatesURL
	if remote != nil {
		if _, own := cfg.Environment["nuclei_rate"]; !own && remote.NucleiRate > 0 {
			rate = remote.NucleiRate
		}
		if _, own := cfg.Environment["nuclei_templates_url"]; !own && remote.NucleiUpdates != nil && !*remote.NucleiUpdates {
			templates = ""
		}
		if _, own := cfg.Environment["ct_url"]; !own && remote.CTURL != "" {
			if ct = remote.CTURL; ct == "off" {
				ct = ""
			}
		}
	}
	add("trivy", &Trivy{Path: cfg.TrivyPath, CacheDir: cfg.CacheDir, WorkDir: cfg.WorkDir}, cfg.TrivyPath != "")
	add("nuclei", &Nuclei{Path: cfg.NucleiPath, Templates: cfg.NucleiTemplates, WorkDir: cfg.WorkDir, Rate: rate,
		Updates: &templateFeed{URL: templates, Builtin: cfg.NucleiTemplates, Dir: filepath.Join(cfg.CacheDir, "nuclei-templates")}}, cfg.NucleiPath != "")
	add("openvas", NewOpenVAS(cfg.OpenVASURL, cfg.OpenVASKey, cfg.OpenVASFeedDir), cfg.OpenVASURL != "")
	gh := githubEngine(cfg, remote)
	add("github", gh, gh != nil)
	add("domain", NewDomain(nil, ct), true)
	add("discovery", NewDiscovery(rate), true)
	return engines
}

// githubEngine is nil without a token. A token from the console is used with the address it was entered for and with no other, so neither
// a changed setting nor a variable of this container can have it sent elsewhere.
func githubEngine(cfg Config, remote *RemoteConfig) Engine {
	if cfg.GitHubURL == "" {
		return nil
	}
	if cfg.GitHubToken != "" {
		return NewGitHub(cfg.GitHubURL, cfg.GitHubToken)
	}
	if remote == nil {
		return nil
	}
	_, own := cfg.Environment["github_api_url"]
	switch x := remote.GitHub; {
	case x.Withheld == security.TokenNotEnrolled:
		return unusable{"GitHub API", "the token in the console is only given to a scanner that was set up with a code from there, not to one with a key from its environment"}
	case x.Withheld != "":
		return unusable{"GitHub API", "openlog cannot read the stored token any more (OPENLOG_SECRETS_KEY changed); enter it again in the console"}
	case x.Token == "":
		return nil
	case own && cfg.GitHubURL != x.APIURL:
		return unusable{"GitHub API", "the token in the console is for " + x.APIURL + ", but OPENLOG_SCANNER_GITHUB_API_URL is another address; it is not sent there"}
	default:
		return NewGitHub(x.APIURL, x.Token)
	}
}

// unusable is an engine that says why it cannot work.
type unusable struct{ name, reason string }

// Status implements Engine.
func (u unusable) Status(context.Context) security.ScannerEngine {
	return security.ScannerEngine{Name: u.name, Error: u.reason}
}

// Scan implements Engine.
func (u unusable) Scan(context.Context, *Job, func(string, int)) ([]security.ResultsFinding, error) {
	return nil, &Incomplete{u.reason}
}
