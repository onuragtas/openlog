//go:build integration

package security

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
)

// seen is an event of a host with a context, as the rules make them.
func (e *env) seen(host, rule, phase, severity string, c map[string]string) Observation {
	o := e.event(rule, uuid.NewString(), severity)
	o.RuleID, o.Title, o.Subject = "openlog."+rule, rule+" on "+host, Subject{Type: SubjectHost, ID: host, Name: host}
	o.Context, o.Links, o.Phase = c, eventLinks("", host, c), phase
	return o
}

func (e *env) messages(channel string) []notify.Event {
	e.Helper()
	rows, err := e.s.pool.Query(e.ctx, `SELECT payload FROM alert_notifications WHERE org_id = $1 AND channel_id = $2 ORDER BY seq`, e.org, channel)
	e.must(err)
	defer rows.Close()
	var out []notify.Event
	for rows.Next() {
		var (
			b  []byte
			ev notify.Event
		)
		e.must(rows.Scan(&b))
		e.must(json.Unmarshal(b, &ev))
		out = append(out, ev)
	}
	return out
}

func (e *env) attacks() []Attack {
	e.Helper()
	l, _, err := e.s.Attacks(e.ctx, e.org, AttackFilter{})
	e.must(err)
	return l
}

func TestFindingsOfAHostComeAsOneMessage(t *testing.T) {
	e := newEnv(t)
	chat, hook := e.channel("telegram"), e.channel("webhook")
	e.useChannels(chat, hook)
	e.observe(e.seen("web-1", "one", "", SeverityHigh, nil))
	e.advance(20 * time.Second)
	e.observe(e.seen("web-1", "two", "", SeverityHigh, nil), e.seen("db-1", "three", "", SeverityHigh, nil))
	e.advance(39 * time.Second)
	e.tell()
	if n := len(e.messages(chat)); n != 0 {
		t.Fatalf("%d messages before the minute is over", n)
	}
	e.advance(time.Second)
	e.tell()
	got := e.messages(chat)
	if len(got) != 1 || len(got[0].Findings) != 2 {
		t.Fatalf("want one message with both findings of web-1: %+v", got)
	}
	if hooks := e.messages(hook); len(hooks) != 2 || len(hooks[0].Findings) != 1 || hooks[0].Incident.ID == hooks[1].Incident.ID {
		t.Fatalf("a webhook gets one event per finding: %+v", hooks)
	}
	if ids, err := e.s.NotifiedFindings(e.ctx, e.org, e.notificationID(chat)); err != nil || len(ids) != 2 {
		t.Fatalf("%v %v", ids, err)
	}

	// A critical one does not wait, and takes along what does.
	e.advance(time.Minute)
	e.tell()
	e.observe(e.seen("web-2", "four", "", SeverityHigh, nil))
	e.observe(e.seen("web-2", "five", "", SeverityCritical, nil))
	e.tell()
	got = e.messages(chat)
	if last := got[len(got)-1]; len(got) != 3 || len(last.Findings) != 2 || last.Findings[0].Severity != SeverityCritical {
		t.Fatalf("%+v", got)
	}

	// What somebody has dealt with within the minute needs no message.
	e.observe(e.seen("web-3", "six", "", SeverityHigh, nil))
	l, _, err := e.s.List(e.ctx, e.org, Filter{SubjectID: "web-3"})
	e.must(err)
	_, err = e.s.SetStatus(e.ctx, e.org, []string{l[0].ID}, StatusAcknowledged, "", e.actor)
	e.must(err)
	e.advance(time.Minute)
	e.tell()
	if n := len(e.messages(chat)); n != 3 {
		t.Fatalf("%d messages", n)
	}
	if n := e.count(`SELECT count(*) FROM security_notices WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d notices are left", n)
	}
}

func (e *env) notificationID(channel string) string {
	e.Helper()
	var id string
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT id::text FROM alert_notifications WHERE org_id = $1 AND channel_id = $2 ORDER BY seq LIMIT 1`, e.org, channel).Scan(&id))
	return id
}

func TestOnlyOneProcessSendsAFinding(t *testing.T) {
	e := newEnv(t)
	chat := e.channel("telegram")
	e.useChannels(chat)
	for range 5 {
		e.observe(e.seen("web-1", uuid.NewString(), "", SeverityCritical, nil))
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() { defer wg.Done(); e.tell() }()
	}
	wg.Wait()
	n := 0
	for _, m := range e.messages(chat) {
		n += len(m.Findings)
	}
	if n != 5 {
		t.Fatalf("%d findings were sent, want each of 5 once", n)
	}
}

func TestAttack(t *testing.T) {
	e := newEnv(t)
	chat, hook := e.channel("telegram"), e.channel("webhook")
	e.useChannels(chat, hook)
	login := map[string]string{CtxUser: "alice", CtxLoginMethod: "publickey", CtxRemoteAddress: "203.0.113.9"}
	e.observe(e.seen("web-1", "login", PhaseAccess, SeverityHigh, login))
	e.advance(time.Minute)
	e.tell()
	if len(e.attacks()) != 0 {
		t.Fatal("one finding is not an attack")
	}
	// Posture never joins, whatever it has in common.
	e.run("1", RunComplete, []string{"one"}, finding("CVE-A", "web-1", ""))
	// A mild one that makes it severe is told about, as an addition.
	e.advance(90 * time.Minute)
	e.observe(e.seen("web-1", "program", PhaseExecution, SeverityMedium, map[string]string{CtxLoginUser: "alice", CtxUser: "root", CtxProcess: "/tmp/x"}))
	a := e.attacks()
	if len(a) != 1 || a[0].Findings != 2 || a[0].Severity != SeverityCritical || a[0].BaseSeverity != SeverityHigh || strings.Join(a[0].RaisedBy, ",") != RaisedByPhases || a[0].Status != StatusOpen {
		t.Fatalf("%+v", a)
	}
	e.advance(time.Minute)
	e.tell()
	got := e.messages(chat)
	if len(got) != 2 || got[1].Attack == nil || !got[1].Attack.Added || got[1].Attack.ID != a[0].ID || got[1].Rule.Severity != "critical" {
		t.Fatalf("%+v", got)
	}
	if text := notify.TelegramText(got[1]); !strings.HasPrefix(text, "[openlog] ") || !strings.Contains(text, "Added to an attack on web-1") {
		t.Fatalf("%s", text)
	}
	if h := e.messages(hook); len(h) != 2 || h[1].Attack == nil || h[1].Attack.Added {
		t.Fatalf("a webhook gets the whole finding: %+v", h)
	}

	// The window is chained, and the address holds on another host. A critical finding is told in full.
	e.advance(100 * time.Minute)
	e.observe(e.seen("db-1", "connect", PhaseNetwork, SeverityCritical, map[string]string{CtxUser: "postgres", CtxProcess: "/usr/bin/curl", CtxRemoteAddress: "203.0.113.9"}))
	e.tell()
	a = e.attacks()
	if len(a) != 1 || a[0].Findings != 3 || len(a[0].Hosts) != 2 || strings.Join(a[0].RaisedBy, ",") != "hosts,phases" {
		t.Fatalf("%+v", a)
	}
	got = e.messages(chat)
	if last := got[len(got)-1]; last.Attack == nil || last.Attack.Added || last.Findings[0].Severity != SeverityCritical {
		t.Fatalf("%+v", last)
	}

	// Acknowledging the attack acknowledges its findings; something new in it opens it again.
	changed, err := e.s.SetAttackStatus(e.ctx, e.org, a[0].ID, StatusAcknowledged, "", time.Time{}, e.actor)
	e.must(err)
	if len(changed) != 3 || e.attacks()[0].Status != StatusAcknowledged {
		t.Fatalf("%v %+v", changed, e.attacks())
	}
	e.advance(time.Minute)
	e.observe(e.seen("web-1", "file", PhaseExecution, SeverityHigh, map[string]string{CtxLoginUser: "alice"}))
	if x := e.attacks()[0]; x.Status != StatusOpen || x.Findings != 4 {
		t.Fatalf("%+v", x)
	}
	full, err := e.s.Attack(e.ctx, e.org, a[0].ID)
	e.must(err)
	if line := full.Timeline(); len(line) != 4 || line[0].Title != "login on web-1" || line[3].Title != "file on web-1" {
		t.Fatalf("%+v", line)
	}

	// Closed findings close the attack, and what comes then is not added to it.
	for _, f := range full.Members {
		_, err := e.s.SetStatus(e.ctx, e.org, []string{f.ID}, StatusResolved, "", e.actor)
		e.must(err)
	}
	if e.attacks()[0].Status != StatusResolved {
		t.Fatalf("%+v", e.attacks())
	}
	e.advance(time.Minute)
	e.observe(e.seen("web-1", "later", PhaseExecution, SeverityHigh, map[string]string{CtxLoginUser: "alice"}))
	if x := e.attacks(); len(x) != 1 || x[0].Findings != 4 {
		t.Fatalf("%+v", x)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.attack.acknowledge'`, e.org); n != 1 {
		t.Fatal("not audited")
	}
	other := newEnv(t)
	if _, err := other.s.Attack(other.ctx, other.org, a[0].ID); err != ErrNotFound {
		t.Fatalf("another organization reads the attack: %v", err)
	}
	if _, err := other.s.SetAttackStatus(other.ctx, other.org, a[0].ID, StatusResolved, "", time.Time{}, other.actor); err != ErrNotFound {
		t.Fatalf("another organization closes the attack: %v", err)
	}
}

func TestUnrelatedFindingsAreNoAttack(t *testing.T) {
	e := newEnv(t)
	e.observe(
		e.seen("web-1", "a", PhaseExecution, SeverityHigh, map[string]string{CtxUser: "root", CtxProcess: "/usr/bin/apt", CtxParent: "/usr/bin/bash", CtxRemoteAddress: "10.0.0.5"}),
		e.seen("web-1", "b", PhaseExecution, SeverityHigh, map[string]string{CtxUser: "root", CtxProcess: "/usr/bin/vim", CtxParent: "/usr/bin/bash", CtxRemoteAddress: "10.0.0.5"}),
		e.seen("web-2", "c", PhaseAccess, SeverityHigh, map[string]string{CtxUser: "alice", CtxLoginMethod: "password"}),
		e.seen("web-3", "d", PhaseAccess, SeverityHigh, map[string]string{CtxUser: "alice", CtxLoginMethod: "password"}))
	e.advance(attackWindow + time.Minute)
	e.observe(e.seen("web-2", "e", PhaseExecution, SeverityHigh, map[string]string{CtxLoginUser: "alice"}))
	if a := e.attacks(); len(a) != 0 {
		t.Fatalf("root, a private address, the same name on another host and two hours are no links: %+v", a)
	}
}

func TestConcurrentFindingsMakeOneAttack(t *testing.T) {
	e := newEnv(t)
	var wg sync.WaitGroup
	for range 12 {
		o := e.seen("web-1", uuid.NewString(), PhaseExecution, SeverityHigh, map[string]string{CtxLoginUser: "mallory"})
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.s.Observe(context.Background(), e.org, []Observation{o}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if a := e.attacks(); len(a) != 1 || a[0].Findings != 12 {
		t.Fatalf("%+v", a)
	}
}

// slowReader answers only when it is not waited for any more.
type slowReader struct{ found map[string]string }

func (r slowReader) EventContext(ctx context.Context, _ ContextRequest) (map[string]string, error) {
	if r.found != nil {
		return r.found, nil
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

type fakeDNS struct {
	mu    sync.Mutex
	asked []string
	slow  bool
}

func (d *fakeDNS) note(ctx context.Context, q string) error {
	d.mu.Lock()
	d.asked = append(d.asked, q)
	d.mu.Unlock()
	if d.slow {
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}

func (d *fakeDNS) LookupAddr(ctx context.Context, a string) ([]string, error) {
	return []string{"dns.example.net."}, d.note(ctx, a)
}

func (d *fakeDNS) LookupTXT(ctx context.Context, name string) ([]string, error) {
	if err := d.note(ctx, name); err != nil {
		return nil, err
	}
	switch name {
	case "8.8.8.8.origin.asn.cymru.com":
		return []string{"64500 | 8.8.8.0/24 | US | arin | 2023-12-28"}, nil
	case "AS64500.asn.cymru.com":
		return []string{"64500 | US | arin | 2000-03-30 | EXAMPLE - Example LLC, US"}, nil
	}
	return nil, &net.DNSError{IsNotFound: true}
}

func TestAMessageDoesNotWaitForWhatIsSlow(t *testing.T) {
	e := newEnv(t)
	chat := e.channel("telegram")
	e.useChannels(chat)
	dns := &fakeDNS{slow: true}
	n := &notifier{store: e.s, reader: slowReader{}, addresses: NewAddressBook(e.s, AddressBookOptions{Lookups: true, Resolver: dns, Log: quiet()}), instance: "x", wait: noticeWait, log: quiet()}
	e.observe(e.seen("web-1", "a", "", SeverityCritical, map[string]string{CtxRemoteAddress: "8.8.8.8", CtxProcess: "/tmp/x"}))
	start := time.Now()
	if _, err := n.sendDue(e.ctx); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > noticeWait+time.Second {
		t.Errorf("it took %s", took)
	}
	if m := e.messages(chat); len(m) != 1 || m[0].Findings[0].Context[CtxProcess] != "/tmp/x" {
		t.Fatalf("%+v", m)
	}
	if e.only().ContextAt != nil {
		t.Error("what was not found out in time has to be tried again")
	}
	// Later there is time.
	dns.slow = false
	n.reader = slowReader{found: map[string]string{CtxUnit: "x.service", CtxLoginAddress: "192.0.2.4"}}
	e.must(n.fill(e.ctx))
	f := e.only()
	if f.ContextAt == nil || f.Context[CtxUnit] != "x.service" || f.Context[CtxProcess] != "/tmp/x" {
		t.Errorf("%+v", f.Context)
	}
	if f.ID == "" || e.count(`SELECT count(*) FROM security_address_info WHERE address = '8.8.8.8' AND NOT failed AND hostname = 'dns.example.net' AND asn = 64500 AND network_name = 'EXAMPLE - Example LLC'`) != 1 {
		t.Error("the address was not looked up for the page")
	}
}

func TestAddresses(t *testing.T) {
	e := newEnv(t)
	e.exec(`DELETE FROM security_address_info`)
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(make([]byte, 32)), "")
	e.must(err)
	e.s.SetKeys(kr)
	status, calls := http.StatusOK, 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Key") != strings.Repeat("k", 80) || r.URL.Query().Get("ipAddress") != "8.8.8.8" || len(r.URL.Query()) != 2 {
			t.Errorf("%s %v", r.URL, r.Header)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"data": {"abuseConfidenceScore": 87, "totalReports": 12, "lastReportedAt": "2027-01-01T10:00:00+00:00", "usageType": "Data Center/Web Hosting/Transit"}}`))
	}))
	defer api.Close()
	dns := &fakeDNS{}
	book := NewAddressBook(e.s, AddressBookOptions{Lookups: true, Resolver: dns, ReportURL: api.URL, Log: quiet()})
	key := strings.Repeat("k", 80)
	set, err := e.s.UpdateAddressSettings(e.ctx, e.org, true, &key, e.actor)
	e.must(err)
	if !set.KeySet || e.count(`SELECT count(*) FROM security_address_settings WHERE abuseipdb_key LIKE '%kkkk%'`) != 0 {
		t.Fatal("the key must be stored encrypted")
	}
	look := func(a ...string) []AddressInfo { return book.Lookup(e.ctx, e.org, e.tenant, a) }

	got := look("8.8.8.8", "10.1.2.3", "192.0.2.7", "203.0.113.9", "2001:db8::1")
	if len(got) != 5 || got[0].ASN != 64500 || got[0].Country != "US" || got[0].Hostname != "dns.example.net" || got[0].Report == nil || got[0].Report.Score != 87 {
		t.Fatalf("%+v", got)
	}
	for _, x := range got[1:] {
		if x.Public || x.ASN != 0 {
			t.Errorf("%+v", x)
		}
	}
	if q := strings.Join(dns.asked, " "); strings.Contains(q, "10.1.2.3") || strings.Contains(q, "192.0.2") || strings.Contains(q, "2.0.192") || strings.Contains(q, "113.9") || strings.Contains(q, "8.b.d") {
		t.Errorf("an address that is not public was asked about: %s", q)
	}
	asked := len(dns.asked)
	if got = look("8.8.8.8"); len(dns.asked) != asked || calls != 1 || got[0].NetworkName != "EXAMPLE - Example LLC" {
		t.Errorf("asked again: %d, %d", len(dns.asked), calls)
	}

	// A refused key is said, and not tried over and over.
	status = http.StatusUnauthorized
	e.advance(25 * time.Hour)
	look("8.8.8.8")
	e.advance(2 * time.Minute)
	look("8.8.8.8")
	if set, err = e.s.AddressSettings(e.ctx, e.org); err != nil || calls != 2 || !strings.Contains(set.LastError, "refused the key") {
		t.Errorf("%d calls, %+v %v", calls, set, err)
	}

	// The organization can switch it off, and so can the installation.
	e.exec(`DELETE FROM security_address_info`)
	asked = len(dns.asked)
	_, err = e.s.UpdateAddressSettings(e.ctx, e.org, false, nil, e.actor)
	e.must(err)
	look("8.8.8.8")
	_, err = e.s.UpdateAddressSettings(e.ctx, e.org, true, nil, e.actor)
	e.must(err)
	book.o.Lookups = false
	look("8.8.8.8")
	if len(dns.asked) != asked || calls != 2 {
		t.Error("something was asked although it is switched off")
	}
}

func TestAddressLists(t *testing.T) {
	e := newEnv(t)
	e.exec(`DELETE FROM security_address_lists`)
	t.Cleanup(func() { _, _ = e.s.pool.Exec(context.Background(), `DELETE FROM security_address_lists`) })
	drop, hits := `{"cidr":"45.9.0.0/16","sblid":"SBL1"}`+"\n"+`{"type":"metadata","records":1}`, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		switch r.URL.Path {
		case "/feodo":
			_, _ = w.Write([]byte("# abuse.ch Feodo Tracker\n50.16.16.211\n"))
		case "/drop":
			_, _ = w.Write([]byte(drop))
		}
	}))
	defer srv.Close()
	book := NewAddressBook(e.s, AddressBookOptions{Lists: AddressListURLs{Feodo: srv.URL + "/feodo", Drop: srv.URL + "/drop"}, Log: quiet()})
	for i := range book.lists.lists {
		book.lists.lists[i].Min = 0
	}
	book.lists.lists[1].Min = 1
	e.must(book.SyncLists(e.ctx))
	e.must(book.SyncLists(e.ctx))
	if hits != 2 {
		t.Errorf("%d downloads, want one of each list", hits)
	}
	kind, err := e.s.listedKind(e.ctx)
	e.must(err)
	for a, want := range map[string]string{"50.16.16.211": ListedC2, "45.9.3.4": ListedHijacked, "8.8.8.8": "", "10.0.0.1": "", "": ""} {
		if got := kind(a); got != want {
			t.Errorf("%s: %q", a, got)
		}
	}
	// Something that is not the list does not replace it.
	drop = `<html>`
	e.advance(25 * time.Hour)
	e.must(book.SyncLists(e.ctx))
	states, err := book.AddressLists(e.ctx)
	e.must(err)
	if states[1].Entries != 1 || states[1].Error == "" {
		t.Errorf("%+v", states[1])
	}
	// One that is switched off says nothing any more.
	e.must(NewAddressBook(e.s, AddressBookOptions{Log: quiet()}).SyncLists(e.ctx))
	if n := e.count(`SELECT count(*) FROM security_address_list_entries`); n != 0 {
		t.Errorf("%d entries are left", n)
	}
}

func TestAChangeAtGitHubAndOneInTheDatabaseAreOneAttack(t *testing.T) {
	e := newEnv(t)
	channel := e.channel("telegram")
	e.useChannels(channel)
	github := func(rule, item, severity string) Observation {
		o := e.event(item, rule+item, severity)
		o.Source, o.RuleID, o.Subject = "openlog-github", rule, Subject{Type: "repository", ID: "acme/shop", Name: "acme/shop"}
		return o
	}
	database := func(key string) Observation {
		o := e.event("payout by alice", key, SeverityMedium)
		o.RuleID = builtinPrefix + "database-write"
		return o
	}
	// How a repository is set up is no step of an attack.
	setup := github("github.branch-unprotected", "main", SeverityHigh)
	setup.Kind, setup.Scope = KindState, "x"
	_, err := e.s.syncStatesOf(e.ctx, e.org, "openlog-github", "x", []Observation{setup})
	e.must(err)
	e.observe(database("a"))
	if l := e.attacks(); len(l) != 0 {
		t.Fatalf("%+v", l)
	}
	// A new key, 20 hours later.
	e.advance(20 * time.Hour)
	e.observe(github("github.new-user-key", "SHA256:x", SeverityHigh))
	l := e.attacks()
	if len(l) != 1 || l[0].Severity != SeverityCritical || l[0].Findings != 2 || !slices.Contains(l[0].RaisedBy, RaisedByChain) {
		t.Fatalf("%+v", l)
	}
	e.advance(noticeHold)
	e.tell()
	if m := e.messages(channel); len(m) != 1 || m[0].Attack == nil || !strings.Contains(m[0].Attack.Reason, "from a change at GitHub to the database") {
		t.Fatalf("%+v", m)
	}

	// The other way round, and too far apart.
	o := newEnv(t)
	o.observe(Observation{Source: "openlog-github", RuleID: "github.new-user-key", Kind: KindEvent, Severity: SeverityHigh, Title: "x", Subject: Subject{Type: "repository", ID: "r"}, Item: "k",
		ObservedAt: o.clock(), EventKey: [16]byte{1}})
	o.advance(25 * time.Hour)
	w := o.event("payout by alice", "b", SeverityMedium)
	w.RuleID = builtinPrefix + "database-write"
	o.observe(w)
	if l := o.attacks(); len(l) != 0 {
		t.Fatalf("25 hours apart: %+v", l)
	}
}
