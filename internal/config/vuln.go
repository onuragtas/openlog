package config

import (
	"fmt"
	"strings"
	"time"
)

// Vuln configures vulnerability matching (openlog-api, D-142).
type Vuln struct {
	// Enabled offers /api/v1/vulnerabilities/* and runs the matcher on the api leader
	// (OPENLOG_VULN_ENABLED; postgres auth mode only).
	Enabled bool
	// AppsEnabled also matches the libraries the language agents report (OPENLOG_VULN_APPS_ENABLED, D-164).
	AppsEnabled bool
	// FeedURL is where the OSV ecosystem exports are downloaded from (OPENLOG_VULN_FEED_URL). "off"
	// (empty here) disables the download: the installation fills the catalog itself, which is what an air-gapped
	// one does, and matching still runs against what is stored.
	FeedURL string
	// KEVURL and EPSSURL are the feeds that order the findings (OPENLOG_VULN_KEV_URL, OPENLOG_VULN_EPSS_URL, D-159);
	// "off" (empty here) disables each on its own.
	KEVURL  string
	EPSSURL string
	// FeedTimeout bounds one download (OPENLOG_VULN_FEED_TIMEOUT).
	FeedTimeout time.Duration
	// SyncInterval is how often the feed is downloaded (OPENLOG_VULN_SYNC_INTERVAL).
	SyncInterval time.Duration
	// MatchInterval is how often hosts are matched again (OPENLOG_VULN_MATCH_INTERVAL).
	MatchInterval time.Duration
}

func loadVuln(p *parser) Vuln {
	return Vuln{
		Enabled:       p.bool("OPENLOG_VULN_ENABLED", true),
		AppsEnabled:   p.bool("OPENLOG_VULN_APPS_ENABLED", true),
		FeedURL:       feedURL(p, "OPENLOG_VULN_FEED_URL", "https://osv-vulnerabilities.storage.googleapis.com"),
		KEVURL:        feedURL(p, "OPENLOG_VULN_KEV_URL", "https://raw.githubusercontent.com/cisagov/kev-data/develop/known_exploited_vulnerabilities.json"),
		EPSSURL:       feedURL(p, "OPENLOG_VULN_EPSS_URL", "https://epss.empiricalsecurity.com/epss_scores-current.csv.gz"),
		FeedTimeout:   p.duration("OPENLOG_VULN_FEED_TIMEOUT", 10*time.Minute),
		SyncInterval:  p.duration("OPENLOG_VULN_SYNC_INTERVAL", 12*time.Hour),
		MatchInterval: p.duration("OPENLOG_VULN_MATCH_INTERVAL", time.Hour),
	}
}

// feedURL reads a feed's URL, or "" when it is "off". Leaving the variable empty cannot mean that: an empty value is an unset
// one everywhere in this configuration, and docker-compose.yml passes every variable nobody set as empty.
func feedURL(p *parser, name, def string) string {
	if v := p.str(name, def); !strings.EqualFold(v, "off") {
		return v
	}
	return ""
}

func (c Config) validateVuln() []error {
	var errs []error
	v := c.Vuln
	for _, f := range []struct{ name, url string }{
		{"OPENLOG_VULN_FEED_URL", v.FeedURL}, {"OPENLOG_VULN_KEV_URL", v.KEVURL}, {"OPENLOG_VULN_EPSS_URL", v.EPSSURL}} {
		if f.url != "" && !strings.HasPrefix(f.url, "http://") && !strings.HasPrefix(f.url, "https://") {
			errs = append(errs, fmt.Errorf("%s: must be an http(s) URL or off, got %q", f.name, f.url))
		}
	}
	if v.FeedTimeout < time.Minute || v.FeedTimeout > time.Hour {
		errs = append(errs, fmt.Errorf("OPENLOG_VULN_FEED_TIMEOUT: must be between 1m and 1h, got %s", v.FeedTimeout))
	}
	if v.SyncInterval < time.Hour || v.SyncInterval > 168*time.Hour {
		errs = append(errs, fmt.Errorf("OPENLOG_VULN_SYNC_INTERVAL: must be between 1h and 168h, got %s", v.SyncInterval))
	}
	if v.MatchInterval < 5*time.Minute || v.MatchInterval > 24*time.Hour {
		errs = append(errs, fmt.Errorf("OPENLOG_VULN_MATCH_INTERVAL: must be between 5m and 24h, got %s", v.MatchInterval))
	}
	return errs
}
