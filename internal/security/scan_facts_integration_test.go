//go:build integration

package security

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func (e *env) facts(j *ScanJob, key string, sets ...ScanFacts) ObserveResult {
	e.Helper()
	res, err := e.s.SaveScanFacts(e.ctx, e.org, j.ID, key, sets)
	e.must(err)
	return res
}

// open lists the open findings by rule and title.
func (e *env) openTitles() string {
	e.Helper()
	list, _, err := e.s.List(e.ctx, e.org, Filter{Statuses: []string{StatusOpen}, Limit: 100})
	e.must(err)
	var out []string
	for _, f := range list {
		out = append(out, strings.TrimPrefix(f.RuleID, "openlog.")+":"+f.Severity+":"+f.Title)
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}

func (e *env) githubTarget(ref string) {
	e.Helper()
	_, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "github", Ref: ref, Name: ref, IntervalDays: 7}, e.actor)
	e.must(err)
}

func (e *env) light(key string) *ScanJob {
	e.Helper()
	t, scan, reason, err := e.s.ScanDue(e.ctx, e.org, allScans, LightScans(allScans))
	e.must(err)
	if t == nil {
		e.Fatalf("nothing to do: %s", reason)
	}
	j, err := e.s.StartScan(e.ctx, e.org, t, scan, "s1", key, nil, true)
	e.must(err)
	return j
}

func TestWhatIsNewSinceTheLastScan(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	e.githubTarget("acme")
	keys := func(ids ...string) ScanFacts {
		f := ScanFacts{Kind: FactDeployKey, Group: "acme/shop", Complete: true}
		for _, id := range ids {
			f.Facts = append(f.Facts, ScanFact{Key: id, Name: "key " + id, Value: "read"})
		}
		return f
	}
	repos := func(visibility string) ScanFacts {
		return ScanFacts{Kind: FactRepository, Complete: true, Facts: []ScanFact{{Key: "1", Name: "acme/shop", Value: visibility}}}
	}

	// The first scan is the baseline. Sending it again, as after a lost answer, changes nothing.
	j := e.light(key)
	for range 2 {
		if res := e.facts(j, key, keys("1"), repos(RepositoryPrivate)); res.Opened != 0 {
			t.Fatalf("the first scan reported something: %s", e.openTitles())
		}
	}
	e.finish(j, key, RunComplete)
	e.advance(6 * time.Hour)

	// A list that is not sent is not an empty one.
	j = e.light(key)
	if e.facts(j, key); e.openTitles() != "" {
		t.Fatal(e.openTitles())
	}
	for range 2 {
		e.facts(j, key, keys("1", "2"), repos(RepositoryPublic))
	}
	want := "github-deploy-key:high:New deploy key on acme/shop: key 2\ngithub-repository-public:critical:The repository acme/shop is public now"
	if got := e.openTitles(); got != want {
		t.Fatalf("%s", got)
	}
	// Both are sent at once.
	if n := e.count(`SELECT count(*) FROM security_notices WHERE org_id = $1`, e.org); n != 2 {
		t.Fatalf("%d notices", n)
	}
	e.finish(j, key, RunComplete) // events stay open whatever a run says
	if got := e.openTitles(); got != want {
		t.Fatalf("%s", got)
	}

	// A new repository brings its own baseline; one that went away and comes back is new again.
	e.advance(6 * time.Hour)
	j = e.light(key)
	other := keys("9")
	other.Group = "acme/new"
	if res := e.facts(j, key, other, keys("2")); res.Opened != 0 {
		t.Fatalf("%s", e.openTitles())
	}
	e.advance(time.Minute)
	if res := e.facts(j, key, keys("1", "2")); res.Opened != 1 {
		t.Fatalf("%+v", res)
	}

	// Many at once do not become many messages.
	many := []string{"1", "2"}
	for i := range 40 {
		many = append(many, fmt.Sprint("m", i))
	}
	if res := e.facts(j, key, keys(many...)); res.Opened != maxFactEvents+1 || !strings.Contains(e.openTitles(), "many at once") {
		t.Fatalf("%+v\n%s", res, e.openTitles())
	}

	// Only the lists of this scan, and only by who holds it.
	if _, err := e.s.SaveScanFacts(e.ctx, e.org, j.ID, key, []ScanFacts{{Kind: FactNameServers}}); err == nil {
		t.Fatal("a list of another scan was accepted")
	}
	e.finish(j, key, RunComplete)
	if _, err := e.s.SaveScanFacts(e.ctx, e.org, j.ID, key, []ScanFacts{keys()}); err == nil {
		t.Fatal("a scan that is over was accepted")
	}

	// A target that is removed and added again begins anew.
	targets, err := e.s.ScanTargets(e.ctx, e.org)
	e.must(err)
	e.must(e.s.DeleteScanTarget(e.ctx, e.org, targets[0].ID, e.actor))
	if n := e.count(`SELECT count(*) FROM security_scan_facts WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d facts are left", n)
	}
}

func TestChangesOfADomain(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	for _, d := range []string{"example.com", "examp1e.com"} {
		x, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "domain", Ref: d, Name: d, IntervalDays: 7}, e.actor)
		e.must(err)
		e.must(e.s.SetScanVerification(e.ctx, e.org, x.ID, "dns", "", e.actor))
	}
	e.exec(`DELETE FROM security_scan_checks WHERE org_id = $1 AND (scan <> 'domain' OR target_id = (SELECT id FROM security_scan_targets WHERE org_id = $1 AND ref = 'examp1e.com'))`, e.org)
	look := func(names, mail string, similar map[string]string, certs ...string) string {
		e.Helper()
		j := e.light(key)
		sets := []ScanFacts{{Kind: FactNameServers, Complete: true, Facts: []ScanFact{{Key: "example.com", Value: names}}}, {Kind: FactMailServers, Complete: true, Facts: []ScanFact{{Key: "example.com", Value: mail}}}}
		c, l := ScanFacts{Kind: FactCertificateName}, ScanFacts{Kind: FactLookalike}
		for _, n := range certs {
			c.Facts = append(c.Facts, ScanFact{Key: n})
		}
		for n, v := range similar {
			l.Facts = append(l.Facts, ScanFact{Key: n, Value: v})
		}
		e.facts(j, key, append(sets, c, l)...)
		e.finish(j, key, RunComplete)
		e.advance(6 * time.Hour)
		return e.openTitles()
	}
	free := map[string]string{"example.net": LookalikeRegistered, "exmple.com": LookalikeFree, "examp1e.com": LookalikeFree, "exemple.com": LookalikeFree}
	if got := look("ns1.a", "10 mx.a", free, "www.example.com"); got != "" {
		t.Fatal(got)
	}
	if got := look("ns1.a", "10 mx.a", free); got != "" { // no certificates this time
		t.Fatal(got)
	}
	if got := look("ns1.b", "10 mx.a", map[string]string{"example.net": LookalikeActive, "exmple.com": LookalikeRegistered, "examp1e.com": LookalikeActive, "new.example": LookalikeActive}, "www.example.com", "login.example.com"); got !=
		"domain-certificate-name:medium:First certificate for login.example.com\n"+
			"domain-lookalike-active:high:Somebody uses a domain name that looks like example.com: example.net\n"+
			"domain-lookalike-registered:medium:A domain name that looks like example.com was registered: exmple.com\n"+
			"domain-name-servers:high:The name servers of example.com changed" {
		t.Fatal(got)
	}
}

// Accounts and domains do not wait for the night; nothing else gets out of the window.
func TestLightScansRunOutsideTheWindow(t *testing.T) {
	e := newEnv(t)
	e.now = time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC)
	key := e.scanning()
	x := *DefaultScanSettings()
	x.Enabled = true // 01:00-06:00
	_, err := e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor)
	e.must(err)
	e.hostTarget("h1", "10.0.0.1")
	e.idle(ScanIdleWindow)
	e.githubTarget("acme")
	e.idle(ScanIdleWindow) // to a scanner that does not know of light scans
	j := e.light(key)
	if j.Scan != "github" || !j.Light || j.NextWithin() != 30*time.Hour {
		t.Fatalf("%+v %s", j, j.NextWithin())
	}
	e.finish(j, key, RunFailed)
	if got, _, reason, err := e.s.ScanDue(e.ctx, e.org, allScans, LightScans(allScans)); err != nil || got != nil || reason != ScanIdleWindow {
		t.Fatalf("%+v %q %v", got, reason, err)
	}
	e.advance(6 * time.Hour)
	if j = e.light(key); j.Scan != "github" {
		t.Fatalf("%+v", j)
	}
}

// A complete run keeps what it could not look at.
func TestACompleteRunKeepsWhatItDidNotJudge(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	e.githubTarget("acme")
	f := func(rule string) Observation {
		return Observation{RuleID: rule, Severity: SeverityHigh, Title: rule, Item: rule}
	}
	e.finish(e.light(key), key, RunComplete, f("github.secret-alert"), f("github.branch-unprotected"))
	e.advance(6 * time.Hour)
	j := e.light(key)
	run, held, err := e.s.PrepareScanRun(e.ctx, e.org, key, Run{Scanner: ScannerName(j.Scan), Key: j.ID, Scopes: []string{j.Scope}, Status: RunComplete, StartedAt: e.clock(), NotJudged: []string{"github.secret-alert"}})
	e.must(err)
	res, err := e.s.ApplyRun(e.ctx, e.org, run)
	e.must(err)
	e.must(e.s.FinishScan(e.ctx, e.org, held, res, e.clock()))
	if got := e.openTitles(); res.Resolved != 1 || got != "github.secret-alert:high:github.secret-alert" {
		t.Fatalf("%+v %s", res, got)
	}
}

func TestNewPortsOfMachinesWithoutAnAgent(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	_, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "network", Ref: "192.168.10.0/24", Name: "192.168.10.0/24", IntervalDays: 1}, e.actor)
	e.must(err)
	look := func(machines ...ProbedMachine) string {
		t.Helper()
		target, scan, reason, err := e.s.ScanDue(e.ctx, e.org, []string{"discovery"}, nil)
		e.must(err)
		if target == nil {
			t.Fatal(reason)
		}
		j, err := e.s.StartScan(e.ctx, e.org, target, scan, "s1", key, []string{"192.168.10.0/24"}, false)
		e.must(err)
		e.must(e.s.SaveProbe(e.ctx, e.org, j.ID, key, nil, machines))
		e.finish(j, key, RunComplete)
		e.advance(24 * time.Hour)
		return e.openTitles()
	}
	m := func(address string, ports ...int) ProbedMachine { return ProbedMachine{Address: address, Ports: ports} }
	look(m("192.168.10.5", 22))
	if got := look(m("192.168.10.5", 22, 80)); got != "" {
		t.Fatalf("reported although new machines are not: %s", got)
	}
	e.exec(`INSERT INTO network_discovery (org_id, alert_new) VALUES ($1, true) ON CONFLICT (org_id) DO UPDATE SET alert_new = true`, e.org)
	// A machine that answers for the first time has no new ports, and one that is gone has none either.
	if got := look(m("192.168.10.5", 22, 80, 23), m("192.168.10.6", 445)); got != "machine-port-new:medium:New open port on 192.168.10.5: 23" {
		t.Fatal(got)
	}
	if got := look(m("192.168.10.6", 445)); got != "machine-port-new:medium:New open port on 192.168.10.5: 23" {
		t.Fatal(got)
	}
}
