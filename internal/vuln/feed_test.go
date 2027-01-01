package vuln

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// memCatalog is a Catalog in memory, with the parts the sync uses.
type memCatalog struct {
	Catalog
	vulns   map[string]Vulnerability
	entries map[string]map[string]uint32
	scopes  map[string]string
	upserts int
	marks   map[string]string
}

func newMemCatalog() *memCatalog {
	return &memCatalog{vulns: map[string]Vulnerability{}, entries: map[string]map[string]uint32{}, scopes: map[string]string{}, marks: map[string]string{}}
}
func (c *memCatalog) Upsert(_ context.Context, _ string, vs []Vulnerability) error {
	for _, v := range vs {
		c.vulns[v.ID] = v
		c.upserts++
	}
	return nil
}
func (c *memCatalog) Remove(_ context.Context, _ string, ids []string) error {
	for _, id := range ids {
		delete(c.vulns, id)
	}
	return nil
}
func (c *memCatalog) FeedEntries(_ context.Context, export string) (map[string]uint32, string, error) {
	return c.entries[export], c.scopes[export], nil
}
func (c *memCatalog) FinishExport(_ context.Context, _, export, scope string, entries map[string]uint32) error {
	for id := range c.entries[export] {
		if _, ok := entries[id]; !ok {
			delete(c.vulns, id)
		}
	}
	c.entries[export], c.scopes[export] = entries, scope
	return nil
}
func (c *memCatalog) MarkSync(_ context.Context, _, ecosystem string, _ time.Time, count int, err error) error {
	c.marks[ecosystem] = fmt.Sprint(count, " ", err)
	return nil
}

func debianAdvisory(id, release, pkg, fixed string) string {
	return fmt.Sprintf(`{"id":%q,"upstream":[%q],"details":%q,"affected":[{"package":{"ecosystem":%q,"name":%q},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":%q}]}]}]}`,
		id, strings.TrimPrefix(id, "DEBIAN-"), strings.Repeat("x"+id, 300), release, pkg, fixed)
}

func archiveOf(t *testing.T, docs map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	names := make([]string, 0, len(docs))
	for n := range docs {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		f, err := w.Create(n + ".json")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(docs[n]))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// feedServer serves one archive the way an object store does, and counts what is read of it.
type feedServer struct {
	*httptest.Server
	body     atomic.Pointer[[]byte]
	sent     atomic.Int64
	noRanges bool
	swap     func() // called before each answer
}

func newFeedServer(t *testing.T, body []byte) *feedServer {
	s := &feedServer{}
	s.body.Store(&body)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/Debian/all.zip" {
			http.NotFound(w, r)
			return
		}
		if s.swap != nil {
			s.swap()
		}
		b := *s.body.Load()
		if s.noRanges {
			r.Header.Del("Range")
			_, _ = w.Write(b)
			return
		}
		w.Header().Set("ETag", fmt.Sprintf(`"%x"`, crc32.ChecksumIEEE(b)))
		c := &countingWriter{ResponseWriter: w}
		http.ServeContent(c, r, "all.zip", time.Time{}, bytes.NewReader(b))
		s.sent.Add(c.n)
	}))
	t.Cleanup(s.Close)
	return s
}

type countingWriter struct {
	http.ResponseWriter
	n int64
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n += int64(len(p))
	return w.ResponseWriter.Write(p)
}

func TestSyncReadsWhatChanged(t *testing.T) {
	docs := map[string]string{}
	for i := range 3000 {
		id := fmt.Sprintf("DEBIAN-CVE-2026-%05d", i)
		docs[id] = debianAdvisory(id, "Debian:12", "p", "2")
	}
	docs["DEBIAN-CVE-2025-1"] = debianAdvisory("DEBIAN-CVE-2025-1", "Debian:13", "p", "2")
	docs["DEBIAN-CVE-2025-2"] = debianAdvisory("DEBIAN-CVE-2025-2", "Debian:12", "linux", "2")
	docs["DEBIAN-CVE-2025-3"] = debianAdvisory("DEBIAN-CVE-2025-3", "Debian:12", "linux-6.1", "2")
	srv := newFeedServer(t, archiveOf(t, docs))
	cat := newMemCatalog()
	f := NewFetcher(FetcherOptions{BaseURL: srv.URL})
	run := func(releases ...string) {
		t.Helper()
		if err := Sync(t.Context(), f, cat, Wanted{Releases: releases, Kernels: []string{"linux"}}, quietLog); err != nil {
			t.Fatal(err)
		}
	}
	run("Debian:12")
	if len(cat.vulns) != 3001 || cat.marks["Debian"] != "3003 <nil>" {
		t.Fatalf("%d advisories, %q: another release and another kernel are not kept", len(cat.vulns), cat.marks)
	}

	// Nothing new: only the directory is read.
	cat.upserts = 0
	run("Debian:12")
	if cat.upserts != 0 {
		t.Errorf("%d advisories written again", cat.upserts)
	}
	// One changed, one gone, one withdrawn.
	docs["DEBIAN-CVE-2026-00007"] = debianAdvisory("DEBIAN-CVE-2026-00007", "Debian:12", "p", "3")
	delete(docs, "DEBIAN-CVE-2026-00008")
	docs["DEBIAN-CVE-2026-00009"] = strings.Replace(docs["DEBIAN-CVE-2026-00009"], `{"id"`, `{"withdrawn":"2026-01-01T00:00:00Z","id"`, 1)
	b := archiveOf(t, docs)
	srv.body.Store(&b)
	run("Debian:12")
	if cat.upserts != 1 || cat.vulns["DEBIAN-CVE-2026-00007"].Affected[0].Fixed != "3" || len(cat.vulns) != 2999 {
		t.Errorf("%d written, %d stored", cat.upserts, len(cat.vulns))
	}
	// A release more: everything is read again.
	run("Debian:12", "Debian:13")
	if _, ok := cat.vulns["DEBIAN-CVE-2025-1"]; !ok {
		t.Error("an unchanged advisory about the new release was missed")
	}
	// And a release less is no reason to.
	cat.upserts = 0
	run("Debian:12")
	if cat.upserts != 0 {
		t.Errorf("%d written after a release left", cat.upserts)
	}

	// An archive that lost most of its advisories is not believed.
	small := archiveOf(t, map[string]string{"DEBIAN-CVE-2025-1": docs["DEBIAN-CVE-2025-1"]})
	srv.body.Store(&small)
	before := len(cat.vulns)
	if err := Sync(t.Context(), f, cat, Wanted{Releases: []string{"Debian:12"}}, quietLog); err == nil || len(cat.vulns) != before {
		t.Errorf("err %v, %d advisories", err, len(cat.vulns))
	}
}

func TestRemoteZipReadsParts(t *testing.T) {
	docs := map[string]string{}
	for i := range 4000 { // incompressible, so that the archive is larger than one block
		id := fmt.Sprintf("a%05d", i)
		var b strings.Builder
		for j := range 200 {
			fmt.Fprintf(&b, "%x", crc32.ChecksumIEEE([]byte(fmt.Sprint(i, j))))
		}
		docs[id] = b.String()
	}
	body := archiveOf(t, docs)
	srv := newFeedServer(t, body)
	z, r, err := openRemoteZip(t.Context(), srv.Client(), srv.URL+"/Debian/all.zip", "test")
	if err != nil {
		t.Fatal(err)
	}
	pick := []*zip.File{r.File[3999], r.File[0], r.File[2000], r.File[2001]}
	got := map[string]string{}
	if err := z.entries(pick, func(f *zip.File, b []byte) error { got[f.Name] = string(b); return nil }); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a00000", "a02000", "a02001", "a03999"} {
		if got[id+".json"] != docs[id] {
			t.Errorf("%s: %d bytes, want %d", id, len(got[id+".json"]), len(docs[id]))
		}
	}
	if sent := srv.sent.Load(); sent > int64(len(body))*3/4 {
		t.Errorf("read %d of %d bytes for four entries", sent, len(body))
	}
	all := 0
	if err := z.entries(r.File, func(f *zip.File, b []byte) error {
		if string(b) != docs[strings.TrimSuffix(f.Name, ".json")] {
			t.Errorf("%s differs", f.Name)
		}
		all++
		return nil
	}); err != nil || all != 4000 {
		t.Errorf("%d entries, %v", all, err)
	}
}

func TestRemoteZipWithoutRanges(t *testing.T) {
	docs := map[string]string{"DEBIAN-CVE-2025-1": debianAdvisory("DEBIAN-CVE-2025-1", "Debian:12", "p", "2")}
	srv := newFeedServer(t, archiveOf(t, docs))
	srv.noRanges = true
	cat := newMemCatalog()
	if err := Sync(t.Context(), NewFetcher(FetcherOptions{BaseURL: srv.URL}), cat, Wanted{Releases: []string{"Debian:12"}}, quietLog); err != nil || len(cat.vulns) != 1 {
		t.Errorf("%v, %d advisories", err, len(cat.vulns))
	}
}

// The export is replaced between two requests: what is read of the two must not be mixed, and the pass starts over.
func TestSyncWhenTheArchiveChanges(t *testing.T) {
	docs := map[string]string{}
	for i := range 3000 {
		id := fmt.Sprintf("DEBIAN-CVE-2026-%05d", i)
		docs[id] = debianAdvisory(id, "Debian:12", "p", "2") + strings.Repeat(" ", i%7)
	}
	first := archiveOf(t, docs)
	docs["DEBIAN-CVE-2026-90000"] = debianAdvisory("DEBIAN-CVE-2026-90000", "Debian:12", "p", "2")
	second := archiveOf(t, docs)
	srv := newFeedServer(t, first)
	requests := 0
	srv.swap = func() {
		if requests++; requests == 3 {
			srv.body.Store(&second)
		}
	}
	cat := newMemCatalog()
	if err := Sync(t.Context(), NewFetcher(FetcherOptions{BaseURL: srv.URL}), cat, Wanted{Releases: []string{"Debian:12"}}, quietLog); err != nil {
		t.Fatal(err)
	}
	if _, ok := cat.vulns["DEBIAN-CVE-2026-90000"]; !ok || len(cat.vulns) != 3001 {
		t.Errorf("%d advisories", len(cat.vulns))
	}
}

func TestNoticesThatRepeatEntries(t *testing.T) {
	entries := map[string]uint32{"UBUNTU-CVE-2026-1": 1, "UBUNTU-CVE-2026-2": 1}
	for want, vs := range map[bool][]Vulnerability{
		true: {{ID: "USN-1-1", Aliases: []string{"CVE-2026-1", "UBUNTU-CVE-2026-1", "CVE-2026-2"}}},
		false: {{ID: "USN-1-2", Aliases: []string{"CVE-2026-1", "CVE-2026-3"}}, {ID: "USN-1-3"}, {ID: "UBUNTU-CVE-2026-1", Aliases: []string{"CVE-2026-1"}},
			{ID: "DSA-1-1", Aliases: []string{"CVE-2026-1"}}},
	} {
		for _, v := range vs {
			if repeatsEntries(v, entries) != want {
				t.Errorf("%s: want %v", v.ID, want)
			}
		}
	}
}

func TestBulletinsWithoutAFlaw(t *testing.T) {
	for summary, want := range map[string]bool{"tzdata - new timezone database": true, "gnupg2 regression": true, "libxslt - regression update": true,
		"openssl vulnerability": false, "libheif - security update": false} {
		if namesNoFlaw(Vulnerability{ID: "USN-1-1", Summary: summary}) != want {
			t.Errorf("%s: want %v", summary, want)
		}
		if namesNoFlaw(Vulnerability{ID: "USN-1-1", Summary: summary, Aliases: []string{"CVE-2026-1"}}) {
			t.Errorf("%s with a CVE is dropped", summary)
		}
	}
}

func TestSyncUnknownExport(t *testing.T) {
	srv := newFeedServer(t, archiveOf(t, map[string]string{"DEBIAN-CVE-2025-1": debianAdvisory("DEBIAN-CVE-2025-1", "Debian:12", "p", "2")}))
	cat := newMemCatalog()
	err := Sync(t.Context(), NewFetcher(FetcherOptions{BaseURL: srv.URL}), cat, Wanted{Releases: []string{"Alpine:v3.21", "Debian:12"}}, quietLog)
	if err == nil || len(cat.vulns) != 1 || !strings.Contains(cat.marks["Alpine"], "no such ecosystem") {
		t.Errorf("one export failing must not cost the other: %v, %d, %q", err, len(cat.vulns), cat.marks)
	}
	if got := exportsOf(Wanted{Releases: []string{"SUSE:15.6", "Nope:1"}, Kernels: []string{"linux"}}); !reflect.DeepEqual(got, map[string]scope{"SUSE": {Parser: parserVersion, Releases: []string{"SUSE:15.6"}}}) {
		t.Errorf("%+v", got)
	}
}
