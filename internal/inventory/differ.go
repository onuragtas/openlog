package inventory

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/store/clickhouse"
)

// The differ is a leader task and not a step of the processor. A snapshot is thousands of records that arrive in any
// number of Kafka batches, so the processor holding the last record does not hold the snapshot, and its database
// connection only writes. Reading back what is stored needs one reader that knows which snapshots are finished, once per
// installation, which is what the leader is.
//
// It keeps no state of its own. The work list and what became of each snapshot are in inventory_snapshot_log, changes are
// written before their snapshot is marked, and both tables replace a row that is written again. So a crash, a lost
// leadership or a second leader for a moment can repeat work and never add to it or skip it.
//
// Like the vulnerability matcher it reads across tenants, because it is a job of the installation; every row it writes
// carries its tenant and is read back only through the tenant-scoped query layer.

// States of a snapshot in inventory_snapshot_log.
const (
	stateWaiting  uint8 = 0
	stateCompared uint8 = 1
	stateSkipped  uint8 = 2
)

// DifferOptions configure a Differ.
type DifferOptions struct {
	Database string
	// Interval is how often new snapshots are looked for (default 1m).
	Interval time.Duration
	// Grace is how long a snapshot waits for items that have not arrived (default 30m). After that the next complete one
	// is compared with the last complete one.
	Grace time.Duration
	// MaxSnapshotsPerRun bounds one pass; the rest are taken by the next one.
	MaxSnapshotsPerRun int
	// Concurrency is the number of hosts compared at once (default 4).
	Concurrency int
	Log         *slog.Logger
	Registerer  prometheus.Registerer
	Now         func() time.Time
}

// Differ compares the snapshots of every host.
type Differ struct {
	conn clickhouse.Conn
	ins  BlockInserter
	o    DifferOptions

	cSnapshots *prometheus.CounterVec
	cChanges   *prometheus.CounterVec
	cErrors    prometheus.Counter
}

// NewDiffer creates a differ; call Run.
func NewDiffer(conn clickhouse.Conn, ins BlockInserter, o DifferOptions) *Differ {
	if o.Database == "" {
		o.Database = "openlog"
	}
	if o.Interval <= 0 {
		o.Interval = time.Minute
	}
	if o.Grace <= 0 {
		o.Grace = 30 * time.Minute
	}
	if o.MaxSnapshotsPerRun <= 0 {
		o.MaxSnapshotsPerRun = 20000
	}
	if o.Concurrency <= 0 {
		o.Concurrency = 4
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	d := &Differ{conn: conn, ins: ins, o: o,
		cSnapshots: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_inventory_snapshots_total",
			Help: "Inventory snapshots by what the comparison did with them."}, []string{"result"}),
		cChanges: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_inventory_changes_total",
			Help: "Inventory changes recorded, by category."}, []string{"category"}),
		cErrors: prometheus.NewCounter(prometheus.CounterOpts{Name: "openlog_inventory_diff_errors_total",
			Help: "Hosts whose snapshots could not be compared; they are tried again."}),
	}
	for _, r := range []string{"first", "compared", "incomplete", "outdated"} {
		d.cSnapshots.WithLabelValues(r)
	}
	if o.Registerer != nil {
		o.Registerer.MustRegister(d.cSnapshots, d.cChanges, d.cErrors)
	}
	return d
}

// Run compares every Interval until ctx is done.
func (d *Differ) Run(ctx context.Context) {
	t := time.NewTicker(d.o.Interval)
	defer t.Stop()
	for {
		if _, err := d.Once(ctx); err != nil && ctx.Err() == nil {
			d.o.Log.Warn("cannot record inventory changes; trying again", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

type snapshot struct {
	id     string
	time   time.Time
	items  uint32
	logged time.Time
}

type hostWork struct {
	tenantID, hostID string
	base             *snapshot
	waiting          []snapshot
}

// hostsPerWrite is how many hosts share one insert.
const hostsPerWrite = 200

// Once compares every snapshot that is ready and returns the number of changes recorded.
func (d *Differ) Once(ctx context.Context) (int, error) {
	work, err := d.work(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for i := 0; i < len(work); i += hostsPerWrite {
		n, err := d.batch(ctx, work[i:min(i+hostsPerWrite, len(work))])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func (d *Differ) batch(ctx context.Context, hosts []hostWork) (int, error) {
	var (
		mu      sync.Mutex
		changes []Change
		marks   []mark
		wg      sync.WaitGroup
		sem     = make(chan struct{}, d.o.Concurrency)
	)
	for _, h := range hosts {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			// What a host got through before an error stands: its marks say how far that was.
			c, m, err := d.host(ctx, h)
			if err != nil && ctx.Err() == nil {
				d.cErrors.Inc()
				d.o.Log.Warn("cannot compare inventory snapshots", "tenant_id", h.tenantID, "host_id", h.hostID, "err", err)
			}
			mu.Lock()
			defer mu.Unlock()
			changes, marks = append(changes, c...), append(marks, m...)
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	rows, err := changeRows(changes)
	if err != nil {
		return 0, err
	}
	// Changes first. The other way round a crash between the two would lose them.
	if err := insertAll(ctx, d.ins, "inventory_changes", changeColumns, rows); err != nil {
		return 0, fmt.Errorf("write inventory_changes: %w", err)
	}
	if err := insertAll(ctx, d.ins, "inventory_snapshot_log", logColumns, markRows(marks, d.o.Now())); err != nil {
		return len(changes), fmt.Errorf("write inventory_snapshot_log: %w", err)
	}
	for _, c := range changes {
		d.cChanges.WithLabelValues(c.Category).Inc()
	}
	return len(changes), nil
}

// host goes through a host's waiting snapshots in order.
func (d *Differ) host(ctx context.Context, h hostWork) ([]Change, []mark, error) {
	var changes []Change
	var marks []mark
	base := h.base
	decide := func(s snapshot, state uint8, result string) {
		marks = append(marks, mark{h.tenantID, h.hostID, s, state})
		d.cSnapshots.WithLabelValues(result).Inc()
	}
	now := d.o.Now()
	for _, s := range h.waiting {
		// Out of order (an agent that was offline), or from a clock in the future, which as a baseline would make every
		// later snapshot look outdated.
		if base != nil && !s.time.After(base.time) || s.time.After(now.Add(time.Hour)) {
			decide(s, stateSkipped, "outdated")
			continue
		}
		counts, err := d.counts(ctx, h, base, s)
		if err != nil {
			return changes, marks, err
		}
		if s.items == 0 || counts.total(1) < uint64(s.items) {
			if now.Sub(s.logged) < d.o.Grace {
				return changes, marks, nil // still arriving; what follows waits for it
			}
			decide(s, stateSkipped, "incomplete")
			continue
		}
		// The first snapshot is where the history starts. So is one whose predecessor is no longer stored whole: against
		// the part that is left, everything else would look new.
		if base == nil || counts.total(0) < uint64(base.items) {
			decide(s, stateCompared, "first")
			base = &s
			continue
		}
		found, err := d.compare(ctx, h, *base, s, counts, marks)
		if err != nil {
			return changes, marks, err
		}
		for i := range found {
			found[i].TenantID, found[i].HostID, found[i].Time, found[i].RecordedAt = h.tenantID, h.hostID, s.time, now
		}
		changes = append(changes, found...)
		decide(s, stateCompared, "compared")
		base = &s
	}
	return changes, marks, nil
}

// compare diffs two complete snapshots.
//
// A collector that fails leaves its category empty in a snapshot that is otherwise complete. Taken at its word that is
// every package removed and, an hour later, installed again. So a category with nothing in it is "not known": its removal
// is not recorded, and when it is back it is compared with the last snapshot that had it.
//
// Two of them can be empty on a healthy host. When no earlier snapshot had any, the first container or the first service is
// new, and not a collector that came back. Services are derived from the processes and packages, so they are left alone in a
// snapshot that lost either.
func (d *Differ) compare(ctx context.Context, h hostWork, base, cur snapshot, counts categoryCounts, marks []mark) ([]Change, error) {
	var both []string
	older := map[snapshot][]string{}
	for _, category := range Categories {
		n := counts[category]
		derived := category == "discovered_service"
		switch {
		case derived && (counts.gap("process") || counts.gap("package")):
		case n[1] == 0 && derived && n[0] > 0 && counts["process"][1] > 0:
			both = append(both, category) // looked for and not there
		case n[1] == 0:
		case n[0] > 0:
			both = append(both, category)
		default:
			prev, err := d.lastWith(ctx, h, category, base, marks)
			if err != nil {
				return nil, err
			}
			if prev != nil {
				older[*prev] = append(older[*prev], category)
			} else if derived || category == "container" {
				both = append(both, category)
			}
		}
	}
	older[base] = append(older[base], both...)
	var out []Change
	for prev, categories := range older {
		if len(categories) == 0 {
			continue
		}
		items, err := d.items(ctx, h, prev, cur, categories)
		if err != nil {
			return nil, err
		}
		for _, c := range Diff(items) {
			c.PreviousTime = prev.time
			out = append(out, c)
		}
	}
	return out, nil
}

func (d *Differ) query(ctx context.Context, params ch.Parameters, sql string) (driver.Rows, error) {
	return d.conn.Query(ch.Context(ctx, ch.WithParameters(params)), sql)
}

// logSQL is the snapshot log with one row per snapshot, whether or not a merge has replaced its rows yet.
const logSQL = `SELECT tenant_id, host_id, snapshot_time, snapshot_id, max(item_count) AS items, max(state) AS st,
			toUnixTimestamp(min(logged_at)) AS logged
		FROM %s.inventory_snapshot_log GROUP BY tenant_id, host_id, snapshot_time, snapshot_id`

// work lists the hosts with waiting snapshots, each with the snapshot it was last compared at.
func (d *Differ) work(ctx context.Context) ([]hostWork, error) {
	log := fmt.Sprintf(logSQL, d.o.Database)
	rows, err := d.conn.Query(ctx, fmt.Sprintf(`SELECT tenant_id, host_id, toUnixTimestamp64Nano(snapshot_time), snapshot_id, items, logged
		FROM (%s) WHERE st = 0 ORDER BY tenant_id, host_id, snapshot_time, snapshot_id LIMIT %d`, log, d.o.MaxSnapshotsPerRun))
	if err != nil {
		return nil, fmt.Errorf("read waiting snapshots: %w", err)
	}
	defer rows.Close()
	var out []hostWork
	index := map[[2]string]int{}
	for rows.Next() {
		var tenantID, hostID, id string
		var ns int64
		var items, logged uint32
		if err := rows.Scan(&tenantID, &hostID, &ns, &id, &items, &logged); err != nil {
			return nil, err
		}
		key := [2]string{tenantID, hostID}
		i, ok := index[key]
		if !ok {
			i = len(out)
			index[key] = i
			out = append(out, hostWork{tenantID: tenantID, hostID: hostID})
		}
		out[i].waiting = append(out[i].waiting, snapshot{id, time.Unix(0, ns).UTC(), items, time.Unix(int64(logged), 0)})
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return nil, err
	}

	bases, err := d.conn.Query(ctx, fmt.Sprintf(`SELECT tenant_id, host_id,
		toUnixTimestamp64Nano(maxIf(snapshot_time, st = 1)), argMaxIf(snapshot_id, snapshot_time, st = 1), argMaxIf(items, snapshot_time, st = 1)
		FROM (%s) GROUP BY tenant_id, host_id HAVING countIf(st = 0) > 0 AND countIf(st = 1) > 0`, log))
	if err != nil {
		return nil, fmt.Errorf("read compared snapshots: %w", err)
	}
	defer bases.Close()
	for bases.Next() {
		var tenantID, hostID, id string
		var ns int64
		var items uint32
		if err := bases.Scan(&tenantID, &hostID, &ns, &id, &items); err != nil {
			return nil, err
		}
		if i, ok := index[[2]string{tenantID, hostID}]; ok {
			out[i].base = &snapshot{id: id, time: time.Unix(0, ns).UTC(), items: items}
		}
	}
	return out, bases.Err()
}

// categoryCounts holds, per category, the number of items in the baseline and in the current snapshot.
type categoryCounts map[string][2]uint64

func (c categoryCounts) total(side int) uint64 {
	var n uint64
	for _, v := range c {
		n += v[side]
	}
	return n
}

// gap reports a category that only one of the two snapshots has.
func (c categoryCounts) gap(category string) bool {
	return (c[category][0] == 0) != (c[category][1] == 0)
}

// counts are distinct: Kafka delivers at least once, and a record that arrived twice does not make up for one that is missing.
func (d *Differ) counts(ctx context.Context, h hostWork, base *snapshot, cur snapshot) (categoryCounts, error) {
	prev := snapshot{time: cur.time}
	if base != nil {
		prev = *base
	}
	rows, err := d.query(ctx, pairParams(h, prev, cur), fmt.Sprintf(`SELECT category,
		uniqExactIf(item_key, snapshot_id = {prev:String}), uniqExactIf(item_key, snapshot_id = {cur:String})
		FROM %s.inventory_items WHERE %s GROUP BY category`, d.o.Database, pairWhere))
	if err != nil {
		return nil, fmt.Errorf("count snapshot items: %w", err)
	}
	defer rows.Close()
	out := categoryCounts{}
	for rows.Next() {
		var category string
		var n [2]uint64
		if err := rows.Scan(&category, &n[0], &n[1]); err != nil {
			return nil, err
		}
		out[category] = n
	}
	return out, rows.Err()
}

// pairWhere selects the items of two snapshots. The two times are for the partitions, which are by day.
const pairWhere = `tenant_id = {tenant_id:String} AND host_id = {host_id:String} AND snapshot_id IN ({prev:String}, {cur:String})
		AND snapshot_time IN (fromUnixTimestamp64Nano({prev_ns:Int64}), fromUnixTimestamp64Nano({cur_ns:Int64}))`

func pairParams(h hostWork, prev, cur snapshot) ch.Parameters {
	return ch.Parameters{"tenant_id": h.tenantID, "host_id": h.hostID, "prev": prev.id, "cur": cur.id,
		"prev_ns": fmt.Sprint(prev.time.UnixNano()), "cur_ns": fmt.Sprint(cur.time.UnixNano())}
}

// wholeCategories are the ones Diff has to see every item of, because their items stand for one another.
const wholeCategories = `'container', 'discovered_service', 'listening_port'`

// items reads the items that differ between two snapshots. Nearly all packages, units and users are the same in both, and
// they stay in ClickHouse.
func (d *Differ) items(ctx context.Context, h hostWork, prev, cur snapshot, categories []string) ([]RawItem, error) {
	params := pairParams(h, prev, cur)
	params["categories"] = stringArray(categories)
	rows, err := d.query(ctx, params, fmt.Sprintf(`SELECT category, item_key,
			countIf(snapshot_id = {prev:String}) > 0 AS in_old, countIf(snapshot_id = {cur:String}) > 0 AS in_new,
			minIf(data, snapshot_id = {prev:String}) AS old_data, minIf(data, snapshot_id = {cur:String}) AS new_data
		FROM %s.inventory_items WHERE %s AND has({categories:Array(String)}, category)
		GROUP BY category, item_key
		HAVING in_old != in_new OR old_data != new_data OR category IN (%s)
		ORDER BY category, item_key`, d.o.Database, pairWhere, wholeCategories))
	if err != nil {
		return nil, fmt.Errorf("diff snapshots: %w", err)
	}
	defer rows.Close()
	var out []RawItem
	for rows.Next() {
		var r RawItem
		var inOld, inNew uint8
		if err := rows.Scan(&r.Category, &r.Key, &inOld, &inNew, &r.Old, &r.New); err != nil {
			return nil, err
		}
		r.InOld, r.InNew = inOld != 0, inNew != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// lastWith finds the newest compared snapshot before base that has items of the category, or nil: then the category is new
// here (an agent that learned to collect it, a runtime installed today) and has no history to compare with.
func (d *Differ) lastWith(ctx context.Context, h hostWork, category string, base snapshot, marks []mark) (*snapshot, error) {
	params := pairParams(h, base, base)
	params["category"] = category
	var fresh []string // compared in this pass and not stored yet
	for _, m := range marks {
		if m.state == stateCompared {
			fresh = append(fresh, m.id)
		}
	}
	params["fresh"] = stringArray(fresh)
	rows, err := d.query(ctx, params, fmt.Sprintf(`SELECT snapshot_id, toUnixTimestamp64Nano(max(snapshot_time)) AS ns
		FROM %[1]s.inventory_items
		WHERE tenant_id = {tenant_id:String} AND host_id = {host_id:String} AND category = {category:String}
			AND snapshot_time < fromUnixTimestamp64Nano({cur_ns:Int64})
			AND (has({fresh:Array(String)}, snapshot_id) OR snapshot_id GLOBAL IN (SELECT snapshot_id FROM %[1]s.inventory_snapshot_log
				WHERE tenant_id = {tenant_id:String} AND host_id = {host_id:String} AND state = 1))
		GROUP BY snapshot_id ORDER BY ns DESC LIMIT 1`, d.o.Database))
	if err != nil {
		return nil, fmt.Errorf("find the last snapshot with %s items: %w", category, err)
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var s snapshot
	var ns int64
	if err := rows.Scan(&s.id, &ns); err != nil {
		return nil, err
	}
	s.time = time.Unix(0, ns).UTC()
	return &s, rows.Err()
}

// stringArray renders an Array(String) query parameter.
func stringArray(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
	}
	return "[" + strings.Join(quoted, ",") + "]"
}
