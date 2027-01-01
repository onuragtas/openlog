package security

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/firewall"
)

// The worker that makes the firewalls what the blocks say. Everything it needs to know is in the database: a pod that stops in the middle leaves
// a lease that ends, and doing a step again changes nothing.

// Rules of openlog about a firewall.
const RuleFirewallFailed = "openlog.firewall-failed"

const (
	blockerTick    = 5 * time.Second
	blockLease     = 3 * time.Minute
	blockTimeout   = 2 * time.Minute // below the lease
	reconcileEvery = 5 * time.Minute
	maxBlockWait   = 15 * time.Minute
	// notifyAttempts is when a failing step is told to people: after 90 seconds. The first failures may be a restart.
	notifyAttempts = 3
)

// BlockerOptions configure a Blocker.
type BlockerOptions struct {
	Instance string
	// Guard says what may be connected to.
	Guard      firewall.Guard
	Log        *slog.Logger
	Registerer prometheus.Registerer
	// Connect replaces the clients (tests).
	Connect func(f *Firewall, key string) (firewall.Firewall, error)
}

// Blocker ends blocks and changes firewalls.
type Blocker struct {
	store *Store
	o     BlockerOptions
	cSync *prometheus.CounterVec
}

// NewBlocker creates the worker.
func NewBlocker(store *Store, o BlockerOptions) *Blocker {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	b := &Blocker{store: store, o: o, cSync: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_firewall_syncs_total",
		Help: "Attempts to bring the address list of a firewall in line with the blocks, by kind and result."}, []string{"kind", "result"})}
	if b.o.Connect == nil {
		b.o.Connect = func(f *Firewall, key string) (firewall.Firewall, error) { return ConnectFirewall(f, key, o.Guard) }
	}
	if o.Registerer != nil {
		o.Registerer.MustRegister(b.cSync)
	}
	return b
}

// ConnectFirewall creates the client of a firewall that openlog changes itself.
func ConnectFirewall(f *Firewall, key string, guard firewall.Guard) (firewall.Firewall, error) {
	switch f.Kind {
	case firewall.KindPfSense:
		roots, err := firewall.CertPool(f.Config.CAPEM)
		if err != nil {
			return nil, err
		}
		return firewall.NewPfSense(f.Config.URL, f.Config.Alias, key, roots, guard), nil
	case firewall.KindCloudflare:
		return firewall.NewCloudflare(f.Config.AccountID, f.Config.List, key, guard), nil
	}
	return nil, errors.New("openlog does not connect to this kind of firewall")
}

// CheckFirewall reads the list at a firewall, to say whether the settings are right.
func (s *Store) CheckFirewall(ctx context.Context, orgID, id string, guard firewall.Guard) error {
	f, err := s.Firewall(ctx, orgID, id)
	if err != nil {
		return err
	}
	if f.Kind == firewall.KindFeed {
		return invalid("id", "the firewall fetches this list itself; openlog has nothing to connect to")
	}
	key, err := s.firewallKey(ctx, f)
	if err != nil {
		return &FirewallError{err}
	}
	fw, err := ConnectFirewall(f, key, guard)
	if err == nil {
		err = fw.Check(ctx)
	}
	if err != nil {
		return &FirewallError{err}
	}
	return nil
}

// FirewallError is what went wrong at the other side.
type FirewallError struct{ Err error }

func (e *FirewallError) Error() string { return e.Err.Error() }
func (e *FirewallError) Unwrap() error { return e.Err }

// Run works until ctx is done.
func (b *Blocker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := b.RunOnce(ctx); err != nil && ctx.Err() == nil {
			b.o.Log.Warn("blocked addresses: round failed", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(blockerTick):
		}
	}
}

// RunOnce ends what has expired and brings every firewall that is due in line.
func (b *Blocker) RunOnce(ctx context.Context) error {
	if _, err := b.store.ExpireBlocks(ctx); err != nil {
		return err
	}
	if err := b.store.watchFeeds(ctx); err != nil {
		return err
	}
	for range 100 { // the rest of very many comes with the next round
		f, err := b.store.claimFirewall(ctx, b.o.Instance)
		if err != nil || f == nil {
			return err
		}
		// A change that started ends during a shutdown; its time is bounded.
		sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), blockTimeout)
		err = b.sync(sctx, f)
		cancel()
		if err != nil {
			return err
		}
	}
	return nil
}

// claimFirewall takes one firewall that is due, or nil.
func (s *Store) claimFirewall(ctx context.Context, instance string) (*Firewall, error) {
	var id, org string
	err := s.pool.QueryRow(ctx, `WITH due AS (SELECT f.id FROM security_firewalls f JOIN organizations o ON o.id = f.org_id AND o.deleted_at IS NULL
			WHERE f.kind <> 'feed' AND f.next_sync_at <= $2 AND f.lease_until < now() ORDER BY f.next_sync_at LIMIT 1 FOR UPDATE OF f SKIP LOCKED)
		UPDATE security_firewalls x SET owner = $1, lease_until = now() + make_interval(secs => $3) FROM due WHERE x.id = due.id RETURNING x.id::text, x.org_id::text`,
		instance, s.clock(), blockLease.Seconds()).Scan(&id, &org)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Firewall(ctx, org, id)
}

// planned is a row of security_block_targets that a plan was made from.
type planned struct {
	block, address, state string
	until                 time.Time
}

func (s *Store) planFirewall(ctx context.Context, f *Firewall) (firewall.Plan, []planned, error) {
	rows, err := s.pool.Query(ctx, `SELECT b.id::text, b.address, t.state, b.expires_at FROM security_block_targets t JOIN security_blocks b ON b.id = t.block_id
		WHERE t.firewall_id = $1 AND t.state IN ('pending', 'applied', 'foreign', 'removing') ORDER BY b.created_at, b.id`, f.ID)
	if err != nil {
		return firewall.Plan{}, nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (planned, error) {
		var p planned
		return p, row.Scan(&p.block, &p.address, &p.state, &p.until)
	})
	plan := firewall.Plan{Owner: f.owner(), Unsettled: f.attempts > 0}
	for _, p := range list {
		a, ok := firewall.Canonical(p.address)
		if !ok {
			continue
		}
		e := firewall.Entry{Addr: a, Note: f.owner() + " until " + p.until.UTC().Format("2006-01-02 15:04Z")}
		switch p.state {
		case blockPending:
			plan.Add = append(plan.Add, e)
			plan.Unsettled = true // a pod may have stopped between writing and applying
		case blockApplied, blockForeign:
			plan.Keep = append(plan.Keep, e)
		case blockRemoving:
			plan.Unsettled = true
		}
	}
	return plan, list, err
}

func (b *Blocker) sync(ctx context.Context, f *Firewall) error {
	plan, list, err := b.store.planFirewall(ctx, f)
	if err != nil {
		return err
	}
	res, err := func() (firewall.Result, error) {
		key, err := b.store.firewallKey(ctx, f)
		if err != nil {
			return firewall.Result{}, err
		}
		fw, err := b.o.Connect(f, key)
		if err != nil {
			return firewall.Result{}, err
		}
		return fw.Apply(ctx, plan)
	}()
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	if err != nil {
		b.cSync.WithLabelValues(f.Kind, "error").Inc()
		b.o.Log.Warn("cannot change a firewall", "org_id", f.OrgID, "firewall", f.Name, "attempt", f.attempts+1, "err", err)
		return b.store.firewallFailed(fctx, b.o.Instance, f, oneLine(err.Error(), 900))
	}
	b.cSync.WithLabelValues(f.Kind, "ok").Inc()
	return b.store.firewallDone(fctx, b.o.Instance, f, list, res)
}

// firewallDone records what is at the firewall now. Only rows that are still what the plan was made from change: a block that ended while the
// firewall was being changed has to be taken out again.
func (s *Store) firewallDone(ctx context.Context, instance string, f *Firewall, list []planned, res firewall.Result) error {
	// First, so that a failure here repeats the round and the finding does not stay open.
	if f.FailingSince != nil {
		if err := s.firewallState(ctx, f, ""); err != nil {
			return err
		}
	}
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE security_firewalls SET owner = '', lease_until = 'epoch', attempts = 0, last_error = '', failing_since = NULL, last_ok_at = $3
			WHERE id = $1 AND owner = $2 AND lease_until > now()`, f.ID, instance, now)
		if err != nil || tag.RowsAffected() == 0 {
			return err // another pod took over, or the firewall was deleted
		}
		b := &pgx.Batch{}
		for _, p := range list {
			a, _ := firewall.Canonical(p.address)
			state := blockApplied
			switch {
			case p.state == blockRemoving:
				state = blockRemoved
			case slices.Contains(res.Foreign, a):
				state = blockForeign
			case slices.Contains(res.Gone, a):
				state = blockGone
			}
			if state != p.state {
				b.Queue(`UPDATE security_block_targets SET state = $4, changed_at = $5, failure_notified_at = NULL WHERE block_id = $1 AND firewall_id = $2 AND state = $3`,
					p.block, f.ID, p.state, state, now)
			}
		}
		b.Queue(`UPDATE security_firewalls SET next_sync_at = CASE
			WHEN EXISTS (SELECT 1 FROM security_block_targets WHERE firewall_id = $1 AND state IN ('pending', 'removing')) THEN $2::timestamptz
			WHEN EXISTS (SELECT 1 FROM security_block_targets WHERE firewall_id = $1 AND state IN ('applied', 'foreign')) THEN $3::timestamptz END WHERE id = $1`,
			f.ID, now, now.Add(reconcileEvery))
		return tx.SendBatch(ctx, b).Close()
	})
}

func (s *Store) firewallFailed(ctx context.Context, instance string, f *Firewall, msg string) error {
	now := s.clock()
	attempts := f.attempts + 1
	wait := min(30*time.Second<<min(attempts-1, 10), maxBlockWait)
	tag, err := s.pool.Exec(ctx, `UPDATE security_firewalls SET owner = '', lease_until = 'epoch', attempts = $3, last_error = $4, failing_since = coalesce(failing_since, $5),
		next_sync_at = $6 WHERE id = $1 AND owner = $2 AND lease_until > now()`, f.ID, instance, attempts, msg, now, now.Add(wait))
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	if attempts < notifyAttempts {
		return nil
	}
	return s.firewallTrouble(ctx, f, msg)
}

// firewallTrouble opens the finding and tells people once which addresses are not what they decided.
func (s *Store) firewallTrouble(ctx context.Context, f *Firewall, msg string) error {
	if err := s.firewallState(ctx, f, msg); err != nil {
		return err
	}
	route, err := s.loadRouting(ctx, f.OrgID)
	if err != nil {
		return err
	}
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE security_block_targets t SET failure_notified_at = $2 FROM security_blocks b WHERE b.id = t.block_id AND t.firewall_id = $1
			AND t.state IN ('pending', 'removing') AND t.failure_notified_at IS NULL RETURNING b.id::text, b.address, t.state`, f.ID, now)
		if err != nil {
			return err
		}
		var (
			first       string
			open, stuck []string
			id, addr    string
			state       string
		)
		if _, err := pgx.ForEachRow(rows, []any{&id, &addr, &state}, func() error {
			if first == "" || id+state < first {
				first = id + state
			}
			if state == blockPending {
				open = append(open, addr)
			} else {
				stuck = append(stuck, addr)
			}
			return nil
		}); err != nil || first == "" {
			return err
		}
		slices.Sort(open)
		slices.Sort(stuck)
		text := func(l notify.Lang) string {
			lines := []string{l.F("The firewall %s could not be updated: %s", f.Name, msg)}
			if len(open) > 0 {
				lines = append(lines, l.F("Not blocked there yet: %s", someOf(open)))
			}
			if len(stuck) > 0 {
				lines = append(lines, l.F("Still blocked there although the block has ended: %s", someOf(stuck)))
			}
			return strings.Join(append(lines, l.T("openlog keeps trying.")), "\n")
		}
		return s.announceBlock(ctx, tx, f.OrgID, route, blockNews{key: "failed:" + f.ID + ":" + first, id: f.ID, state: StatusOpen, severity: SeverityHigh,
			address: orDefault(strings.Join(append(open, stuck...)[:1], ""), "-"), at: now,
			title: func(l notify.Lang) string { return l.F("Firewall could not be updated: %s", f.Name) }, text: text}, "")
	})
}

func someOf(list []string) string {
	const most = 10
	if len(list) <= most {
		return strings.Join(list, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(list[:most], ", "), len(list)-most)
}

// firewallState keeps the finding about a firewall: open while msg says what is wrong, closed with "". It waits for the digest, because what it is
// about was told already.
func (s *Store) firewallState(ctx context.Context, f *Firewall, msg string) error {
	var obs []Observation
	scope := "firewall:" + f.ID
	if msg != "" {
		now := s.clock()
		obs = append(obs, Observation{Source: SourcePipeline, RuleID: RuleFirewallFailed, Kind: KindState, Severity: SeverityMedium, Scope: scope, ObservedAt: now,
			Title: "The firewall could not be updated: " + f.Name, Subject: Subject{Type: "firewall", ID: f.ID, Name: f.Name},
			Description: "openlog cannot bring the list of blocked addresses at this firewall up to date. Addresses may not be blocked there, or still be blocked after their time.",
			Remediation: "Look at the firewall in Security > Settings. openlog keeps trying and closes this finding when it works again.",
			Evidence:    []Evidence{{At: now, Text: msg}}})
	}
	_, err := s.syncStatesOf(ctx, f.OrgID, SourcePipeline, scope, obs)
	return err
}

// ---- lists that a firewall fetches ----

// ErrFeedUnknown says that there is no list with this token.
var ErrFeedUnknown = errors.New("unknown block list")

// Feed returns the addresses to block for the firewall that holds the token, and records that it fetched them: that is the moment they are
// blocked there, or no longer. Time is compared here, so that an address leaves the list on time even when no worker runs. want picks the
// addresses the caller asked for.
func (s *Store) Feed(ctx context.Context, tokenHash []byte, from string, want func(netip.Addr) bool) ([]netip.Addr, error) {
	var out []netip.Addr
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		out = nil
		now := s.clock()
		var id string
		err := tx.QueryRow(ctx, `UPDATE security_firewalls f SET last_fetch_at = $2, last_fetch_addr = $3 FROM organizations o WHERE o.id = f.org_id AND o.deleted_at IS NULL
			AND f.token_hash = $1 AND f.kind = 'feed' RETURNING f.id::text`, tokenHash, now, oneLine(from, 64)).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrFeedUnknown
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT b.id::text, b.address, t.state, b.ended_at IS NOT NULL OR b.expires_at <= $2 FROM security_block_targets t
			JOIN security_blocks b ON b.id = t.block_id WHERE t.firewall_id = $1 AND t.state IN ('pending', 'applied', 'removing') ORDER BY b.address, b.id FOR UPDATE OF t`, id, now)
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		for rows.Next() {
			var block, address, state string
			var over bool
			if err := rows.Scan(&block, &address, &state, &over); err != nil {
				rows.Close()
				return err
			}
			a, ok := firewall.Canonical(address)
			if !ok || !want(a) {
				continue
			}
			next := blockApplied
			if over || state == blockRemoving {
				// A block whose end is not written down yet stays as it is: it gets its "removed" from the next fetch.
				if next = blockRemoved; state != blockRemoving {
					continue
				}
			} else {
				out = append(out, a)
			}
			if next != state {
				b.Queue(`UPDATE security_block_targets SET state = $3, changed_at = $4, failure_notified_at = NULL WHERE block_id = $1 AND firewall_id = $2`, block, id, next, now)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		return tx.SendBatch(ctx, b).Close()
	})
	return slices.Compact(out), err
}

// watchFeeds notices a firewall that does not fetch its list although something in it has changed.
func (s *Store) watchFeeds(ctx context.Context) error {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT x.id::text, x.org_id::text, x.late FROM (
			SELECT f.id, f.org_id, f.failing_since, EXISTS (SELECT 1 FROM security_block_targets t WHERE t.firewall_id = f.id AND t.state IN ('pending', 'removing')
				AND t.changed_at < $1::timestamptz - make_interval(mins => coalesce((f.config->>'fetch_minutes')::int, 60) + 5)) AS late
			FROM security_firewalls f JOIN organizations o ON o.id = f.org_id AND o.deleted_at IS NULL WHERE f.kind = 'feed') x
		WHERE x.late OR x.failing_since IS NOT NULL`, now)
	if err != nil {
		return err
	}
	type feed struct {
		id, org string
		late    bool
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (feed, error) {
		var f feed
		return f, row.Scan(&f.id, &f.org, &f.late)
	})
	if err != nil {
		return err
	}
	for _, x := range list {
		f, err := s.Firewall(ctx, x.org, x.id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if !x.late {
			if err := s.firewallState(ctx, f, ""); err != nil {
				return err
			}
			if _, err := s.pool.Exec(ctx, `UPDATE security_firewalls SET failing_since = NULL, last_error = '' WHERE id = $1`, f.ID); err != nil {
				return err
			}
			continue
		}
		msg := "the firewall has never fetched its list"
		if f.LastFetchAt != nil {
			msg = "the firewall has not fetched its list since " + f.LastFetchAt.UTC().Format("2006-01-02 15:04 UTC")
		}
		if f.LastError == msg {
			// Said already; only a block that became late since then is news.
			var news bool
			if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_block_targets WHERE firewall_id = $1 AND state IN ('pending', 'removing') AND failure_notified_at IS NULL
				AND changed_at < $2)`, f.ID, now.Add(-time.Duration(f.Config.FetchMinutes+5)*time.Minute)).Scan(&news); err != nil {
				return err
			}
			if !news {
				continue
			}
		}
		if err := s.firewallTrouble(ctx, f, msg); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE security_firewalls SET failing_since = coalesce(failing_since, $2), last_error = $3 WHERE id = $1`, f.ID, now, msg); err != nil {
			return err
		}
	}
	return nil
}
