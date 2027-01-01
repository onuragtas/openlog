//go:build integration

package security

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func sum(c string) string { return strings.Repeat(c, 64) }

func prog(path, hash, unit string) sensorevent.Program {
	return sensorevent.Program{Path: path, SHA256: hash, Units: []string{unit}, Size: 10}
}

func (e *sensorEnv) programs(host string, list ...sensorevent.Program) {
	e.Helper()
	e.send(host, sensorevent.KindPrograms, sensorevent.Programs{Programs: list})
}

func (e *sensorEnv) built(job, number, commit string, hashes ...string) {
	e.Helper()
	var list []Artifact
	for _, h := range hashes {
		if strings.HasPrefix(h, "sha256:") {
			list = append(list, Artifact{Image: "registry.example.com/shop/api", Digest: h})
		} else {
			list = append(list, Artifact{Path: "dist/api", SHA256: h})
		}
	}
	_, err := e.s.AddBuild(e.ctx, e.org, Build{Job: job, Number: number, Commit: commit}, list, Actor{APIKeyName: "ci"})
	e.must(err)
}

func (e *sensorEnv) origin(state string) {
	e.Helper()
	_, err := e.s.UpdateOriginSettings(e.ctx, e.org, OriginSettings{State: state, Paths: []string{"/opt/*/*"}, ImagePrefixes: []string{"registry.example.com/shop/"}}, e.actor)
	e.must(err)
}

func (e *sensorEnv) verdicts() map[string]string {
	e.Helper()
	l, _, err := e.s.OriginItems(e.ctx, e.org, OriginFilter{Limit: 200})
	e.must(err)
	out := map[string]string{}
	for _, x := range l {
		out[x.HostID+" "+x.Name] = x.Verdict
	}
	return out
}

func (e *sensorEnv) wantVerdict(what, want string) {
	e.Helper()
	if got := e.verdicts()[what]; got != want {
		e.Fatalf("%s: %q, want %q (%v)", what, got, want, e.verdicts())
	}
}

func TestProgramsFromTheCI(t *testing.T) {
	e := newSensorEnv(t)
	const api = "/opt/shop/api"
	// Nothing is configured: what runs is known and nothing is said.
	e.programs("h1", prog(api, sum("a"), "shop.service"), prog("/usr/local/bin/exporter", sum("e"), "exporter.service"),
		sensorevent.Program{Path: "/opt/node/node", Units: []string{"web.service"}, Skipped: sensorevent.SkippedInterpreter})
	e.sensorTick(time.Minute)
	e.wantOpen()
	if _, err := e.s.UpdateOriginSettings(e.ctx, e.org, OriginSettings{State: OriginOn, Paths: []string{"/opt/*/*"}}, e.actor); err == nil {
		t.Fatal("switched on before any build arrived")
	}

	// The preview compares and reports nothing.
	e.origin(OriginPreview)
	e.sensorTick(time.Minute)
	e.wantVerdict("h1 "+api, VerdictWaiting)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantVerdict("h1 "+api, VerdictUnknown)
	e.wantVerdict("h1 /usr/local/bin/exporter", VerdictOutside)
	e.wantVerdict("h1 /opt/node/node", VerdictUnchecked)
	e.wantOpen()

	// The CI says that it built it.
	e.built("shop", "41", "abcdef1234", sum("a"))
	e.origin(OriginOn)
	e.sensorTick(time.Minute)
	e.wantVerdict("h1 "+api, VerdictMatch)
	e.wantOpen()

	// An ordinary deployment, reported by the CI a few minutes after it.
	e.programs("h1", prog(api, sum("b"), "shop.service"))
	e.sensorTick(time.Minute)
	e.wantVerdict("h1 "+api, VerdictWaiting)
	e.sensorTick(5 * time.Minute)
	e.wantOpen()
	e.built("shop", "42", "abcdef1235", sum("b"))
	e.sensorTick(time.Minute)
	e.wantVerdict("h1 "+api, VerdictMatch)
	e.wantOpen()

	// Somebody replaces it.
	e.programs("h1", prog(api, sum("c"), "shop.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen("program-changed/" + api)
	if f := e.only(); f.Severity != SeverityCritical || !strings.Contains(f.Evidence[0].Text, "shop #42") || f.HostVerified == nil || !*f.HostVerified {
		t.Fatalf("%+v", f)
	}
	// And stops the service, which proves nothing.
	e.programs("h1")
	e.sensorTick(time.Hour)
	e.wantOpen("program-changed/" + api)
	// What the CI built runs again.
	e.programs("h1", prog(api, sum("b"), "shop.service"))
	e.sensorTick(time.Minute)
	e.wantOpen()

	// A program that never came from the CI.
	e.programs("h1", prog(api, sum("b"), "shop.service"), prog("/opt/tool/run", sum("d"), "tool.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen("program-unknown-origin//opt/tool/run")
	// It is not the same as a changed one, also after it changes.
	e.programs("h1", prog(api, sum("b"), "shop.service"), prog("/opt/tool/run", sum("f"), "tool.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen("program-unknown-origin//opt/tool/run")
}

// Neither a host nor a CI closes anything by being silent.
func TestProgramsSilenceClosesNothing(t *testing.T) {
	e := newSensorEnv(t)
	e.origin(OriginPreview)
	e.built("shop", "1", "", sum("a"))
	e.origin(OriginOn)
	e.programs("h1", prog("/opt/shop/api", sum("b"), "shop.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen("program-unknown-origin//opt/shop/api")

	// The host says nothing for hours. The hash is reported as built now, but whether it still runs is not known.
	e.advance(originFresh)
	e.built("shop", "2", "", sum("b"))
	e.sensorTick(time.Minute)
	if got := e.open(); !slices.Contains(got, "program-unknown-origin//opt/shop/api") {
		t.Fatalf("%q", got)
	}
	o, err := e.s.OriginOverview(e.ctx, e.org)
	e.must(err)
	if o.Hosts != 1 || o.Silent != 1 || o.Builds != 2 || o.BuildsSilent {
		t.Fatalf("%+v", o)
	}
	e.programs("h1", prog("/opt/shop/api", sum("b"), "shop.service"))
	e.sensorTick(time.Minute)
	e.wantOpen()

	// The CI sends nothing for a month. That is said once. What is not known is still said, and nothing closes.
	e.advance(buildsSilent)
	e.programs("h1", prog("/opt/shop/api", sum("c"), "shop.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen("build-reports-stopped/", "program-changed//opt/shop/api")
	e.programs("h1", prog("/opt/shop/api", sum("b"), "shop.service"))
	e.sensorTick(time.Minute)
	e.wantOpen("build-reports-stopped/", "program-changed//opt/shop/api")
	if o, err = e.s.OriginOverview(e.ctx, e.org); err != nil || !o.BuildsSilent {
		t.Fatalf("%+v %v", o, err)
	}
	e.built("shop", "3", "", sum("9"))
	e.sensorTick(time.Minute)
	e.wantOpen()

	// A build stays as long as what it built runs, and the list of a host that is gone does not stay forever.
	e.advance(buildKeep)
	e.programs("h1", prog("/opt/shop/api", sum("b"), "shop.service"))
	e.sensorTick(time.Minute)
	e.must(e.s.Prune(e.ctx))
	if n := e.count(`SELECT count(*) FROM security_builds WHERE org_id = $1`, e.org); n != 1 {
		t.Fatalf("%d builds left", n)
	}
	e.advance(originKeep + time.Hour)
	e.must(e.s.Prune(e.ctx))
	if n := e.count(`SELECT count(*) FROM security_origin_items WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d programs left", n)
	}
}

func TestProgramsThatRunAlreadyAreAccepted(t *testing.T) {
	e := newSensorEnv(t)
	e.programs("h1", prog("/opt/shop/api", sum("a"), "shop.service"), prog("/opt/tool/run", sum("d"), "tool.service"), prog("/usr/local/bin/x", sum("e"), "x.service"))
	if _, err := e.s.AcceptOrigin(e.ctx, e.org, "x", e.actor); err == nil {
		t.Fatal("accepted while it is off")
	}
	e.origin(OriginPreview)
	e.sensorTick(time.Minute)
	if _, err := e.s.AcceptOrigin(e.ctx, e.org, " ", e.actor); err == nil {
		t.Fatal("accepted without a reason")
	}
	n, err := e.s.AcceptOrigin(e.ctx, e.org, "built before the CI reported", e.actor)
	e.must(err)
	if n != 2 {
		t.Fatalf("%d accepted", n)
	}
	// It is not a build: the CI has still sent nothing.
	if _, err := e.s.UpdateOriginSettings(e.ctx, e.org, OriginSettings{State: OriginOn, Paths: []string{"/opt/*/*"}}, e.actor); err == nil {
		t.Fatal("switched on without a build")
	}
	e.built("shop", "1", "", sum("1"))
	e.origin(OriginOn)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen()
	if _, err := e.s.AcceptOrigin(e.ctx, e.org, "x", e.actor); err == nil {
		t.Fatal("accepted for good while findings are on")
	}
	// The next version is judged like any other, and not as a break-in: nobody said that a build had been there.
	e.programs("h1", prog("/opt/shop/api", sum("1"), "shop.service"), prog("/opt/tool/run", sum("f"), "tool.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	e.wantOpen("program-unknown-origin//opt/tool/run")
}

// A report that waited in the sensor's queue does not replace a newer one.
func TestProgramsReportsInOrder(t *testing.T) {
	e := newSensorEnv(t)
	e.origin(OriginPreview)
	e.programs("h1", prog("/opt/shop/api", sum("b"), "shop.service"))
	raw := sensorevent.Programs{Programs: []sensorevent.Program{prog("/opt/shop/api", sum("a"), "shop.service")}}
	e.sendAt("h1", sensorevent.KindPrograms, raw, e.clock().Add(-time.Hour), e.clock().Add(time.Second))
	e.sensorTick(time.Minute)
	l, _, err := e.s.OriginItems(e.ctx, e.org, OriginFilter{Limit: 10})
	e.must(err)
	if len(l) != 1 || l[0].Hash != sum("b") {
		t.Fatalf("%+v", l)
	}
	// Two versions at once, as during a rolling restart: each counts.
	e.built("shop", "1", "", sum("b"))
	e.origin(OriginOn)
	e.programs("h1", prog("/opt/shop/api", sum("b"), "shop@1.service"), prog("/opt/shop/api", sum("c"), "shop@2.service"))
	e.sensorTick(time.Minute)
	e.advance(originGrace)
	e.sensorTick(time.Minute)
	if got := e.open(); len(got) != 1 {
		t.Fatalf("%q", got)
	}
}

func TestImagesFromTheCI(t *testing.T) {
	e := newSensorEnv(t)
	e.en.o.Images = ClickHouseImages{DB: e.db}
	type container = map[string]any
	snapshot := func(host string, list ...container) {
		t.Helper()
		id, at := uuid.NewString(), e.clock()
		for i, c := range list {
			raw, _ := json.Marshal(c)
			e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data) VALUES (?, ?, ?, ?, 'container', ?, ?)`,
				e.tenant, host, id, at, string(rune('a'+i)), string(raw)))
		}
		e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.inventory_snapshots_local (tenant_id, host_id, snapshot_id, snapshot_time, item_count) VALUES (?, ?, ?, ?, ?)`, e.tenant, host, id, at, uint32(len(list))))
	}
	running := func(name, tag, id string, digests any) container {
		return container{"name": name, "image": "registry.example.com/shop/api:" + tag, "image_id": "sha256:" + sum(id), "image_digests": digests, "state": "running"}
	}
	from := func(d string) []string { return []string{"registry.example.com/shop/api@sha256:" + sum(d)} }
	other := container{"name": "db", "image": "postgres:16", "image_id": "sha256:" + sum("7"), "image_digests": []string{}, "state": "running"}
	stopped := running("old", "0", "8", []string{})
	stopped["state"] = "exited"
	e.origin(OriginPreview)
	e.built("shop", "1", "", "sha256:"+sum("a"))
	e.origin(OriginOn)
	snapshot("n1", running("api-1", "1", "1", from("a")), other, stopped)
	snapshot("n2", running("api-1", "1", "2", nil)) // an older agent: no digests, so no conclusion
	snapshot("n3", running("api-1", "1", "3", []string{}))
	snapshot("n4", running("api-1", "1", "a", []string{})) // the CI reported the image id
	tick := func(d time.Duration) { e.sensorTick(d); e.sensorTick(imagesEvery) }
	tick(time.Minute)
	e.advance(originGrace)
	tick(time.Minute)
	e.wantOpen("image-unknown-origin/registry.example.com/shop/api")
	if f := e.only(); f.Subject.ID != "n3" || f.HostVerified != nil {
		t.Fatalf("%+v", f)
	}
	for host, want := range map[string]string{"n1": VerdictMatch, "n2": VerdictUnchecked, "n3": VerdictUnknown, "n4": VerdictMatch} {
		e.wantVerdict(host+" registry.example.com/shop/api", want)
	}
	// Another image under the name on n1, which ran one of the CI.
	snapshot("n1", running("api-2", "2", "5", from("5")), other)
	tick(time.Minute)
	e.advance(originGrace)
	tick(time.Minute)
	e.wantOpen("image-unknown-origin/registry.example.com/shop/api", "program-changed/registry.example.com/shop/api")
	// Nobody asks for images any more.
	if _, err := e.s.UpdateOriginSettings(e.ctx, e.org, OriginSettings{State: OriginOn, Paths: []string{"/opt/*/*"}}, e.actor); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"n1", "n2", "n3", "n4"} {
		snapshot(h, other)
	}
	tick(time.Minute)
	e.wantOpen()
}
