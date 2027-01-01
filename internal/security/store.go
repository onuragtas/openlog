package security

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/auth"
)

// Store is the PostgreSQL store of security findings (migrations/postgres/0112_security_findings.sql). Every rule about when a
// finding opens, reopens and closes is in this file, inside one transaction with the row locked: no caller can get it wrong, and
// two callers cannot get it wrong together.
type Store struct {
	pool      *pgxpool.Pool
	publicURL string
	now       func() time.Time
	keys      *secrets.Keyring // scan_config.go; nil = no secret can be stored
	lists     listCache        // address_lists.go
	buttons   []MessageButton  // notices.go
	// review_own.go: whether the installation has a reviewer, and whether others can sign up to it.
	reviewer, reviewerOpen bool
}

// NewStore wraps a pool. publicURL is the console's address for links in notifications ("" = no links).
func NewStore(pool *pgxpool.Pool, publicURL string) *Store {
	return &Store{pool: pool, publicURL: publicURL, now: time.Now}
}

// SetClock overrides the clock (tests).
func (s *Store) SetClock(now func() time.Time) { s.now = now }

func (s *Store) clock() time.Time { return s.now().UTC().Truncate(time.Microsecond) }

// Actor is who changed something. A person has a UserID, an API key its id and name.
type Actor struct {
	UserID     string
	Email      string
	IP         string
	APIKeyID   string
	APIKeyName string
	// Device and Elevated are those of auth.Actor.
	Device   string
	Elevated bool
}

// inTx runs fn in a transaction and again when PostgreSQL gave it up for a deadlock. Rows are always locked in the same order, so
// that is not expected; losing an observation to it would be worse than trying twice.
func (s *Store) inTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	var err error
	for range 3 {
		err = pgx.BeginFunc(ctx, s.pool, fn)
		var pe *pgconn.PgError
		if !errors.As(err, &pe) || (pe.Code != "40P01" && pe.Code != "40001") {
			return err
		}
	}
	return err
}

func nullID(id string) any {
	if _, err := uuid.Parse(id); err != nil {
		return nil
	}
	return id
}

func validID(id string) bool { return nullID(id) != nil }

// Change is what a write did to one finding.
type Change struct {
	ID       string
	Reopened bool // false = new
}

// ObserveResult counts what a write did.
type ObserveResult struct {
	Opened   int
	Reopened int
	Updated  int
	Changes  []Change
}

// Observe records events (KindEvent). It is safe to send the same event any number of times, from any number of processes.
func (s *Store) Observe(ctx context.Context, orgID string, obs []Observation) (ObserveResult, error) {
	var res ObserveResult
	for i := range obs {
		if obs[i].Kind != KindEvent {
			return res, invalid("kind", "Observe takes events; states are reported by a run (ApplyRun)")
		}
	}
	groups, err := groupObservations(obs, s.clock())
	if err != nil || len(groups) == 0 {
		return res, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		res, err = s.observeTx(ctx, tx, orgID, groups, "")
		return err
	})
	return res, err
}

// group is every observation of one finding in one write, oldest first.
type group struct {
	fp  [32]byte
	obs []Observation
}

func (g *group) newest() *Observation { return &g.obs[len(g.obs)-1] }

// keepResolved reports that none of the observations may open or reopen a finding.
func (g *group) keepResolved() bool {
	for i := range g.obs {
		if !g.obs[i].KeepResolved {
			return false
		}
	}
	return true
}

// groupObservations normalizes obs and sorts the groups by fingerprint, which is the order rows are locked in.
func groupObservations(obs []Observation, now time.Time) ([]*group, error) {
	byFP := map[[32]byte]*group{}
	var out []*group
	for i := range obs {
		o := obs[i]
		if err := o.normalize(now); err != nil {
			return nil, err
		}
		fp := o.Fingerprint()
		g := byFP[fp]
		if g == nil {
			g = &group{fp: fp}
			byFP[fp] = g
			out = append(out, g)
		}
		if len(g.obs) > 0 && g.obs[0].Kind != o.Kind {
			return nil, invalid("kind", "one finding cannot be both an event and a state")
		}
		g.obs = append(g.obs, o)
	}
	for _, g := range out {
		sort.SliceStable(g.obs, func(i, j int) bool { return g.obs[i].ObservedAt.Before(g.obs[j].ObservedAt) })
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i].fp[:], out[j].fp[:]) < 0 })
	return out, nil
}

// lockedFinding is what the transition rules need of a stored row.
type lockedFinding struct {
	id             string
	kind           string
	status         string
	severity       string
	firstSeen      time.Time
	lastSeen       time.Time
	acceptedUntil  *time.Time
	resolvedAsOf   *time.Time
	exceptionUntil *time.Time // of the active exception, whatever the status
	evidence       []Evidence
	reopenCount    int
	occurrences    int64
	isNew          bool
	fresh          []Observation // observations not seen before
}

// observeTx applies groups. runID is the run that reported them ("" = events).
func (s *Store) observeTx(ctx context.Context, tx pgx.Tx, orgID string, groups []*group, runID string) (ObserveResult, error) {
	var res ObserveResult
	if len(groups) == 0 {
		return res, nil
	}
	now := s.clock()
	if linked(groups) {
		if err := lockAttacks(ctx, tx, orgID); err != nil {
			return res, err
		}
	}

	// 1. Create the missing rows. ON CONFLICT DO NOTHING waits for a concurrent writer of the same finding, so exactly one of the
	// two creates it and the other finds it in step 2.
	b := &pgx.Batch{}
	created := map[[32]byte]bool{}
	for _, g := range groups {
		if g.keepResolved() {
			continue
		}
		o := g.newest()
		b.Queue(`INSERT INTO security_findings (org_id, fingerprint, source, rule_id, kind, severity, title, subject_type, subject_id,
			item, scope, first_seen_at, last_seen_at, opened_at, occurrences)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, 0)
			ON CONFLICT (org_id, fingerprint) DO NOTHING RETURNING id::text`,
			orgID, g.fp[:], o.Source, o.RuleID, o.Kind, o.Severity, o.Title, o.Subject.Type, o.Subject.ID, o.Item, o.Scope,
			g.obs[0].ObservedAt, o.ObservedAt, now).QueryRow(func(row pgx.Row) error {
			var id string
			err := row.Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			created[g.fp] = err == nil
			return err
		})
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return res, err
	}

	// 2. Lock every row, in fingerprint order.
	fps := make([][]byte, len(groups))
	for i, g := range groups {
		fps[i] = g.fp[:]
	}
	rows, err := tx.Query(ctx, `SELECT f.fingerprint, f.id::text, f.kind, f.status, f.severity, f.first_seen_at, f.last_seen_at, f.accepted_until,
		f.resolved_as_of, f.evidence, f.reopen_count, f.occurrences,
		(SELECT e.expires_at FROM security_exceptions e WHERE e.finding_id = f.id AND e.ended_at IS NULL)
		FROM security_findings f WHERE f.org_id = $1 AND f.fingerprint = ANY($2) ORDER BY f.fingerprint FOR UPDATE OF f`, orgID, fps)
	if err != nil {
		return res, err
	}
	found := map[[32]byte]*lockedFinding{}
	for rows.Next() {
		var (
			f   lockedFinding
			fp  []byte
			evi []byte
		)
		if err := rows.Scan(&fp, &f.id, &f.kind, &f.status, &f.severity, &f.firstSeen, &f.lastSeen, &f.acceptedUntil, &f.resolvedAsOf,
			&evi, &f.reopenCount, &f.occurrences, &f.exceptionUntil); err != nil {
			rows.Close()
			return res, err
		}
		if err := json.Unmarshal(evi, &f.evidence); err != nil {
			rows.Close()
			return res, err
		}
		key := [32]byte(fp)
		f.isNew = created[key]
		found[key] = &f
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	// 3. Decide which observations are new.
	if err := s.freshEvents(ctx, tx, groups, found); err != nil {
		return res, err
	}

	// 4. Apply them. The patterns are read only when something opens.
	var patterns []ExceptionPattern
	if slices.ContainsFunc(groups, func(g *group) bool {
		f := found[g.fp]
		return f != nil && len(g.obs) > 0 && (f.isNew || f.status == StatusResolved || f.status == StatusAccepted)
	}) {
		if patterns, err = activePatterns(ctx, tx, orgID, now); err != nil {
			return res, err
		}
	}
	out := &pgx.Batch{}
	var opened []notifiable
	for _, g := range groups {
		f := found[g.fp]
		if f == nil {
			continue // KeepResolved and nothing to update
		}
		if f.kind != g.obs[0].Kind {
			return res, invalid("kind", "rule %s already reports this finding as %s", g.obs[0].RuleID, f.kind)
		}
		if f.kind == KindState {
			// What a run saw is as old as the run: it does not overrule a later resolution.
			if f.status == StatusResolved && f.resolvedAsOf != nil && !g.newest().ObservedAt.After(*f.resolvedAsOf) {
				continue
			}
			f.fresh = g.obs
		}
		if len(f.fresh) == 0 {
			continue
		}
		change, n := s.applyObservations(out, orgID, f, g, runID, patterns, now)
		switch {
		case change == nil:
			res.Updated++
		case change.Reopened:
			res.Reopened++
			res.Changes = append(res.Changes, *change)
		default:
			res.Opened++
			res.Changes = append(res.Changes, *change)
		}
		if n != nil {
			opened = append(opened, *n)
		}
	}
	if err := tx.SendBatch(ctx, out).Close(); err != nil {
		return res, err
	}
	if err := s.correlate(ctx, tx, orgID, opened, now); err != nil {
		return res, err
	}
	// One that was in an attack already, and was closed, is open in it again.
	if linked(groups) && res.Reopened > 0 {
		var back []string
		for _, c := range res.Changes {
			if c.Reopened {
				back = append(back, c.ID)
			}
		}
		if err := syncAttacks(ctx, tx, back, now); err != nil {
			return res, err
		}
	}
	if err := s.queueReviews(ctx, tx, orgID, opened, now); err != nil { // review.go
		return res, err
	}
	return res, s.announce(ctx, tx, orgID, opened, now)
}

// freshEvents stores the keys of the events of g and keeps those that were not stored before.
func (s *Store) freshEvents(ctx context.Context, tx pgx.Tx, groups []*group, found map[[32]byte]*lockedFinding) error {
	b := &pgx.Batch{}
	for _, g := range groups {
		f := found[g.fp]
		if f == nil || g.obs[0].Kind != KindEvent || f.kind != KindEvent {
			continue
		}
		keys := make([][]byte, 0, len(g.obs))
		times := make([]time.Time, 0, len(g.obs))
		byKey := map[[16]byte]Observation{}
		for _, o := range g.obs {
			if _, dup := byKey[o.EventKey]; dup {
				continue
			}
			byKey[o.EventKey] = o
			key := o.EventKey
			keys, times = append(keys, key[:]), append(times, o.ObservedAt)
		}
		// The row is locked, so the count cannot change under this statement.
		b.Queue(`WITH room AS (SELECT greatest(0, $4 - count(*)) AS n FROM security_finding_events WHERE finding_id = $1),
			unseen AS (SELECT k.key, k.at FROM unnest($2::bytea[], $3::timestamptz[]) AS k(key, at)
				WHERE NOT EXISTS (SELECT 1 FROM security_finding_events e WHERE e.finding_id = $1 AND e.event_key = k.key)
				ORDER BY k.at),
			stored AS (INSERT INTO security_finding_events (finding_id, event_key, occurred_at)
				SELECT $1, key, at FROM unseen LIMIT (SELECT n FROM room) ON CONFLICT DO NOTHING RETURNING event_key)
			SELECT unseen.key, stored.event_key IS NOT NULL FROM unseen LEFT JOIN stored ON stored.event_key = unseen.key`,
			f.id, keys, times, maxCountedEvents).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var (
					key    []byte
					stored bool
				)
				if err := rows.Scan(&key, &stored); err != nil {
					return err
				}
				o := byKey[[16]byte(key)]
				// With the store of keys full, only an event later than all others is certainly a new one.
				if stored || o.ObservedAt.After(f.lastSeen) {
					f.fresh = append(f.fresh, o)
				}
				if stored {
					f.occurrences++
				}
			}
			return rows.Err()
		})
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return err
	}
	for _, f := range found {
		sort.SliceStable(f.fresh, func(i, j int) bool { return f.fresh[i].ObservedAt.Before(f.fresh[j].ObservedAt) })
	}
	return nil
}

// applyObservations queues the update of one locked finding. It returns the change when the finding opened or reopened, and what to
// tell people about it.
func (s *Store) applyObservations(b *pgx.Batch, orgID string, f *lockedFinding, g *group, runID string, patterns []ExceptionPattern, now time.Time) (*Change, *notifiable) {
	latest := &f.fresh[len(f.fresh)-1]
	keep := true
	for i := range f.fresh {
		keep = keep && (f.fresh[i].KeepResolved || f.fresh[i].NoReopen)
	}
	if f.kind == KindState && (f.isNew || latest.ObservedAt.After(f.lastSeen)) {
		f.occurrences++
	}

	status, acceptedUntil := f.status, f.acceptedUntil
	reopened := false
	switch {
	case f.status == StatusResolved && !keep:
		reopened = true
		status = StatusOpen
		if f.exceptionUntil != nil && f.exceptionUntil.After(now) {
			status, acceptedUntil = StatusAccepted, f.exceptionUntil // the risk is still accepted
		}
	case f.status == StatusAccepted && !f.acceptedUntil.After(now):
		// The engine has not written the expiry down yet.
		status, acceptedUntil, reopened = StatusOpen, nil, true
		s.endException(b, f.id, "expired", now)
	}
	if (f.isNew || reopened) && status == StatusOpen { // exception_patterns.go
		if i := slices.IndexFunc(patterns, func(p ExceptionPattern) bool { return p.covers(latest) }); i >= 0 {
			status, acceptedUntil = StatusAccepted, &patterns[i].ExpiresAt
			defer s.acceptByPattern(b, orgID, f.id, &patterns[i], now) // after "opened"
		}
	}
	// The newest observation describes the finding; an old one that arrived late only adds to its history.
	describe := f.isNew || !latest.ObservedAt.Before(f.lastSeen)
	lastSeen := latest.ObservedAt
	if f.lastSeen.After(lastSeen) {
		lastSeen = f.lastSeen
	}
	firstSeen := f.fresh[0].ObservedAt
	if f.firstSeen.Before(firstSeen) {
		firstSeen = f.firstSeen
	}
	evidence, _ := json.Marshal(mergeEvidence(f.evidence, f.fresh))
	refs := latest.References
	if refs == nil {
		refs = []string{}
	}
	severity := f.severity
	if describe {
		severity = latest.Severity
	}
	b.Queue(`UPDATE security_findings SET
			severity = $2, title = CASE WHEN $3 THEN $4 ELSE title END, description = CASE WHEN $3 THEN $5 ELSE description END,
			remediation = CASE WHEN $3 THEN $6 ELSE remediation END, refs = CASE WHEN $3 THEN $7::text[] ELSE refs END,
			subject_name = CASE WHEN $3 AND $8 <> '' THEN $8 ELSE subject_name END, scope = CASE WHEN $3 THEN $9 ELSE scope END,
			host_verified = CASE WHEN $3 THEN $10 ELSE host_verified END, evidence = $11, first_seen_at = $12, last_seen_at = $13,
			occurrences = $14, last_run_id = coalesce($15::uuid, last_run_id), status = $16, accepted_until = $17,
			opened_at = CASE WHEN $18 THEN $19 ELSE opened_at END, reopen_count = reopen_count + CASE WHEN $20 THEN 1 ELSE 0 END,
			acknowledged_at = CASE WHEN $20 THEN NULL ELSE acknowledged_at END, acknowledged_by = CASE WHEN $20 THEN NULL ELSE acknowledged_by END,
			resolved_at = CASE WHEN $16 = 'resolved' THEN resolved_at END, resolved_by = CASE WHEN $16 = 'resolved' THEN resolved_by END,
			resolve_reason = CASE WHEN $16 = 'resolved' THEN resolve_reason ELSE '' END,
			resolved_as_of = CASE WHEN $16 = 'resolved' THEN resolved_as_of END, updated_at = $19, is_change = CASE WHEN $3 THEN $21 ELSE is_change END,
			deployments = CASE WHEN $22 THEN '[]'::jsonb ELSE deployments END, deployments_checked_at = CASE WHEN $22 THEN NULL ELSE deployments_checked_at END,
			context = CASE WHEN $23 THEN $24 WHEN $27 THEN context || $24 ELSE context END, context_at = CASE WHEN $23 THEN NULL ELSE context_at END,
			links = CASE WHEN $23 THEN $25::text[] ELSE links END, phase = CASE WHEN $23 THEN $26 ELSE phase END
		WHERE id = $1`,
		f.id, severity, describe, latest.Title, latest.Description, latest.Remediation, refs, latest.Subject.Name, latest.Scope,
		latest.HostVerified, evidence, firstSeen, lastSeen, f.occurrences, nullID(runID), status, acceptedUntil, reopened && f.status == StatusResolved, now, reopened,
		latest.Change, latest.Change && (f.kind == KindEvent || f.isNew || reopened), // another change needs a deployment of its own
		f.isNew || reopened, latest.Context, latest.Links, latest.Phase, // as it was when it opened
		describe && f.kind == KindState && latest.Context[CtxKnownExploited] != "") // the catalog grows while a finding is open

	if !f.isNew && !reopened {
		return nil, nil
	}
	kind := historyOpened
	switch {
	case reopened && f.status == StatusAccepted:
		kind = historyExpired
	case reopened:
		kind = historyReopened
	}
	details := map[string]any{"severity": severity}
	if runID != "" {
		details["run_id"] = runID
	}
	history(b, orgID, f.id, kind, Actor{}, "", details, now)
	n := &notifiable{id: f.id, reopenCount: f.reopenCount, kind: f.kind, severity: severity, title: latest.Title,
		subject: latest.Subject, item: latest.Item, source: latest.Source, ruleID: latest.RuleID, seenAt: latest.ObservedAt, reopened: reopened,
		urgent: latest.Urgent, links: latest.Links}
	if reopened {
		n.reopenCount++
	}
	if status == StatusAccepted {
		n = nil // reopened into a running exception: nothing to do about it
	}
	return &Change{ID: f.id, Reopened: reopened}, n
}

// mergeEvidence keeps the first two samples, which show how it began, and the newest ones.
func mergeEvidence(old []Evidence, fresh []Observation) []Evidence {
	all := slices.Clone(old)
	type key struct {
		at   int64
		text string
	}
	seen := map[key]bool{}
	for _, e := range all {
		seen[key{e.At.UnixMicro(), e.Text}] = true
	}
	for _, o := range fresh {
		for _, e := range o.Evidence {
			if k := (key{e.At.UnixMicro(), e.Text}); !seen[k] {
				seen[k] = true
				all = append(all, e)
			}
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].At.Before(all[j].At) })
	if len(all) > MaxEvidence {
		all = append(all[:2:2], all[len(all)-(MaxEvidence-2):]...)
	}
	if all == nil {
		all = []Evidence{}
	}
	return all
}

// ---- history and audit ----

// History kinds.
const (
	historyOpened       = "opened"
	historyReopened     = "reopened"
	historyResolved     = "resolved"
	historyAcknowledged = "acknowledged"
	historyAccepted     = "accepted"
	historyExpired      = "exception_expired"
	historyRevoked      = "exception_revoked"
	historyAssigned     = "assigned"
	historyNote         = "note"
	historyNotified     = "notified"
	historyReviewAsked  = "review_requested"
	historyReviewed     = "reviewed"
	historyReviewFailed = "review_failed"
)

func history(b *pgx.Batch, orgID, findingID, kind string, a Actor, note string, details map[string]any, at time.Time) {
	if details == nil {
		details = map[string]any{}
	}
	b.Queue(`INSERT INTO security_finding_history (finding_id, org_id, at, kind, actor_user_id, actor_email, actor_api_key_name, note, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, findingID, orgID, at, kind, nullID(a.UserID), a.Email, a.APIKeyName, Clean(note, 4000), details)
}

func audit(b *pgx.Batch, orgID string, a Actor, action, targetType, targetID string, details map[string]any) {
	if details = auth.WithDevice(details, a.Device, a.Elevated); details == nil {
		details = map[string]any{}
	}
	b.Queue(`INSERT INTO audit_log (org_id, actor_user_id, actor_email, actor_api_key_id, actor_api_key_name, action, target_type, target_id, details, ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, orgID, nullID(a.UserID), a.Email, nullID(a.APIKeyID), a.APIKeyName, action, targetType, targetID, details, a.IP)
}

func (s *Store) endException(b *pgx.Batch, findingID, reason string, now time.Time) {
	b.Queue(`UPDATE security_exceptions SET ended_at = $2, end_reason = $3 WHERE finding_id = $1 AND ended_at IS NULL`, findingID, now, reason)
}
