package security

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

const (
	machinesEvery = 5 * time.Minute
	// machineOrgs is how many organizations one round looks at; a round comes every minute.
	machineOrgs    = 50
	ruleMachineNew = "machine-new"
	// NetworkObserver is the prefix of an observer that is the scanner in a network.
	NetworkObserver = "network:"
	// MaxMachineBulk is how many machines one decision may name.
	MaxMachineBulk = 200
)

const machineColumns = `m.id::text, m.mac, m.address, m.addresses, m.first_address, m.first_observer, m.name, m.gateway, m.ports, m.seen_by, m.evidence, m.probed_at,
	m.first_seen_at, m.last_seen_at, m.announce, m.decision, m.reason, m.ignored_until, m.decided_email, m.decided_at, m.host_id, m.closed_at`

// machineState is what a machine counts as now: one that was ignored until a date is new after it.
const machineState = `(CASE WHEN m.decision = '' OR (m.decision = 'ignored' AND m.ignored_until <= $2) THEN 'new' ELSE m.decision END)`

func scanMachine(row pgx.CollectableRow) (*Machine, error) {
	var (
		m                                 Machine
		addresses, ports, seenBy, evident []byte
	)
	if err := row.Scan(&m.ID, &m.MAC, &m.Address, &addresses, &m.FirstAddress, &m.FirstObserver, &m.Name, &m.Gateway, &ports, &seenBy, &evident, &m.ProbedAt,
		&m.FirstSeenAt, &m.LastSeenAt, &m.Announce, &m.Decision, &m.Reason, &m.IgnoredUntil, &m.DecidedEmail, &m.DecidedAt, &m.HostID, &m.ClosedAt); err != nil {
		return nil, err
	}
	return &m, errors.Join(json.Unmarshal(addresses, &m.Addresses), json.Unmarshal(ports, &m.Ports), json.Unmarshal(seenBy, &m.SeenBy), json.Unmarshal(evident, &m.Evidence))
}

// State is the decision that holds at a time.
func (m *Machine) State(now time.Time) string {
	if m.Decision == "" || (m.Decision == MachineIgnored && m.IgnoredUntil != nil && !m.IgnoredUntil.After(now)) {
		return MachineNew
	}
	return m.Decision
}

// saveSightings reconciles the stored machines of an organization with what was seen. probe is the network that the scanner looked at, or
// "" for the regular look at the inventories.
func (s *Store) saveSightings(ctx context.Context, orgID string, hosts []HostNetwork, probe string, probed []ProbedMachine) (machineChanges, error) {
	now := s.clock()
	known := newKnownHosts(hosts, now)
	var (
		list      []sighting
		observers []string
		out       machineChanges
	)
	if probe == "" {
		list = hostSightings(hosts, now)
		for _, x := range list {
			if !slices.Contains(observers, x.observer.ID) {
				observers = append(observers, x.observer.ID)
			}
		}
	} else {
		observers = []string{NetworkObserver + probe}
		for i := range probed {
			p := &probed[i]
			if a, ok := machineAddr(p.Address); ok {
				list = append(list, sighting{observer: MachineObserver{ID: observers[0], Name: probe, Via: ViaProbe}, addr: a, mac: machineMAC(p.MAC), ports: p.Ports, at: now, probe: p})
			}
		}
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		// The row serializes the writers: the engine, and every scanner that reports.
		if _, err := tx.Exec(ctx, `INSERT INTO network_discovery (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			return err
		}
		var alerts bool
		if err := tx.QueryRow(ctx, `SELECT alert_new FROM network_discovery WHERE org_id = $1 FOR UPDATE`, orgID).Scan(&alerts); err != nil {
			return err
		}
		// Who was away for long starts to learn again: what happened in between is not news of today.
		rows, err := tx.Query(ctx, `INSERT INTO network_observers AS o (org_id, observer, first_at, last_at) SELECT $1, unnest($2::text[]), $3, $3
			ON CONFLICT (org_id, observer) DO UPDATE SET last_at = EXCLUDED.last_at, first_at = CASE WHEN o.last_at < $4 THEN EXCLUDED.first_at ELSE o.first_at END
			RETURNING observer, first_at`, orgID, observers, now, now.Add(-observerForgotten))
		if err != nil {
			return err
		}
		learned := map[string]bool{}
		var (
			observer string
			first    time.Time
		)
		if _, err := pgx.ForEachRow(rows, []any{&observer, &first}, func() error {
			learned[observer] = now.Sub(first) >= machineLearning
			return nil
		}); err != nil {
			return err
		}
		if rows, err = tx.Query(ctx, `SELECT `+machineColumns+` FROM network_machines m WHERE m.org_id = $1 ORDER BY m.id FOR UPDATE`, orgID); err != nil {
			return err
		}
		stored, err := pgx.CollectRows(rows, scanMachine)
		if err != nil {
			return err
		}
		out = reconcileMachines(stored, list, known, func(o string) bool { return learned[o] }, alerts, now)
		b := &pgx.Batch{}
		if len(out.Delete) > 0 {
			b.Queue(`DELETE FROM network_machines WHERE org_id = $1 AND id = ANY($2::uuid[])`, orgID, out.Delete)
		}
		for _, m := range out.Save {
			queueMachine(b, orgID, m)
		}
		return tx.SendBatch(ctx, b).Close()
	})
	return out, err
}

func queueMachine(b *pgx.Batch, orgID string, m *Machine) {
	args := []any{orgID, nullID(m.ID), m.MAC, m.Address, jsonList(m.Addresses), m.Name, m.Gateway, jsonList(m.Ports), jsonList(m.SeenBy), m.Evidence, m.ProbedAt, m.FirstSeenAt, m.LastSeenAt, m.HostID, m.ClosedAt}
	if m.ID == "" {
		b.Queue(`INSERT INTO network_machines (org_id, id, mac, address, addresses, name, gateway, ports, seen_by, evidence, probed_at, first_seen_at, last_seen_at, host_id, closed_at,
			first_address, first_observer, announce) VALUES ($1, coalesce($2::uuid, gen_random_uuid()), $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
			append(args, m.FirstAddress, m.FirstObserver, m.Announce)...)
		return
	}
	b.Queue(`UPDATE network_machines SET mac = $3, address = $4, addresses = $5, name = $6, gateway = $7, ports = $8, seen_by = $9, evidence = $10, probed_at = $11, first_seen_at = $12,
		last_seen_at = $13, host_id = $14, closed_at = $15, decision = $16, reason = $17, ignored_until = $18, decided_email = $19, decided_at = $20 WHERE org_id = $1 AND id = $2`,
		append(args, m.Decision, m.Reason, m.IgnoredUntil, m.DecidedEmail, m.DecidedAt)...)
}

func jsonList[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// ---- the regular look ----

type machineOrg struct{ orgID, tenantID string }

func (s *Store) claimMachineOrgs(ctx context.Context) ([]machineOrg, error) {
	now := s.clock()
	if _, err := s.pool.Exec(ctx, `INSERT INTO network_discovery (org_id, next_run_at) SELECT o.id, $1 FROM organizations o
		WHERE o.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM network_discovery x WHERE x.org_id = o.id) ON CONFLICT DO NOTHING`, now); err != nil {
		return nil, err
	}
	// Whoever takes an organization moves its next look on, so no lease is needed: after a crash it is looked at five minutes later.
	rows, err := s.pool.Query(ctx, `WITH due AS (SELECT x.org_id FROM network_discovery x JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
			WHERE x.next_run_at <= $1 ORDER BY x.next_run_at LIMIT $2 FOR UPDATE OF x SKIP LOCKED)
		UPDATE network_discovery d SET next_run_at = $3 FROM due, organizations o WHERE d.org_id = due.org_id AND o.id = d.org_id RETURNING d.org_id::text, o.tenant_id`,
		now, machineOrgs, now.Add(machinesEvery))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (machineOrg, error) {
		var x machineOrg
		return x, row.Scan(&x.orgID, &x.tenantID)
	})
}

// machines looks at the networks of the organizations that are due, and keeps the findings about new machines.
func (e *Engine) machines(ctx context.Context) error {
	if e.o.Machines == nil {
		return nil
	}
	orgs, err := e.store.claimMachineOrgs(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, o := range orgs {
		err := e.machinesOf(ctx, o)
		if err != nil {
			errs = append(errs, fmt.Errorf("organization %s: %w", o.orgID, err))
		}
		msg := ""
		if err != nil {
			msg = Clean(err.Error(), 2000)
		}
		if _, err := e.store.pool.Exec(ctx, `UPDATE network_discovery SET last_run_at = $2, last_error = $3 WHERE org_id = $1`, o.orgID, e.store.clock(), msg); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (e *Engine) machinesOf(ctx context.Context, o machineOrg) error {
	hosts, truncated, err := e.o.Machines.HostNetworks(ctx, o.tenantID, e.store.clock())
	if errors.Is(err, ErrLimit) {
		return errors.New("the organization has too many hosts to compare their networks")
	}
	if err != nil {
		return err
	}
	ch, err := e.store.saveSightings(ctx, o.orgID, hosts, "", nil)
	if err != nil {
		return err
	}
	if !e.o.RulesDisabled {
		if err := e.newMachineFindings(ctx, o); err != nil {
			return err
		}
	}
	if truncated || ch.Dropped > 0 {
		return fmt.Errorf("there are more machines than openlog keeps (%d); the others are not listed", maxMachines)
	}
	return nil
}

// newMachineFindings makes the findings equal to the announced machines nobody has decided about.
func (e *Engine) newMachineFindings(ctx context.Context, o machineOrg) error {
	rules, err := e.store.sensorRules(ctx, o.orgID)
	if err != nil {
		return err
	}
	now := e.store.clock()
	rows, err := e.store.pool.Query(ctx, `SELECT `+machineColumns+` FROM network_machines m JOIN network_discovery d ON d.org_id = m.org_id AND d.alert_new
		WHERE m.org_id = $1 AND m.announce AND m.host_id = '' AND `+machineState+` = 'new' ORDER BY m.first_seen_at, m.id LIMIT $3`, o.orgID, now, maxHostStates)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, scanMachine)
	if err != nil {
		return err
	}
	states := make([]hostState, len(list))
	for i, m := range list {
		states[i] = hostState{host: m.FirstObserver, name: m.observerName(m.FirstObserver), detail: m.FirstAddress.String(), text: m.text(), at: now}
	}
	run := &sensorRun{e: e, st: &sensorStream{OrgID: o.orgID, TenantID: o.tenantID}, rules: rules, now: now}
	return run.syncState(ctx, StateMachineNew, states)
}

func (m *Machine) observerName(id string) string {
	for _, o := range m.SeenBy {
		if o.ID == id {
			return o.Name
		}
	}
	return strings.TrimPrefix(id, NetworkObserver)
}

func (m *Machine) text() string {
	text := "a machine without an agent at " + m.Address.String()
	if m.Name != "" {
		text += " (" + m.Name + ")"
	}
	if m.MAC != "" {
		text += ", hardware address " + m.MAC
	}
	return text + ", first seen at " + m.FirstSeenAt.UTC().Format(time.RFC3339) + " by " + cmp.Or(m.observerName(m.FirstObserver), m.FirstObserver)
}

// SaveProbe stores what the scanner found in the network of the scan it holds. A scanner reads answers of machines that may be hostile, so
// only addresses of that network count.
func (s *Store) SaveProbe(ctx context.Context, orgID, jobID, apiKeyID string, hosts []HostNetwork, found []ProbedMachine) error {
	j, err := s.HeldScan(ctx, orgID, jobID, apiKeyID)
	if err != nil {
		return err
	}
	if j.Scan != scantarget.ScanDiscovery {
		return ErrNotFound
	}
	network, err := scantarget.Network(j.Ref)
	if err != nil {
		return invalid("network", "%v", err)
	}
	allowed := scantarget.NetworkAddrs(network)
	if len(found) > len(allowed) {
		return invalid("machines", "at most %d", len(allowed))
	}
	clean := make([]ProbedMachine, 0, len(found))
	for _, m := range found {
		a, err := netip.ParseAddr(m.Address)
		if err != nil || !slices.Contains(allowed, a) {
			return invalid("machines.address", "%q is not in %s", oneLine(m.Address, 100), network)
		}
		if len(m.Ports) > maxMachinePorts || len(m.TLSNames) > 50 {
			return invalid("machines", "too many values at %s", a)
		}
		m.Name, m.SSHBanner, m.HTTPTitle = oneLine(m.Name, 300), Mask(oneLine(m.SSHBanner, 255)), Mask(oneLine(m.HTTPTitle, 200))
		names := []string{}
		for _, n := range m.TLSNames {
			if n = oneLine(n, 253); n != "" && len(names) < 5 {
				names = append(names, n)
			}
		}
		m.TLSNames = names
		clean = append(clean, m)
	}
	if _, err = s.saveSightings(ctx, orgID, hosts, network.String(), clean); err != nil {
		return err
	}
	return s.saveMachinePorts(ctx, orgID, j, clean) // scan_ports.go
}

// ---- what people see and decide ----

// MachineFilter selects machines.
type MachineFilter struct {
	States []string // empty = all that have no agent
	// Closed lists those that got an agent instead.
	Closed bool
	// Query is a part of the address, the name or the hardware address.
	Query  string
	Sort   string // a key of MachineSorts
	Asc    bool
	Limit  int
	Offset int
}

// MachineSorts are the columns a list can be sorted by.
var MachineSorts = map[string]string{"address": "m.address", "name": "lower(m.name)", "first_seen": "m.first_seen_at", "last_seen": "m.last_seen_at"}

// MachineList is one page, with the counts of all machines.
type MachineList struct {
	Machines []*Machine
	Total    int
	ByState  map[string]int // without the closed ones
	Closed   int
}

// Machines lists machines without an agent.
func (s *Store) Machines(ctx context.Context, orgID string, f MachineFilter) (*MachineList, error) {
	now := s.clock()
	out := &MachineList{ByState: map[string]int{MachineNew: 0, MachineInstall: 0, MachineCannotInstall: 0, MachineNotOurs: 0, MachineIgnored: 0}}
	rows, err := s.pool.Query(ctx, `SELECT m.host_id <> '', `+machineState+`, count(*) FROM network_machines m WHERE m.org_id = $1 GROUP BY 1, 2`, orgID, now)
	if err != nil {
		return nil, err
	}
	var (
		closed bool
		state  string
		n      int
	)
	if _, err := pgx.ForEachRow(rows, []any{&closed, &state, &n}, func() error {
		if closed {
			out.Closed += n
		} else {
			out.ByState[state] += n
		}
		return nil
	}); err != nil {
		return nil, err
	}
	where := ` FROM network_machines m WHERE m.org_id = $1 AND (m.host_id <> '') = $3 AND (cardinality($4::text[]) = 0 OR ` + machineState + ` = ANY($4))
		AND ($5 = '' OR strpos(lower(concat_ws(' ', m.name, m.mac, host(m.address), (SELECT string_agg(a->>'address', ' ') FROM jsonb_array_elements(m.addresses) a),
			m.evidence->>'ssh_banner')), lower($5)) > 0)`
	args := []any{orgID, now, f.Closed, jsonList(f.States), f.Query}
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&out.Total); err != nil {
		return nil, err
	}
	col, dir := cmp.Or(MachineSorts[f.Sort], MachineSorts["last_seen"]), "DESC"
	if f.Asc {
		dir = "ASC"
	}
	rows, err = s.pool.Query(ctx, `SELECT `+machineColumns+where+fmt.Sprintf(` ORDER BY %s %s, m.address, m.id LIMIT %d OFFSET %d`, col, dir, max(1, f.Limit), max(0, f.Offset)), args...)
	if err != nil {
		return nil, err
	}
	out.Machines, err = pgx.CollectRows(rows, scanMachine)
	return out, err
}

// DecideMachines records what a person decided about machines and returns how many there were. state new takes a decision back.
func (s *Store) DecideMachines(ctx context.Context, orgID string, ids []string, state, reason string, until *time.Time, a Actor) (int, error) {
	now := s.clock()
	reason = oneLine(reason, 500)
	if len(ids) == 0 || len(ids) > MaxMachineBulk {
		return 0, invalid("ids", "between 1 and %d machines", MaxMachineBulk)
	}
	for _, id := range ids {
		if !validID(id) {
			return 0, ErrNotFound
		}
	}
	switch state {
	case MachineNew:
		reason = ""
	case MachineInstall, MachineNotOurs:
	case MachineCannotInstall:
		if reason == "" {
			return 0, invalid("reason", "say why no agent can be installed")
		}
	case MachineIgnored:
		if until == nil || !until.After(now) || until.After(now.Add(366*24*time.Hour)) {
			return 0, invalid("until", "must be a date in the next year")
		}
	default:
		return 0, invalid("state", "must be new, install, cannot_install, not_ours or ignored")
	}
	if state != MachineIgnored {
		until = nil
	}
	decision := state
	if state == MachineNew {
		decision = ""
	}
	n := 0
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE network_machines SET decision = $3, reason = $4, ignored_until = $5, decided_by = $6, decided_email = $7, decided_at = $8
			WHERE org_id = $1 AND id = ANY($2::uuid[]) RETURNING host(address)`, orgID, ids, decision, reason, until, nullID(a.UserID), a.Email, now)
		if err != nil {
			return err
		}
		addresses, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if n = len(addresses); n == 0 {
			return ErrNotFound
		}
		// The finding about it opens or closes with the next look, which is now.
		b := &pgx.Batch{}
		b.Queue(`UPDATE network_discovery SET next_run_at = $2 WHERE org_id = $1`, orgID, now)
		slices.Sort(addresses)
		audit(b, orgID, a, "discovery.machine.decide", "network_machine", ids[0], map[string]any{"state": state, "reason": reason, "until": until, "machines": n,
			"addresses": addresses[:min(len(addresses), 50)]})
		return tx.SendBatch(ctx, b).Close()
	})
	return n, err
}

// DiscoveryStatus is the setting of an organization, and how the looks go.
type DiscoveryStatus struct {
	AlertNew  bool
	LastRunAt *time.Time
	LastError string
	// Observers are the hosts that reported neighbours in the last day.
	Observers int
	// LearningUntil is when the first observer has looked for long enough; nil = it has, or there is none.
	LearningUntil *time.Time
}

// Discovery returns the setting.
func (s *Store) Discovery(ctx context.Context, orgID string) (*DiscoveryStatus, error) {
	var (
		x     DiscoveryStatus
		first *time.Time
		now   = s.clock()
	)
	err := s.pool.QueryRow(ctx, `SELECT coalesce(d.alert_new, false), d.last_run_at, coalesce(d.last_error, ''),
		(SELECT count(*) FROM network_observers o WHERE o.org_id = $1 AND o.last_at > $2 AND o.observer NOT LIKE 'network:%'), (SELECT min(first_at) FROM network_observers o WHERE o.org_id = $1)
		FROM (SELECT 1) one LEFT JOIN network_discovery d ON d.org_id = $1`, orgID, now.Add(-hostAddressFresh)).Scan(&x.AlertNew, &x.LastRunAt, &x.LastError, &x.Observers, &first)
	if err == nil && first != nil && first.Add(machineLearning).After(now) {
		x.LearningUntil = ptr(first.Add(machineLearning))
	}
	return &x, err
}

// SetDiscovery changes the setting.
func (s *Store) SetDiscovery(ctx context.Context, orgID string, alertNew bool, a Actor) error {
	now := s.clock()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO network_discovery (org_id, alert_new, next_run_at, updated_by, updated_at) VALUES ($1, $2, $3, $4, $3)
		ON CONFLICT (org_id) DO UPDATE SET alert_new = EXCLUDED.alert_new, next_run_at = EXCLUDED.next_run_at, updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`,
		orgID, alertNew, now, nullID(a.UserID))
	audit(b, orgID, a, "discovery.settings.update", "organization", orgID, map[string]any{"alert_new": alertNew})
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// WithoutSensor returns those of the hosts that have no security sensor.
func (s *Store) WithoutSensor(ctx context.Context, orgID string, hosts []HostNetwork) ([]HostNetwork, error) {
	rows, err := s.pool.Query(ctx, `SELECT host_id FROM security_sensors WHERE org_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	var id string
	if _, err := pgx.ForEachRow(rows, []any{&id}, func() error { have[id] = true; return nil }); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(hosts), func(h HostNetwork) bool { return have[h.HostID] }), nil
}

// KnownAddresses returns the addresses in a network that belong to hosts with an agent. The scanner leaves them out.
func KnownAddresses(hosts []HostNetwork, network netip.Prefix, now time.Time) []string {
	out := []string{}
	for a := range newKnownHosts(hosts, now).fresh {
		if network.Contains(a) {
			out = append(out, a.String())
		}
	}
	slices.Sort(out)
	return out
}

// HostNetworksOf lists the private networks that hosts have an address in, in parts that can be searched, with the number of hosts in each.
func HostNetworksOf(hosts []HostNetwork, now time.Time) map[netip.Prefix]int {
	out := map[netip.Prefix]int{}
	for _, h := range hosts {
		if now.Sub(h.ReportedAt) > hostAddressFresh {
			continue
		}
		mine := map[netip.Prefix]bool{}
		for _, i := range h.Interfaces {
			if hostVirtualInterface.MatchString(i.Name) {
				continue
			}
			for _, s := range i.Addresses {
				p, err := netip.ParsePrefix(s)
				if err != nil || !p.Addr().Is4() || p.Bits() > 30 {
					continue // a cloud gives its machines a /32, which says nothing about the network
				}
				if p.Bits() < 22 {
					p = netip.PrefixFrom(p.Addr(), 24) // the part around the host
				}
				if n, err := scantarget.Network(p.String()); err == nil {
					mine[n] = true
				}
			}
		}
		for n := range mine {
			out[n]++
		}
	}
	return out
}
