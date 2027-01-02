package api

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/security"
)

// The security report (docs/contracts/security.md §17, D-195).

type fixTimesJSON struct {
	Severity string `json:"severity,omitempty"`
	FixDays  *int   `json:"fix_days"`
	Opened   int    `json:"opened"`
	Closed   int    `json:"closed"`
	Fixed    int    `json:"fixed"`
	// Seconds; null = nothing to take the median of.
	FixedMedian   *int64 `json:"fixed_median_seconds"`
	WithTarget    int    `json:"fixed_with_target"`
	InTime        int    `json:"fixed_in_time"`
	Handled       int    `json:"handled"`
	HandledMedian *int64 `json:"handled_median_seconds"`
	Open          int    `json:"open"`
	Overdue       int    `json:"overdue"`
}

func fixTimesResponse(x *security.FixTimes) fixTimesJSON {
	seconds := func(d *time.Duration) *int64 {
		if d == nil {
			return nil
		}
		v := int64(*d / time.Second)
		return &v
	}
	out := fixTimesJSON{Severity: x.Severity, Opened: x.Opened, Closed: x.Closed, Fixed: x.Fixed, FixedMedian: seconds(x.FixedMedian), WithTarget: x.WithTarget, InTime: x.InTime,
		Handled: x.Handled, HandledMedian: seconds(x.HandledMedian), Open: x.Open, Overdue: x.Overdue}
	if x.FixDays > 0 {
		out.FixDays = &x.FixDays
	}
	return out
}

type reportBackupJSON struct {
	LastSuccessAt *string `json:"last_success_at"`
	TestedAt      *string `json:"tested_at"`
	Problem       string  `json:"problem"`
}

// readableBackup is the state of openlog's own backup. nil = the reader may not see the settings of the installation, or nobody makes
// backups that openlog knows of.
func (s *Server) readableBackup(ctx context.Context, p *auth.Principal) (*backup.State, error) {
	if s.installation == nil {
		return nil, nil
	}
	if _, readable, _, err := s.installationAccess(ctx, p); err != nil || !readable {
		return nil, err
	}
	var bs backup.State
	if found, err := s.installation.State(ctx, backup.StateKey, &bs); err != nil || !found || !bs.Enabled {
		return nil, err
	}
	return &bs, nil
}

// reportBackup says when openlog's own backup was last restored as a test.
func (s *Server) reportBackup(ctx context.Context, p *auth.Principal) (*reportBackupJSON, error) {
	bs, err := s.readableBackup(ctx, p)
	if err != nil || bs == nil {
		return nil, err
	}
	return &reportBackupJSON{LastSuccessAt: optTime(bs.LastSuccessAt), TestedAt: optTime(bs.TestLastSuccessAt), Problem: bs.RestoreProblem(s.now())}, nil
}

// securityReport puts the findings, the attacks, the accepted risks and what is watched into one answer. Like the compliance view it reads telemetry too, so it checks the
// permission itself, and it fails as a whole: a report must not leave something out without saying so. It is not in the audit log, as the lists it is made of are not.
func (s *Server) securityReport(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return ae
	}
	days := security.ReportDays[0]
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || !slices.Contains(security.ReportDays, n) {
			return badRequest("days must be 30, 90 or 365")
		}
		days = n
	}
	now := time.Now()
	from := now.Add(-time.Duration(days) * 24 * time.Hour)
	rep, err := s.security.Report(r.Context(), p.OrgID, from)
	if err != nil {
		return err
	}
	cov, states, unmapped, err := s.coverage(r.Context(), sc, p.OrgID, now)
	if err != nil {
		return err
	}
	bak, err := s.reportBackup(r.Context(), p)
	if err != nil {
		return err
	}

	findings := func(list []security.Finding) []findingJSON {
		out := make([]findingJSON, 0, len(list))
		for i := range list {
			out = append(out, findingResponse(&list[i]))
		}
		return out
	}
	fix := make([]fixTimesJSON, 0, len(rep.BySeverity))
	for i := range rep.BySeverity {
		fix = append(fix, fixTimesResponse(&rep.BySeverity[i]))
	}
	attacks := make([]attackJSON, 0, len(rep.AttackList))
	for i := range rep.AttackList {
		attacks = append(attacks, attackResponse(&rep.AttackList[i]))
	}
	exceptions := make([]*securityExceptionJSON, 0, len(rep.Exceptions))
	for i := range rep.Exceptions {
		exceptions = append(exceptions, exceptionResponse(&rep.Exceptions[i]))
	}
	patterns := make([]exceptionPatternJSON, 0, len(rep.Patterns))
	for i := range rep.Patterns {
		patterns = append(patterns, patternResponse(&rep.Patterns[i]))
	}
	blocks := make([]blockJSON, 0, len(rep.Blocks))
	for i := range rep.Blocks {
		blocks = append(blocks, blockResponse(&rep.Blocks[i]))
	}
	seen, rulesOn := 0, 0
	for i := range cov.Hosts {
		if cov.Hosts[i].Missing == 0 {
			seen++
		}
	}
	for i := range cov.Rules {
		if cov.Rules[i].State == security.CoverageOn {
			rulesOn++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"generated_at": formatTime(now), "from": formatTime(from), "to": formatTime(now), "days": days,
		"organization": p.OrgName, "generated_by": map[string]any{"email": p.Email, "api_key_name": p.APIKeyName},
		"findings": map[string]any{"by_status": rep.Summary.ByStatus, "by_severity": rep.Summary.BySeverity, "worst": findings(rep.Worst),
			"overdue_total": rep.Summary.Overdue, "overdue": findings(rep.Overdue)},
		"fix_times":          map[string]any{"by_severity": fix, "total": fixTimesResponse(&rep.All)},
		"attacks":            map[string]any{"total": rep.Attacks.Total, "open": rep.Attacks.Open, "by_severity": rep.Attacks.BySeverity, "items": attacks},
		"exceptions":         map[string]any{"total": rep.ExceptionsN, "items": exceptions},
		"exception_patterns": map[string]any{"total": rep.PatternsN, "items": patterns},
		"blocks":             map[string]any{"total": rep.BlocksN, "items": blocks},
		"compliance":         map[string]any{"frameworks": security.SummarizeCompliance(security.Compliance(states)), "unmapped_open": unmapped},
		"coverage": map[string]any{"areas": cov.Areas, "hosts": len(cov.Hosts), "hosts_fully_seen": seen,
			"rules": len(cov.Rules), "rules_on": rulesOn},
		"backup": bak,
	})
	return nil
}
