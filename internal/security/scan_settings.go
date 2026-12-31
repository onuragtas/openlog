package security

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// openlog-scanner (docs/contracts/scanner.md, D-162): this file and the scan_*.go files next to it are the server's side. The server
// decides what is scanned, when and for how long; the scanner only asks for the scan that is due and sends what it found.

// ConsentVersion is the text an administrator agrees to before anything is scanned (scanner.md §2). Raise it when the text says more
// than before: scanning then stops until somebody agrees again.
const ConsentVersion = 1

// ScanSettings are the scanner settings of one organization.
type ScanSettings struct {
	Enabled        bool
	ConsentVersion int // 0 = nobody agreed
	ConsentEmail   string
	ConsentAt      *time.Time
	// WindowStart and WindowEnd are minutes of the day in Timezone; an end at or before the start is on the next day.
	WindowStart, WindowEnd int
	// WindowDays are the days the window starts on, 0 = Sunday.
	WindowDays []int
	Timezone   string
	// MaxMinutes bounds one scan.
	MaxMinutes int
	// MinQoD hides OpenVAS results of a lower quality of detection.
	MinQoD int
	// SourceAddresses are what hosts see the scanner come from (scanner.md §6).
	SourceAddresses []string
}

// DefaultScanSettings are used until an organization changes them.
func DefaultScanSettings() *ScanSettings {
	return &ScanSettings{WindowStart: 60, WindowEnd: 360, WindowDays: []int{0, 1, 2, 3, 4, 5, 6}, Timezone: "UTC", MaxMinutes: 120, MinQoD: 70, SourceAddresses: []string{}}
}

// active reports whether scans may run. An older consent does not cover what a newer text says.
func (x *ScanSettings) active() bool { return x.Enabled && x.ConsentVersion >= ConsentVersion }

const scanSettingsColumns = `enabled, consent_version, consent_email, consent_at, window_start, window_end, window_days, timezone, max_minutes, min_qod, source_addresses`

func scanScanSettings(row pgx.Row) (*ScanSettings, error) {
	x := DefaultScanSettings()
	err := row.Scan(&x.Enabled, &x.ConsentVersion, &x.ConsentEmail, &x.ConsentAt, &x.WindowStart, &x.WindowEnd, &x.WindowDays, &x.Timezone, &x.MaxMinutes,
		&x.MinQoD, &x.SourceAddresses)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultScanSettings(), nil
	}
	return x, err
}

// ScanSettings returns the organization's scanner settings.
func (s *Store) ScanSettings(ctx context.Context, orgID string) (*ScanSettings, error) {
	return scanScanSettings(s.pool.QueryRow(ctx, `SELECT `+scanSettingsColumns+` FROM security_scan_settings WHERE org_id = $1`, orgID))
}

func (x *ScanSettings) normalize() error {
	if x.WindowStart < 0 || x.WindowStart > 1439 || x.WindowEnd < 0 || x.WindowEnd > 1439 {
		return invalid("window", "start and end must be times of the day")
	}
	x.WindowDays = slices.Clone(x.WindowDays)
	slices.Sort(x.WindowDays)
	x.WindowDays = slices.Compact(x.WindowDays)
	if len(x.WindowDays) == 0 || x.WindowDays[0] < 0 || x.WindowDays[len(x.WindowDays)-1] > 6 {
		return invalid("window.days", "must be one or more of 0 (Sunday) to 6")
	}
	if x.Timezone == "" {
		x.Timezone = "UTC"
	}
	if _, err := time.LoadLocation(x.Timezone); err != nil || x.Timezone == "Local" {
		return invalid("window.timezone", "unknown IANA time zone")
	}
	if x.MaxMinutes < 5 || x.MaxMinutes > 720 {
		return invalid("max_minutes", "must be between 5 and 720")
	}
	if x.MinQoD < 0 || x.MinQoD > 100 {
		return invalid("min_qod", "must be between 0 and 100")
	}
	if len(x.SourceAddresses) > 4 {
		return invalid("source_addresses", "at most 4")
	}
	out := make([]string, 0, len(x.SourceAddresses))
	for _, v := range x.SourceAddresses {
		a, err := netip.ParseAddr(strings.TrimSpace(v))
		if err != nil || a.Zone() != "" {
			return invalid("source_addresses", "%q must be one IP address; a range would excuse other machines too", v)
		}
		a = a.Unmap()
		if a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() || a.IsLinkLocalUnicast() {
			return invalid("source_addresses", "%s is not an address a host can see the scanner come from", a)
		}
		out = append(out, a.String())
	}
	slices.Sort(out)
	x.SourceAddresses = slices.Compact(out)
	return nil
}

// UpdateScanSettings replaces the scanner settings. consent is the version of the text the person agreed to with this request; it is
// needed to switch scanning on, once per version of the text.
func (s *Store) UpdateScanSettings(ctx context.Context, orgID string, in ScanSettings, consent int, a Actor) (*ScanSettings, error) {
	if err := in.normalize(); err != nil {
		return nil, err
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO security_scan_settings (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			return err
		}
		old, err := scanScanSettings(tx.QueryRow(ctx, `SELECT `+scanSettingsColumns+` FROM security_scan_settings WHERE org_id = $1 FOR UPDATE`, orgID))
		if err != nil {
			return err
		}
		agreed := consent == ConsentVersion && nullID(a.UserID) != nil && old.ConsentVersion < ConsentVersion
		if in.Enabled && !agreed && old.ConsentVersion < ConsentVersion {
			return invalid("consent_version", "agree to version %d of the text about what a scan does first", ConsentVersion)
		}
		b := &pgx.Batch{}
		if agreed { // first: the table refuses enabled without it
			b.Queue(`UPDATE security_scan_settings SET consent_version = $2, consent_by = $3, consent_email = $4, consent_at = $5 WHERE org_id = $1`,
				orgID, consent, nullID(a.UserID), a.Email, now)
			audit(b, orgID, a, "security.scanner.consent", "security_scanner", "", map[string]any{"version": consent})
		}
		b.Queue(`UPDATE security_scan_settings SET enabled = $2, window_start = $3, window_end = $4, window_days = $5, timezone = $6, max_minutes = $7,
			min_qod = $8, source_addresses = $9, updated_by = $10, updated_at = $11 WHERE org_id = $1`, orgID, in.Enabled, in.WindowStart, in.WindowEnd,
			in.WindowDays, in.Timezone, in.MaxMinutes, in.MinQoD, in.SourceAddresses, nullID(a.UserID), now)
		if !in.Enabled {
			// Nothing is expected any more, and a scan that runs stops at its next heartbeat.
			b.Queue(`UPDATE security_scan_scopes SET next_due_at = NULL WHERE org_id = $1 AND scanner LIKE 'openlog-%'`, orgID)
			b.Queue(`UPDATE security_scan_jobs SET cancel_reason = 'scanning was switched off' WHERE org_id = $1 AND status = 'running' AND cancel_reason = ''`, orgID)
		}
		audit(b, orgID, a, "security.scanner.settings.update", "security_scanner", "", map[string]any{"enabled": in.Enabled, "window_start": in.WindowStart,
			"window_end": in.WindowEnd, "window_days": in.WindowDays, "timezone": in.Timezone, "max_minutes": in.MaxMinutes, "min_qod": in.MinQoD,
			"source_addresses": in.SourceAddresses})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.ScanSettings(ctx, orgID)
}

// windowEnd returns when the time window that is open at now closes; false when none is open. The window of a day is evaluated in the
// organization's time zone, so a clock change moves it with the clock on the wall.
func (x *ScanSettings) windowEnd(now time.Time) (time.Time, bool) {
	loc, err := time.LoadLocation(x.Timezone)
	if err != nil {
		return time.Time{}, false
	}
	local := now.In(loc)
	for _, back := range []int{0, 1} { // the window that started today, or yesterday and lasts past midnight
		y, m, d := local.AddDate(0, 0, -back).Date()
		start := time.Date(y, m, d, 0, x.WindowStart, 0, 0, loc)
		end := time.Date(y, m, d, 0, x.WindowEnd, 0, 0, loc)
		if x.WindowEnd <= x.WindowStart {
			end = time.Date(y, m, d+1, 0, x.WindowEnd, 0, 0, loc)
		}
		if slices.Contains(x.WindowDays, int(start.Weekday())) && !now.Before(start) && now.Before(end) {
			if x.WindowStart == x.WindowEnd && slices.Contains(x.WindowDays, int(end.Weekday())) {
				end = end.AddDate(0, 0, 1) // the next day's follows without a gap: a scan need not stop at its start
			}
			return end.UTC(), true
		}
	}
	return time.Time{}, false
}

// ScanTarget is something an administrator allowed the scanner to look at.
type ScanTarget struct {
	ID           string
	Kind         string
	Ref          string // host.id, domain, image reference, or GitHub owner[/repository]
	Name         string
	Address      string // kind host
	Options      ScanOptions
	Enabled      bool
	IntervalDays int
	VerifyToken  string
	VerifyMethod string
	VerifiedAt   *time.Time
	VerifyError  string
	CreatedBy    string
	CreatedAt    time.Time
	Checks       []ScanCheck
}

// ScanOptions are what an administrator can tell about a target.
type ScanOptions struct {
	// ExpectedIssuers are the certificate authorities of a domain; certificates of others are findings.
	ExpectedIssuers []string `json:"expected_issuers,omitempty"`
	// DKIMSelectors are looked up in addition to common ones, and have to exist.
	DKIMSelectors []string `json:"dkim_selectors,omitempty"`
}

// ScanCheck is one scan of a target and how it last went.
type ScanCheck struct {
	Scan           string
	NextRunAt      time.Time
	Requested      bool
	LastStatus     string
	LastFinishedAt *time.Time
	LastCompleteAt *time.Time
}

// Limits of the scanner. MaxScanTargets keeps a week of nights long enough to look at each target once.
const (
	MaxScanTargets  = 100
	maxOptionValues = 20
)

// ScannerName is the source of the findings of a scan. The prefix is reserved: only a scan that openlog handed out may report under it.
func ScannerName(scan string) string { return ReservedScannerPrefix + scan }

// ReservedScannerPrefix begins the names of openlog's own scans.
const ReservedScannerPrefix = "openlog-"

func (o *ScanOptions) normalize(kind string) error {
	if kind != scantarget.KindDomain {
		*o = ScanOptions{}
		return nil
	}
	clean := func(field string, in []string, ok func(string) bool) ([]string, error) {
		var out []string
		for _, v := range in {
			if v = oneLine(v, 300); v == "" {
				continue
			}
			if !ok(v) {
				return nil, invalid(field, "%q is not valid", v)
			}
			if !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
		if len(out) > maxOptionValues {
			return nil, invalid(field, "at most %d", maxOptionValues)
		}
		return out, nil
	}
	var err error
	if o.ExpectedIssuers, err = clean("options.expected_issuers", o.ExpectedIssuers, func(v string) bool { return len(v) >= 3 && len(v) <= 100 }); err != nil {
		return err
	}
	o.DKIMSelectors, err = clean("options.dkim_selectors", o.DKIMSelectors, func(v string) bool {
		return len(v) <= 63 && strings.Trim(strings.ToLower(v), "abcdefghijklmnopqrstuvwxyz0123456789-_.") == ""
	})
	return err
}
