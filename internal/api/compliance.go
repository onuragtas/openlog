package api

import (
	"context"
	"net/http"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/vuln"
	"github.com/onuragtas/openlog/internal/vuln/apps"
)

const (
	// complianceData is how recently something must have arrived for a check to have anything to look at.
	complianceData = 24 * time.Hour
	// complianceCatalog is how old the advisories may be; they are downloaded twice a day.
	complianceCatalog = 7 * 24 * time.Hour
)

// securityCompliance answers which controls something watches and what is open (security.Compliance). Like the timeline it reads telemetry
// and findings, so it is bound to a tenant and needs the permission of the findings. It fails as a whole: a control must not look
// covered because a question about it went unanswered.
func (s *Server) securityCompliance(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
	}
	if ae := authorize(p, auth.ActReadSecurity); ae != nil {
		return ae
	}
	now := time.Now()
	states, unmapped, err := s.checkStates(r.Context(), sc, p.OrgID, now)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"frameworks": security.Compliance(states), "unmapped_open": unmapped, "evaluated_at": formatTime(now)})
	return nil
}

// checkStates says of every check whether it watches now. The view of the controls and the one of what is watched (security_operations.go) both stand on it.
func (s *Server) checkStates(ctx context.Context, sc *query.Scope, orgID string, now time.Time) (map[string]security.CheckState, int, error) {
	recent := func(q *query.Select, column string) *query.Select {
		return q.Where(column+" >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", now.Add(-complianceData).UnixNano())
	}
	logs, err := complianceCount(ctx, sc, recent(security.SystemLogs(sc), "timestamp"))
	if err != nil {
		return nil, 0, err
	}
	states, unmapped, err := s.security.ComplianceStates(ctx, orgID, logs > 0)
	if err != nil {
		return nil, 0, err
	}
	check := func(id string, active bool, reason string, open uint64) {
		st := security.CheckState{Active: active, Open: int(open)}
		if !active {
			st.Reason = reason
		}
		states[id] = st
	}
	check(security.CheckSystemLogs, logs > 0, security.IdleNoData, 0)

	hosts, err := complianceCount(ctx, sc, recent(sc.From(query.InventorySnapshots).Columns("uniqExact(host_id)"), "snapshot_time"))
	if err != nil {
		return nil, 0, err
	}
	check(security.CheckInventory, hosts > 0, security.IdleNoData, 0)

	hostFeed, appFeed, err := s.catalogFresh(ctx, now)
	if err != nil {
		return nil, 0, err
	}
	services, err := complianceCount(ctx, sc, sc.From(query.ServicePackages).Final().Columns("uniqExact(service_name)").
		Where("ecosystem IN {ecosystems:Array(String)}").Param("ecosystems", apps.Ecosystems).
		WhereIn("service_name", recent(sc.From(query.ApmServiceHosts).Columns("service_name"), "last_seen").GroupBy("service_name")))
	if err != nil {
		return nil, 0, err
	}
	for _, v := range []struct {
		id    string
		table query.Table
		data  bool
		feed  string
	}{{security.CheckHostVulns, query.HostVulnerabilities, hosts > 0, hostFeed}, {security.CheckAppLibraries, query.ServiceVulnerabilities, services > 0, appFeed}} {
		open, err := complianceCount(ctx, sc, sc.From(v.table).Final().Columns("uniqExact(vuln_id)").Where("resolved_at = toDateTime(0)"))
		if err != nil {
			return nil, 0, err
		}
		reason := v.feed
		if reason == "" && !v.data {
			reason = security.IdleNoData
		}
		check(v.id, reason == "", reason, open)
		// The rule about exploited packages sees no more than the matcher does.
		if st, ok := states[security.CheckExploited]; ok && v.id == security.CheckHostVulns && st.Active && reason != "" {
			st.Active, st.Reason = false, reason
			states[security.CheckExploited] = st
		}
	}
	return states, unmapped, nil
}

// catalogFresh returns why the advisories of hosts and of applications cannot be relied on, "" when they can.
func (s *Server) catalogFresh(ctx context.Context, now time.Time) (hosts, libraries string, err error) {
	if s.vulnCatalog == nil {
		return security.IdleDisabled, security.IdleDisabled, nil
	}
	syncs, err := s.vulnCatalog.SyncStatus(ctx)
	if err != nil {
		return "", "", err
	}
	hosts, libraries = security.IdleOutdated, security.IdleOutdated
	for _, x := range syncs {
		if x.SucceededAt == nil || now.Sub(*x.SucceededAt) > complianceCatalog {
			continue
		}
		switch x.Source {
		case vuln.SourceKEV, vuln.SourceEPSS: // these say what to fix first and not what is vulnerable
		case apps.Source:
			libraries = ""
		default:
			hosts = ""
		}
	}
	return hosts, libraries, nil
}

// complianceCount reads the one number of a query.
func complianceCount(ctx context.Context, sc *query.Scope, q *query.Select) (n uint64, err error) {
	rows, err := sc.Query(ctx, q.Limit(1))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&n); err != nil {
			return 0, err
		}
	}
	return n, rows.Err()
}
