package security

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"
)

// The security report (docs/contracts/security.md §17, D-195): what is open, what was attacked and how fast findings were fixed in a period.

// ReportDays are the periods a report can cover. Resolved findings are kept for 400 days, so a year is complete.
var ReportDays = []int{30, 90, 365}

// Bounds of the lists of a report. Each says how many there are in total.
const (
	reportWorst    = 15
	reportOverdue  = 15
	reportAttacks  = 15
	reportAccepted = 50
	reportBlocks   = 50
)

// notAFix are the rules about what openlog sees. Such a finding ends when openlog sees again, or when a host is forgotten; counting that as a fix
// would flatter the numbers.
var notAFix = append(slices.Sorted(maps.Keys(blindness)), RuleHostSilent, builtinPrefix+"build-reports-stopped", builtinPrefix+"dmarc-mailbox-unreadable")

// FixTimes counts the findings of one severity, or of all of them (Severity ""). A finding is counted as it is now, from its last opening.
type FixTimes struct {
	Severity string
	// FixDays is the fix target in days, 0 = none.
	FixDays int
	// Opened and Closed are those of the period. Closed is Fixed, Handled, and what ended because openlog sees again (notAFix).
	Opened int
	Closed int
	// Fixed: a problem that openlog itself no longer saw.
	Fixed       int
	FixedMedian *time.Duration
	// WithTarget are the fixed ones whose severity has a target, InTime those of them that were fixed before it.
	WithTarget int
	InTime     int
	// Handled: a person closed it. openlog did not check that anything changed.
	Handled       int
	HandledMedian *time.Duration
	// Open and Overdue are of now, whatever the period.
	Open    int
	Overdue int
}

// fixedExpr and handledExpr split the findings that were closed since $2.
const (
	closedExpr  = `f.status = 'resolved' AND f.resolved_at >= $2`
	handledExpr = closedExpr + ` AND f.resolve_reason = 'manual'`
	fixedExpr   = closedExpr + ` AND f.resolve_reason = 'fixed' AND f.kind = 'state' AND f.source <> '` + SourcePipeline + `' AND NOT (f.rule_id = ANY($3))`
	openFor     = `extract(epoch FROM f.resolved_at - f.opened_at)::float8`
)

// FixTimes returns a row for each severity, most severe first, and one for all of them together. It reads every finding of the organization once.
func (s *Store) FixTimes(ctx context.Context, orgID string, from time.Time) (bySeverity []FixTimes, all FixTimes, err error) {
	set, err := s.Settings(ctx, orgID)
	if err != nil {
		return nil, all, err
	}
	bySeverity = make([]FixTimes, len(Severities))
	for i, sev := range Severities {
		bySeverity[i] = FixTimes{Severity: sev, FixDays: set.FixDays[sev]}
	}
	rows, err := s.pool.Query(ctx, `SELECT coalesce(f.severity, ''), count(*) FILTER (WHERE f.opened_at >= $2), count(*) FILTER (WHERE `+closedExpr+`),
			count(*) FILTER (WHERE `+fixedExpr+`), percentile_cont(0.5) WITHIN GROUP (ORDER BY `+openFor+`) FILTER (WHERE `+fixedExpr+`),
			count(*) FILTER (WHERE `+fixedExpr+` AND `+dueExpr+` IS NOT NULL), count(*) FILTER (WHERE `+fixedExpr+` AND f.resolved_at <= `+dueExpr+`),
			count(*) FILTER (WHERE `+handledExpr+`), percentile_cont(0.5) WITHIN GROUP (ORDER BY `+openFor+`) FILTER (WHERE `+handledExpr+`),
			count(*) FILTER (WHERE `+statusExpr+` IN ('open', 'acknowledged')), count(*) FILTER (WHERE `+overdueExpr+`)
		FROM security_findings f LEFT JOIN security_settings s ON s.org_id = f.org_id WHERE f.org_id = $1 GROUP BY GROUPING SETS ((f.severity), ())`,
		orgID, from, notAFix)
	if err != nil {
		return nil, all, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			x              FixTimes
			fixed, handled *float64
		)
		if err := rows.Scan(&x.Severity, &x.Opened, &x.Closed, &x.Fixed, &fixed, &x.WithTarget, &x.InTime, &x.Handled, &handled, &x.Open, &x.Overdue); err != nil {
			return nil, all, err
		}
		x.FixDays, x.FixedMedian, x.HandledMedian = set.FixDays[x.Severity], secondsOf(fixed), secondsOf(handled)
		if x.Severity == "" {
			all = x
		} else if i := slices.Index(Severities, x.Severity); i >= 0 {
			bySeverity[i] = x
		}
	}
	return bySeverity, all, rows.Err()
}

// DayCount is how many findings opened and were fixed on a day (UTC). Both count as FixTimes does.
type DayCount struct {
	Day           time.Time
	Opened, Fixed int
}

// FindingDays returns the last days days, oldest first, today included.
func (s *Store) FindingDays(ctx context.Context, orgID string, days int) ([]DayCount, error) {
	first := s.clock().Truncate(24*time.Hour).AddDate(0, 0, 1-days)
	out := make([]DayCount, days)
	for i := range out {
		out[i].Day = first.AddDate(0, 0, i)
	}
	rows, err := s.pool.Query(ctx, `SELECT d, sum(opened)::int, sum(fixed)::int FROM (
			SELECT date_trunc('day', f.opened_at AT TIME ZONE 'UTC') AS d, 1 AS opened, 0 AS fixed FROM security_findings f WHERE f.org_id = $1 AND f.opened_at >= $2
			UNION ALL
			SELECT date_trunc('day', f.resolved_at AT TIME ZONE 'UTC'), 0, 1 FROM security_findings f WHERE f.org_id = $1 AND `+fixedExpr+`) x GROUP BY d`, orgID, first, notAFix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var day time.Time
		var opened, fixed int
		if err := rows.Scan(&day, &opened, &fixed); err != nil {
			return nil, err
		}
		if i := int(day.Sub(first) / (24 * time.Hour)); i >= 0 && i < days {
			out[i].Opened, out[i].Fixed = opened, fixed
		}
	}
	return out, rows.Err()
}

func secondsOf(v *float64) *time.Duration {
	if v == nil {
		return nil
	}
	// A scan that began before the finding was reopened by hand cannot make the time negative.
	d := time.Duration(max(0, *v) * float64(time.Second)).Round(time.Second)
	return &d
}

// AttackCounts are the attacks that something happened in since a time.
type AttackCounts struct {
	Total      int
	Open       int // open or acknowledged
	BySeverity map[string]int
}

// attacksSince returns the counts and the worst attacks.
func (s *Store) attacksSince(ctx context.Context, orgID string, from time.Time, limit int) (*AttackCounts, []Attack, error) {
	n := &AttackCounts{BySeverity: map[string]int{}}
	for _, sev := range Severities {
		n.BySeverity[sev] = 0
	}
	rows, err := s.pool.Query(ctx, `SELECT severity, count(*), count(*) FILTER (WHERE status <> 'resolved') FROM security_attacks WHERE org_id = $1 AND last_seen_at >= $2 GROUP BY 1`, orgID, from)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			sev         string
			total, open int
		)
		if err := rows.Scan(&sev, &total, &open); err != nil {
			return nil, nil, err
		}
		n.BySeverity[sev] = total
		n.Total, n.Open = n.Total+total, n.Open+open
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	list, _, err := s.Attacks(ctx, orgID, AttackFilter{Since: from, WorstFirst: true, Limit: limit})
	return n, list, err
}

// Report is what the findings say about a period. Coverage and compliance need telemetry too and are added by the API.
type Report struct {
	Summary     *Summary
	Worst       []Finding // open or acknowledged
	Overdue     []Finding // due for the longest time first
	BySeverity  []FixTimes
	All         FixTimes
	Attacks     *AttackCounts
	AttackList  []Attack
	Exceptions  []Exception
	ExceptionsN int
	Patterns    []ExceptionPattern
	PatternsN   int
	Blocks      []Block
	BlocksN     int
}

// Report reads everything but coverage and compliance. Every list is bounded.
func (s *Store) Report(ctx context.Context, orgID string, from time.Time) (*Report, error) {
	var (
		r   Report
		err error
	)
	if r.Summary, err = s.Summary(ctx, orgID); err != nil {
		return nil, err
	}
	undecided := []string{StatusOpen, StatusAcknowledged}
	if r.Worst, _, err = s.List(ctx, orgID, Filter{Statuses: undecided, Limit: reportWorst}); err != nil {
		return nil, err
	}
	if r.Overdue, _, err = s.List(ctx, orgID, Filter{Overdue: true, Sort: "due", Asc: true, Limit: reportOverdue}); err != nil {
		return nil, err
	}
	if r.BySeverity, r.All, err = s.FixTimes(ctx, orgID, from); err != nil {
		return nil, err
	}
	if r.Attacks, r.AttackList, err = s.attacksSince(ctx, orgID, from, reportAttacks); err != nil {
		return nil, err
	}
	if r.Exceptions, r.ExceptionsN, err = s.ListExceptions(ctx, orgID, false, reportAccepted, 0); err != nil {
		return nil, err
	}
	if r.Patterns, r.PatternsN, err = s.Patterns(ctx, orgID, false, reportAccepted, 0); err != nil {
		return nil, err
	}
	r.Blocks, r.BlocksN, err = s.Blocks(ctx, orgID, false, reportBlocks, 0)
	return &r, err
}

// FrameworkSummary counts the controls of a framework.
type FrameworkSummary struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Total          int    `json:"total"`
	OpenFindings   int    `json:"open_findings"`
	NoOpenFindings int    `json:"no_open_findings"`
	// NotMonitored includes the controls that the compliance view does not list.
	NotMonitored int `json:"not_monitored"`
}

// SummarizeCompliance counts the controls of each framework by status.
func SummarizeCompliance(list []Framework) []FrameworkSummary {
	out := make([]FrameworkSummary, 0, len(list))
	for _, f := range list {
		x := FrameworkSummary{ID: f.ID, Name: f.Name, Total: f.Total}
		for _, c := range f.Controls {
			switch c.Status {
			case ControlOpen:
				x.OpenFindings++
			case ControlCovered:
				x.NoOpenFindings++
			}
		}
		x.NotMonitored = f.Total - x.OpenFindings - x.NoOpenFindings
		out = append(out, x)
	}
	return out
}

// worstAttackFirst orders attacks by severity.
var worstAttackFirst = strings.ReplaceAll(severityExpr, "f.severity", "a.severity") + ` DESC, `
