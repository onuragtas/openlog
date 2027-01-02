package security

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/hostidentity"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What is wrong with a host itself: another key claims it, somebody sends in its name, it or its sensor went silent. All of it comes from
// what ingest wrote down directly, not from telemetry that has to arrive first.

// HostSilentAfter is how long a host sends nothing before openlog calls it silent.
const HostSilentAfter = 15 * time.Minute

const (
	// sensorSilentAfter leaves room for the interval of the contacts (10 s) and of this check (10 s) below five minutes.
	sensorSilentAfter = 3*time.Minute + 30*time.Second
	hostSilentAfter   = HostSilentAfter
	// mismatchWindow is how far back failed checks are looked at; each is one event per hour and reason.
	mismatchWindow = 2 * time.Hour
	maxHostStates  = 1000
	// hostEstablished: a host that reported for this long is expected to go on.
	hostEstablished = 7 * 24 * time.Hour
)

type hostState struct {
	host, name, reason, detail, text string
	at                               time.Time
	key                              string
	severity                         string            // "" = that of the rule; otherwise people are told at once
	check                            map[string]string // the fields of a check state; nil = the host's own
}

func (s *sensorRun) hostStates(ctx context.Context) error {
	st, org := s.e.store, s.st.OrgID
	pending, err := st.pendingKeys(ctx, org)
	if err != nil {
		return err
	}
	if err := s.syncState(ctx, StateKeyPending, pending); err != nil {
		return err
	}
	mismatches, err := st.identityFailures(ctx, org, s.now.Add(-mismatchWindow))
	if err != nil {
		return err
	}
	var obs []Observation
	for _, m := range mismatches {
		e := m.event(StateIdentityMismatch)
		e.key = hashKey(StateIdentityMismatch, m.host, m.reason, m.key)
		obs = append(obs, s.match(&e, m.text)...)
	}
	if err := s.observe(ctx, obs); err != nil {
		return err
	}

	// Silence is judged only against an ingest that was listening for all of it.
	if ok, err := st.ingestListening(ctx, s.now, hostSilentAfter); err != nil {
		return err
	} else if ok {
		silent, err := st.silentHosts(ctx, org, s.now.Add(-hostSilentAfter))
		if err != nil {
			return err
		}
		if err := s.syncState(ctx, StateHostSilent, silent); err != nil {
			return err
		}
	}
	if !s.st.Sensors {
		return s.syncState(ctx, StateSensorSilent, nil)
	}
	if ok, err := st.ingestListening(ctx, s.now, sensorSilentAfter); err != nil {
		return err
	} else if ok {
		silent, err := st.silentSensors(ctx, org, s.now.Add(-sensorSilentAfter))
		if err != nil {
			return err
		}
		if err := s.syncState(ctx, StateSensorSilent, silent); err != nil {
			return err
		}
	}
	degraded, err := st.degradedSensors(ctx, org)
	if err != nil {
		return err
	}
	return s.syncState(ctx, StateSensorDegraded, degraded)
}

func (h *hostState) event(state string) Event {
	if h.check != nil {
		h.check["State"] = state
		return Event{At: h.at, HostID: h.host, HostName: h.name, Category: CategoryCheckState, Fields: h.check}
	}
	return Event{At: h.at, HostID: h.host, HostName: h.name, Category: CategoryHostState,
		Fields: map[string]string{"State": state, "Reason": h.reason, "Detail": h.detail}}
}

// syncState makes the open findings of one state equal to the hosts it holds for now. Only the caller knows that the list is complete.
func (s *sensorRun) syncState(ctx context.Context, state string, now []hostState) error {
	var obs []Observation
	for i := range now {
		e := now[i].event(state)
		for _, o := range s.match(&e, now[i].text) {
			o.Kind, o.Scope, o.HostVerified, o.ObservedAt = KindState, "host-state:"+state, nil, s.now
			o.Urgent = state == StateSensorSilent || state == StateKeyPending || state == StatePackageExploited || now[i].check != nil
			if now[i].severity != "" {
				o.Severity, o.Urgent = now[i].severity, true
			}
			if network, ok := strings.CutPrefix(o.Subject.ID, NetworkObserver); ok {
				o.Subject.Type, o.Subject.ID = "network", network // the scanner saw it, not a host
			}
			obs = append(obs, o)
		}
	}
	res, err := s.e.store.syncStates(ctx, s.st.OrgID, "host-state:"+state, obs)
	if err == nil {
		s.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
		s.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	}
	return err
}

// syncStates opens the states that hold and are not open yet, and resolves the open ones of the scope that no longer hold.
func (s *Store) syncStates(ctx context.Context, orgID, scope string, obs []Observation) (ObserveResult, error) {
	return s.syncStatesIn(ctx, orgID, SourceRules, scope, nil, false, obs, nil)
}

// syncStatesOf is syncStates for the findings of one source.
func (s *Store) syncStatesOf(ctx context.Context, orgID, source, scope string, obs []Observation) (ObserveResult, error) {
	return s.syncStatesIn(ctx, orgID, source, scope, nil, false, obs, nil)
}

// syncStatesKeeping is syncStatesOf for a list that does not cover everything: what is open about a subject that keep names stays open.
func (s *Store) syncStatesKeeping(ctx context.Context, orgID, source, scope string, obs []Observation, keep func(subject string) bool) (ObserveResult, error) {
	return s.syncStatesIn(ctx, orgID, source, scope, nil, false, obs, keep)
}

// syncHostStates is syncStates for some hosts only, of which obs says everything. Those that are open are then updated too, so that they say when they were last
// seen. partial: obs is not everything, and nothing is resolved.
func (s *Store) syncHostStates(ctx context.Context, orgID, scope string, hosts []string, partial bool, obs []Observation) (ObserveResult, error) {
	return s.syncStatesIn(ctx, orgID, SourceRules, scope, hosts, partial, obs, nil)
}

// syncStatesIn does the work of all of them; hosts nil = every subject, keep nil = nothing is kept.
func (s *Store) syncStatesIn(ctx context.Context, orgID, source, scope string, hosts []string, partial bool, obs []Observation, keep func(subject string) bool) (ObserveResult, error) {
	var res ObserveResult
	groups, err := groupObservations(obs, s.clock())
	if err != nil {
		return res, err
	}
	holds := map[[32]byte]bool{}
	for _, g := range groups {
		holds[g.fp] = true
	}
	open, said := map[[32]byte]string{}, map[[32]byte]string{}
	rows, err := s.pool.Query(ctx, `SELECT fingerprint, id::text, subject_id, coalesce(evidence->-1->>'text', '') FROM security_findings WHERE org_id = $1 AND source = $2 AND kind = 'state'
		AND scope = $3 AND status <> 'resolved' AND ($4::text[] IS NULL OR subject_type = 'host' AND subject_id = ANY($4))`, orgID, source, scope, hosts)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var (
			fp                []byte
			id, subject, text string
		)
		if err := rows.Scan(&fp, &id, &subject, &text); err != nil {
			rows.Close()
			return res, err
		}
		if keep != nil && keep(subject) {
			holds[[32]byte(fp)] = true
		}
		open[[32]byte(fp)], said[[32]byte(fp)] = id, text
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}
	if hosts == nil && !strings.HasPrefix(scope, imageScope) { // what is wrong with an image changes while it is open
		groups = slices.DeleteFunc(groups, func(g *group) bool { return open[g.fp] != "" })
	}
	for _, g := range groups { // the same words every hour are no evidence
		if o := g.newest(); open[g.fp] != "" && len(o.Evidence) > 0 && o.Evidence[len(o.Evidence)-1].Text == said[g.fp] {
			o.Evidence = nil
		}
	}
	var gone []string
	for fp, id := range open {
		if !holds[fp] && !partial {
			gone = append(gone, id)
		}
	}
	if len(groups) == 0 && len(gone) == 0 {
		return res, nil
	}
	now := s.clock()
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if res, err = s.observeTx(ctx, tx, orgID, groups, ""); err != nil || len(gone) == 0 {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::text FROM security_findings WHERE id = ANY($1::uuid[]) AND status <> 'resolved' ORDER BY fingerprint FOR UPDATE`, gone)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || len(ids) == 0 {
			return err
		}
		return resolveFixed(ctx, tx, orgID, ids, "", now, now)
	})
	return res, err
}

// ingestListening reports whether one ingest process has been recording contacts for all of the last d.
func (s *Store) ingestListening(ctx context.Context, now time.Time, d time.Duration) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM ingest_liveness WHERE since <= $1 AND last_at > $2)`, now.Add(-d), now.Add(-45*time.Second)).Scan(&ok)
	return ok, err
}

const hostNameJoin = ` LEFT JOIN agent_hosts h ON h.org_id = x.org_id AND h.host_id = x.host_id `

func (s *Store) hostStateRows(ctx context.Context, sql string, scan func(row pgx.CollectableRow) (hostState, error), args ...any) ([]hostState, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *Store) pendingKeys(ctx context.Context, orgID string) ([]hostState, error) {
	return s.hostStateRows(ctx, `SELECT x.host_id, coalesce(h.host_name, ''), x.public_key, x.last_seen_at, x.last_addr FROM host_identity_candidates x`+hostNameJoin+`
		WHERE x.org_id = $1 AND x.status = 'pending' ORDER BY x.host_id, x.public_key LIMIT $2`, func(row pgx.CollectableRow) (hostState, error) {
		var (
			h    hostState
			key  []byte
			addr string
		)
		err := row.Scan(&h.host, &h.name, &key, &h.at, &addr)
		h.detail = wire.Fingerprint(key)
		h.text = fmt.Sprintf("another key signs for this host: %s, last from %s", h.detail, orDefault(addr, "unknown"))
		return h, err
	}, orgID, maxHostStates)
}

func (s *Store) identityFailures(ctx context.Context, orgID string, since time.Time) ([]hostState, error) {
	return s.hostStateRows(ctx, `SELECT x.host_id, coalesce(h.host_name, ''), x.reason, x.last_at, x.requests, x.last_addr FROM host_identity_failures x`+hostNameJoin+`
		WHERE x.org_id = $1 AND x.last_at >= $2 ORDER BY x.host_id, x.reason LIMIT $3`, func(row pgx.CollectableRow) (hostState, error) {
		var (
			h    hostState
			n    int64
			addr string
		)
		err := row.Scan(&h.host, &h.name, &h.reason, &h.at, &n, &addr)
		h.key = h.at.UTC().Truncate(time.Hour).Format(time.RFC3339)
		h.text = fmt.Sprintf("%s (%d requests in total, last from %s)", hostidentity.RefusedMessage(h.reason), n, orDefault(addr, "unknown"))
		return h, err
	}, orgID, since, maxHostStates)
}

func (s *Store) silentHosts(ctx context.Context, orgID string, before time.Time) ([]hostState, error) {
	// Where a sensor is, its own silence is a finding of high severity. Without one nothing else says that a server is gone, unless it is one of those that come and go.
	return s.hostStateRows(ctx, `SELECT x.host_id, coalesce(h.host_name, ''), x.last_verified_at, x.enrolled_at < x.last_verified_at - make_interval(secs => $4)
			AND NOT EXISTS (SELECT 1 FROM security_sensors s WHERE s.org_id = x.org_id AND s.host_id = x.host_id)
		FROM host_identities x`+hostNameJoin+`
		WHERE x.org_id = $1 AND x.status = 'active' AND x.last_verified_at < $2 ORDER BY x.last_verified_at DESC LIMIT $3`, func(row pgx.CollectableRow) (hostState, error) {
		var (
			h      hostState
			lonely bool
		)
		err := row.Scan(&h.host, &h.name, &h.at, &lonely)
		if lonely {
			h.severity = SeverityHigh
		}
		h.text = "nothing signed by this host has arrived since " + h.at.UTC().Format(time.RFC3339)
		return h, err
	}, orgID, before, maxHostStates, hostEstablished.Seconds())
}

func (s *Store) silentSensors(ctx context.Context, orgID string, before time.Time) ([]hostState, error) {
	return s.hostStateRows(ctx, `SELECT host_id, host_name, last_contact_at FROM security_sensors WHERE org_id = $1 AND last_contact_at < $2
		ORDER BY last_contact_at DESC LIMIT $3`, func(row pgx.CollectableRow) (hostState, error) {
		var h hostState
		err := row.Scan(&h.host, &h.name, &h.at)
		h.text = "the last report of the security sensor arrived at " + h.at.UTC().Format(time.RFC3339)
		return h, err
	}, orgID, before, maxHostStates)
}

func (s *Store) degradedSensors(ctx context.Context, orgID string) ([]hostState, error) {
	all, err := s.hostStateRows(ctx, `SELECT host_id, host_name, status, status_at FROM security_sensors WHERE org_id = $1 AND status_at IS NOT NULL
		AND ((status->>'shedding')::numeric > 0 OR coalesce((status->>'shed')::numeric, 0) > 0 OR NOT coalesce((status->>'files')::bool, false)
			OR NOT coalesce((status->>'processes')::bool, false) OR NOT coalesce((status->>'connections')::bool, false))
		ORDER BY host_id LIMIT $2`, func(row pgx.CollectableRow) (hostState, error) {
		var (
			h   hostState
			raw []byte
			st  sensorevent.Status
		)
		if err := row.Scan(&h.host, &h.name, &raw, &h.at); err != nil {
			return h, err
		}
		if err := json.Unmarshal(raw, &st); err != nil {
			return h, err
		}
		switch {
		case st.Shedding > 0:
			h.reason, h.text = "budget", "the sensor reports less to stay within its CPU and memory limits: "+st.SheddingReason
		case st.Shed > 0:
			h.reason, h.text = "volume", "the sensor does not report everything: "+st.SheddingReason
		default:
			h.reason, h.text = "capture", "the sensor cannot watch everything: "+orDefault(st.Reason, "no reason given")
		}
		return h, nil
	}, orgID, maxHostStates)
	return all, err
}
