//go:build integration

// The snapshot log, the diff SQL and the bookkeeping of the differ against a single-node ClickHouse cluster with the full
// schema (test/integration/run.sh shared):
//
//	OPENLOG_TEST_CLICKHOUSE_ADDR=127.0.0.1:19010 go test -tags integration -count=1 ./internal/inventory
package inventory

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/schema"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

var connect = sync.OnceValues(func() (clickhouse.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")},
		Database: "default", User: "openlog", Password: "openlog"}, nil)
	if err != nil {
		return nil, err
	}
	ms, err := migrate.Load(schema.ClickHouseFS(), "clickhouse", "openlog")
	if err != nil {
		return nil, err
	}
	return conn, migrate.Run(ctx, conn, ms, quiet)
})

// harness is one tenant with its own clock.
type harness struct {
	t      *testing.T
	conn   clickhouse.Conn
	tenant string
	now    time.Time
	origin time.Time // midnight before the test began: fixed, because now moves on and may pass midnight
	ins    *faultyInserter
	d      *Differ
}

// faultyInserter writes through to ClickHouse, and stops before a table to stand in for a crash.
type faultyInserter struct {
	w       *clickhouse.ShardedWriter
	failOn  string
	inserts int
}

var errCrash = errors.New("crash")

func (f *faultyInserter) Insert(ctx context.Context, table string, key, cols []string, token string, rows [][]any) error {
	if len(rows) == 0 {
		return nil
	}
	if table == f.failOn {
		return errCrash
	}
	f.inserts++
	return f.w.Insert(ctx, table, key, cols, token, rows)
}

func newHarness(t *testing.T) *harness {
	if os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR") == "" {
		t.Skip("OPENLOG_TEST_CLICKHOUSE_ADDR is not set")
	}
	conn, err := connect()
	if err != nil {
		t.Fatal(err)
	}
	w, err := clickhouse.NewShardedWriter(t.Context(), conn, clickhouse.ShardedOptions{Database: "openlog", Cluster: "openlog"}, quiet, nil)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	h := &harness{t: t, conn: conn, tenant: "inv_" + hex.EncodeToString(b), now: time.Now().UTC().Truncate(time.Second), ins: &faultyInserter{w: w}}
	h.restart()
	return h
}

func (h *harness) restart() {
	h.origin = h.now.Truncate(24 * time.Hour).Add(-24 * time.Hour)
	h.d = NewDiffer(h.conn, h.ins, DifferOptions{Log: quiet, Now: func() time.Time { return h.now }})
}

func (h *harness) insert(table string, cols []string, rows [][]any) {
	h.t.Helper()
	if err := h.ins.w.Insert(h.t.Context(), table, shardKey, cols, rand.Text(), rows); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) items(host, id string, at time.Time, items ...[3]string) {
	h.t.Helper()
	rows := make([][]any, len(items))
	for i, it := range items {
		rows[i] = []any{h.tenant, host, id, at, it[0], it[1], it[2]}
	}
	h.insert("inventory_items", []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "category", "item_key", "data"}, rows)
}

// complete writes the marker, as the processor does, into the table the view reads.
func (h *harness) complete(host, id string, at time.Time, count int) {
	h.t.Helper()
	h.insert("inventory_snapshots", []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "item_count"},
		[][]any{{h.tenant, host, id, at, uint32(count)}})
}

func (h *harness) snapshot(host, id string, at time.Time, items ...[3]string) {
	h.t.Helper()
	h.items(host, id, at, items...)
	h.complete(host, id, at, len(items))
}

func (h *harness) run() error {
	_, err := h.d.Once(h.t.Context())
	return err
}

func (h *harness) mustRun() {
	h.t.Helper()
	if err := h.run(); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) changes(host string) []string {
	h.t.Helper()
	rows, err := h.conn.Query(h.t.Context(), `SELECT kind, category, item_key, explained_by, time, previous_time FROM openlog.inventory_changes FINAL
		WHERE tenant_id = $1 AND host_id = $2 ORDER BY time, category, item_key, kind`, h.tenant, host)
	if err != nil {
		h.t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var kind, category, key, by string
		var at, prev time.Time
		if err := rows.Scan(&kind, &category, &key, &by, &at, &prev); err != nil {
			h.t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s %s %s @%d<%d", kind, category, key, int(at.Sub(h.start()).Minutes()), int(prev.Sub(h.start()).Minutes())))
	}
	return out
}

func (h *harness) start() time.Time { return h.origin }

func (h *harness) want(host string, want ...string) {
	h.t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := h.changes(host); !reflect.DeepEqual(got, want) {
		h.t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestDifferLifecycle(t *testing.T) {
	h := newHarness(t)
	at := func(min int) time.Time { return h.start().Add(time.Duration(min) * time.Minute) }
	ssh, web := port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 1), port("tcp", "0.0.0.0", 80, "/usr/sbin/nginx", 2)

	h.snapshot("h1", "s1", at(0), ssh, user("root", 0, "/bin/sh"), pkg("nginx", "1"))
	h.mustRun()
	h.want("h1") // the first snapshot is no change

	h.snapshot("h1", "s2", at(60), ssh, web, user("root", 0, "/bin/sh"), pkg("nginx", "2"))
	h.mustRun()
	two := []string{"added listening_port tcp:0.0.0.0:80 @60<0", "changed package dpkg:nginx @60<0"}
	h.want("h1", two...)

	// Kafka delivers the snapshot again, items and marker.
	h.snapshot("h1", "s2", at(60), ssh, web, user("root", 0, "/bin/sh"), pkg("nginx", "2"))
	before := h.ins.inserts
	h.mustRun()
	h.want("h1", two...)
	if h.ins.inserts != before {
		t.Error("a redelivered snapshot was compared again")
	}

	// The marker is here and an item is not, even though another one came twice: nothing yet, and the next snapshot waits.
	h.items("h1", "s3", at(120), ssh, ssh, web, user("root", 0, "/bin/sh"))
	h.complete("h1", "s3", at(120), 4)
	h.snapshot("h1", "s4", at(180), ssh, web, user("root", 0, "/bin/sh"), user("eve", 1001, "/bin/sh"), pkg("nginx", "2"))
	h.mustRun()
	h.want("h1", two...)
	h.items("h1", "s3", at(120), pkg("nginx", "3"))
	h.mustRun()
	four := append(two, "changed package dpkg:nginx @120<60", "changed package dpkg:nginx @180<120", "added user eve @180<120")
	h.want("h1", four...)

	// An item that never comes: after the grace the snapshot is left out, and the next one is compared with the last whole one.
	h.items("h1", "s5", at(240), ssh)
	h.complete("h1", "s5", at(240), 5)
	h.snapshot("h1", "s6", at(300), ssh, web, user("root", 0, "/bin/sh"), pkg("nginx", "2"))
	h.mustRun()
	h.want("h1", four...)
	h.now = h.now.Add(31 * time.Minute)
	h.mustRun()
	five := append(four, "removed user eve @300<180")
	h.want("h1", five...)

	// Late and out of order.
	h.snapshot("h1", "s2b", at(90), ssh)
	h.snapshot("h1", "s99", h.now.Add(48*time.Hour), ssh)
	h.mustRun()
	h.want("h1", five...)

	// Another host and another tenant with the same host id have histories of their own.
	other := newHarness(t)
	other.snapshot("h1", "s1", at(0), ssh)
	other.mustRun()
	other.want("h1")
	h.want("h1", five...)
}

// A crash between the two writes repeats the comparison, with more snapshots waiting than before, and adds nothing.
func TestDifferCrashBetweenWrites(t *testing.T) {
	h := newHarness(t)
	at := func(min int) time.Time { return h.start().Add(time.Duration(min) * time.Minute) }
	a, b, c := user("a", 1001, "/bin/sh"), user("b", 1002, "/bin/sh"), user("c", 1003, "/bin/sh")
	h.snapshot("h", "s1", at(0), a)
	h.mustRun()
	h.snapshot("h", "s2", at(60), a, b)
	h.ins.failOn = "inventory_snapshot_log"
	if err := h.run(); !errors.Is(err, errCrash) {
		t.Fatalf("err = %v", err)
	}
	h.want("h", "added user b @60<0")
	h.snapshot("h", "s3", at(120), a, b, c)
	h.ins.failOn = "inventory_changes"
	h.restart()
	if err := h.run(); !errors.Is(err, errCrash) {
		t.Fatalf("err = %v", err)
	}
	h.ins.failOn = ""
	h.restart()
	h.mustRun()
	h.want("h", "added user b @60<0", "added user c @120<60")
}

// A category that comes back is compared with the last snapshot that had it, also when all of them are compared in one pass.
func TestDifferFailedCollector(t *testing.T) {
	for _, onePass := range []bool{false, true} {
		h := newHarness(t)
		at := func(min int) time.Time { return h.start().Add(time.Duration(min) * time.Minute) }
		u := user("root", 0, "/bin/sh")
		step := func() {
			if !onePass {
				h.mustRun()
			}
		}
		h.snapshot("h", "s1", at(0), u, pkg("bash", "1"), pkg("nginx", "1"))
		step()
		h.snapshot("h", "s2", at(60), u) // the package database was locked
		step()
		h.snapshot("h", "s3", at(120), u, pkg("bash", "1"), pkg("nginx", "2"), container("c", "web", "w:1", "1", ""), port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 1))
		h.mustRun()
		// nginx changed at some point since s1, and web is the host's first container. Ports were never collected before (every
		// host has some), so they have no history to differ from.
		h.want("h", "added container web @120<60", "changed package dpkg:nginx @120<0")
	}
}

// Services are derived from processes and packages: gone when those were looked at, not known when they were not.
func TestDifferServices(t *testing.T) {
	h := newHarness(t)
	at := func(min int) time.Time { return h.start().Add(time.Duration(min) * time.Minute) }
	base := [][3]string{pkg("bash", "1"), {"process", "/usr/bin/bash", `{"exe":"/usr/bin/bash"}`}}
	nginx := service("nginx", "package", "1", "nginx")
	h.snapshot("h", "s1", at(0), base...)
	h.snapshot("h", "s2", at(60), append(base, nginx)...)
	h.snapshot("h", "s3", at(120), base[1]) // no packages, and so no service either
	h.snapshot("h", "s4", at(180), append(base, nginx)...)
	h.snapshot("h", "s5", at(240), base...)
	h.mustRun()
	h.want("h", "added discovered_service nginx:package @60<0", "removed discovered_service nginx:package @240<180")
}

// What is stored of the baseline can be gone (it is kept for 7 days). Then the history starts again instead of reporting
// everything as new.
func TestDifferBaselineGone(t *testing.T) {
	h := newHarness(t)
	at := h.start()
	h.complete("h", "s1", at, 2)
	h.insert("inventory_snapshot_log", logColumns, [][]any{{h.tenant, "h", at, "s1", uint32(2), stateCompared, h.now}})
	h.snapshot("h", "s2", at.Add(time.Hour), user("a", 1, "x"), user("b", 2, "x"))
	h.snapshot("h", "s3", at.Add(2*time.Hour), user("a", 1, "x"))
	h.mustRun()
	h.want("h", "removed user b @120<60")
}
