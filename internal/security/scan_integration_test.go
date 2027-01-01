//go:build integration

package security

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// scanEnv adds an organization that has agreed, with a window that is always open.
func (e *env) scanning(sources ...string) string {
	e.Helper()
	x := *DefaultScanSettings()
	x.Enabled, x.WindowStart, x.WindowEnd, x.SourceAddresses = true, 0, 0, sources
	_, err := e.s.UpdateScanSettings(e.ctx, e.org, x, ConsentVersion, e.actor)
	e.must(err)
	var key string
	e.must(e.s.pool.QueryRow(e.ctx, `INSERT INTO api_keys (org_id, name, key_prefix, key_hash, role, scope) VALUES ($1, 'scanner', 'ola_x', $2, 'scanner', 'write') RETURNING id::text`,
		e.org, []byte(uuid.NewString() + "0123456789abcdef")[:32]).Scan(&key))
	return key
}

func (e *env) hostTarget(host, address string) *ScanTarget {
	e.Helper()
	t, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "host", Ref: host, Name: host, Address: address, IntervalDays: 7}, e.actor)
	e.must(err)
	return t
}

var allScans = []string{"openvas", "nuclei", "domain", "trivy", "github"}

// start hands out the scan that is due.
func (e *env) start(key string) *ScanJob {
	e.Helper()
	t, scan, reason, err := e.s.ScanDue(e.ctx, e.org, allScans, nil)
	e.must(err)
	if t == nil {
		e.Fatalf("nothing to do: %s", reason)
	}
	j, err := e.s.StartScan(e.ctx, e.org, t, scan, "s1", key, []string{t.Address}, false)
	e.must(err)
	return j
}

func (e *env) finish(j *ScanJob, key, status string, findings ...Observation) RunResult {
	e.Helper()
	run, held, err := e.s.PrepareScanRun(e.ctx, e.org, key, Run{Scanner: ScannerName(j.Scan), Key: j.ID, Scopes: []string{j.Scope}, Status: status, StartedAt: e.clock(), Findings: findings})
	e.must(err)
	res, err := e.s.ApplyRun(e.ctx, e.org, run)
	e.must(err)
	e.must(e.s.FinishScan(e.ctx, e.org, held, res, e.clock()))
	return res
}

func (e *env) idle(want string) {
	e.Helper()
	t, _, reason, err := e.s.ScanDue(e.ctx, e.org, allScans, nil)
	e.must(err)
	if t != nil || reason != want {
		e.Fatalf("%+v, %q; want %q", t, reason, want)
	}
}

func TestNothingIsScannedWithoutConsent(t *testing.T) {
	e := newEnv(t)
	e.hostTarget("h1", "10.0.0.1")
	e.idle(ScanIdleDisabled)
	x := *DefaultScanSettings()
	x.Enabled = true
	var ve *ValidationError
	for name, try := range map[string]struct {
		consent int
		actor   Actor
	}{"no consent": {0, e.actor}, "another text": {ConsentVersion + 1, e.actor}, "an older text": {ConsentVersion - 1, e.actor}, "a key instead of a person": {ConsentVersion, Actor{APIKeyID: uuid.NewString()}}} {
		if _, err := e.s.UpdateScanSettings(e.ctx, e.org, x, try.consent, try.actor); !errors.As(err, &ve) {
			t.Errorf("%s: %v", name, err)
		}
	}
	e.idle(ScanIdleDisabled)
	got, err := e.s.UpdateScanSettings(e.ctx, e.org, x, ConsentVersion, e.actor)
	e.must(err)
	if !got.Enabled || got.ConsentEmail != e.actor.Email || got.ConsentAt == nil {
		t.Fatalf("%+v", got)
	}
	// Agreed once, it can be switched off and on again; a newer text has to be agreed to.
	x.Enabled = false
	_, err = e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor)
	e.must(err)
	x.Enabled, x.WindowStart, x.WindowEnd = true, 0, 0
	_, err = e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor)
	e.must(err)
	if tg, _, reason, err := e.s.ScanDue(e.ctx, e.org, allScans, nil); err != nil || tg == nil {
		t.Fatalf("%+v %q %v", tg, reason, err)
	}
	e.exec(`UPDATE security_scan_settings SET consent_version = 0, enabled = false WHERE org_id = $1`, e.org)
	e.idle(ScanIdleDisabled)
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.scanner.consent' AND actor_user_id = $2`, e.org, e.user); n != 1 {
		t.Fatalf("%d records of the consent", n)
	}
}

func TestScanSettingsRefuseWhatWouldExcuseTooMuch(t *testing.T) {
	e := newEnv(t)
	for _, list := range [][]string{{"10.0.0.0/8"}, {"127.0.0.1"}, {"::1"}, {"0.0.0.0"}, {"fe80::1"}, {"*"}, {""}, {"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5"}} {
		x := *DefaultScanSettings()
		x.SourceAddresses = list
		if _, err := e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor); err == nil {
			t.Errorf("%v was accepted", list)
		}
	}
}

func TestOneScanAtATimeInTheWindowAndUntilItsDeadline(t *testing.T) {
	e := newEnv(t)
	e.now = time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC) // Monday
	key := e.scanning()
	x := *DefaultScanSettings()
	x.Enabled, x.MaxMinutes = true, 240 // 01:00-06:00
	_, err := e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor)
	e.must(err)
	a, b := e.hostTarget("h1", "10.0.0.1"), e.hostTarget("h2", "10.0.0.2")
	e.idle(ScanIdleWindow)
	e.advance(3 * time.Hour)

	// Many scanners ask at once; one of them gets work.
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		started []*ScanJob
	)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			target := []*ScanTarget{a, b}[i%2]
			j, err := e.s.StartScan(e.ctx, e.org, target, "openvas", fmt.Sprint(i), key, []string{target.Address}, false)
			if err != nil && !errors.Is(err, ErrConflict) {
				t.Error(err)
			}
			if err == nil {
				mu.Lock()
				started = append(started, j)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(started) != 1 {
		t.Fatalf("%d scans run at once", len(started))
	}
	j := started[0]
	if want := time.Date(2027, 1, 4, 6, 0, 0, 0, time.UTC); !j.DeadlineAt.Equal(want) {
		t.Fatalf("deadline %s, want the end of the window", j.DeadlineAt)
	}
	e.idle(ScanIdleBusy)
	for range 180 { // the scanner lives past the window
		e.advance(time.Minute)
		_, err := e.s.ScanHeartbeat(e.ctx, e.org, j.ID, key, "looking", 50)
		e.must(err)
	}
	if stop, err := e.s.ScanHeartbeat(e.ctx, e.org, j.ID, key, "looking", 50); err != nil || stop == "" {
		t.Fatalf("a scan goes on after its window: %q %v", stop, err)
	}
	if res := e.finish(j, key, RunPartial); res.Resolved != 0 {
		t.Fatalf("%+v", res)
	}
	e.idle(ScanIdleWindow)
	// The next night: the other one first, as it waits longer, then the partial one again.
	e.advance(20 * time.Hour)
	second := e.start(key)
	if second.Ref == j.Ref {
		t.Fatal("the same target again while another waits")
	}
	e.finish(second, key, RunComplete)
	third := e.start(key)
	if third.Ref != j.Ref {
		t.Fatalf("%+v", third)
	}
	e.finish(third, key, RunComplete)
	e.idle(ScanIdleNothing)
	e.advance(6 * 24 * time.Hour)
	e.idle(ScanIdleNothing)
	e.advance(24 * time.Hour) // the same night a week later, not the one after
	e.start(key)
}

func TestAPersonCanAskForAScanAndStopIt(t *testing.T) {
	e := newEnv(t)
	e.now = time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC)
	key := e.scanning()
	x := *DefaultScanSettings()
	x.Enabled = true
	_, err := e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor)
	e.must(err)
	h := e.hostTarget("h1", "10.0.0.1")
	e.idle(ScanIdleWindow)
	e.must(e.s.RequestScan(e.ctx, e.org, h.ID, e.actor))
	j := e.start(key)
	if !j.DeadlineAt.Equal(e.clock().Add(2 * time.Hour)) {
		t.Fatalf("%+v", j)
	}
	e.must(e.s.CancelScan(e.ctx, e.org, j.ID, e.actor))
	if stop, err := e.s.ScanHeartbeat(e.ctx, e.org, j.ID, key, "", 0); err != nil || stop == "" {
		t.Fatalf("%q %v", stop, err)
	}
	e.finish(j, key, RunPartial)
	if err := e.s.CancelScan(e.ctx, e.org, j.ID, e.actor); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	// Switching the target or everything off stops a scan too.
	e.must(e.s.RequestScan(e.ctx, e.org, h.ID, e.actor))
	j = e.start(key)
	_, err = e.s.UpdateScanTarget(e.ctx, e.org, h.ID, false, 7, ScanOptions{}, e.actor)
	e.must(err)
	if stop, _ := e.s.ScanHeartbeat(e.ctx, e.org, j.ID, key, "", 0); stop == "" {
		t.Fatal("the scan of a target that was switched off goes on")
	}
	e.finish(j, key, RunPartial)
	if err := e.s.RequestScan(e.ctx, e.org, h.ID, e.actor); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
}

func TestADomainNeedsItsProof(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	d, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "domain", Ref: "example.com", IntervalDays: 1}, e.actor)
	e.must(err)
	if len(d.VerifyToken) != 40 || d.VerifiedAt != nil || len(d.Checks) != 2 {
		t.Fatalf("%+v", d)
	}
	e.idle(ScanIdleNothing)
	if err := e.s.RequestScan(e.ctx, e.org, d.ID, e.actor); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err := e.s.StartScan(e.ctx, e.org, d, "nuclei", "s1", key, []string{"8.8.8.8"}, false); !errors.Is(err, ErrConflict) {
		t.Fatalf("an unproven domain was handed out: %v", err)
	}
	e.must(e.s.SetScanVerification(e.ctx, e.org, d.ID, "dns", "", e.actor))
	target, scan, _, err := e.s.ScanDue(e.ctx, e.org, allScans, nil)
	e.must(err)
	if target == nil {
		t.Fatal("a proven domain is not due")
	}
	// The proof is gone when the scan is about to start.
	e.must(e.s.SetScanVerification(e.ctx, e.org, d.ID, "", "gone", Actor{}))
	if _, err := e.s.StartScan(e.ctx, e.org, target, scan, "s1", key, []string{"8.8.8.8"}, false); !errors.Is(err, ErrConflict) {
		t.Fatalf("handed out without a proof: %v", err)
	}
	e.must(e.s.RefuseScan(e.ctx, e.org, target, scan, "s1", key, "the proof is gone", false))
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status = 'open'`, e.org, RuleScanFailed); n != 1 {
		t.Fatalf("%d findings about the refused scan", n)
	}
	jobs, total, err := e.s.ScanJobs(e.ctx, e.org, 10, 0)
	e.must(err)
	if total != 1 || jobs[0].Status != RunFailed || jobs[0].Error != "the proof is gone" {
		t.Fatalf("%+v", jobs)
	}
}

// A scanner that is taken over by what it scans can say things about its own scan and nothing else.
func TestAScannerReportsOnlyTheScanItHolds(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	e.hostTarget("h1", "10.0.0.1")
	e.hostTarget("h2", "10.0.0.2")
	j := e.start(key)
	neighbour := map[string]string{"h1": "host:h2", "h2": "host:h1"}[j.Ref]
	good := Run{Scanner: "openlog-openvas", Key: j.ID, Scopes: []string{j.Scope}, Status: RunComplete, StartedAt: e.clock().Add(-24 * time.Hour)}
	for name, change := range map[string]func(*Run){
		"another scope":  func(r *Run) { r.Scopes = []string{neighbour} },
		"a second scope": func(r *Run) { r.Scopes = append(r.Scopes, neighbour) },
		"another tool":   func(r *Run) { r.Scanner = "trivy" },
		"another scan":   func(r *Run) { r.Scanner = "openlog-trivy" },
		"another id":     func(r *Run) { r.Key = uuid.NewString() },
		"no uuid":        func(r *Run) { r.Key = "1" },
		"too much":       func(r *Run) { r.Findings = make([]Observation, maxScanFindings+1) },
	} {
		r := good
		r.Scopes = slices.Clone(r.Scopes)
		change(&r)
		if _, _, err := e.s.PrepareScanRun(e.ctx, e.org, key, r); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, _, err := e.s.PrepareScanRun(e.ctx, e.org, uuid.NewString(), good); !errors.Is(err, ErrNotFound) {
		t.Errorf("another key: %v", err)
	}
	if _, err := e.s.ScanHeartbeat(e.ctx, e.org, j.ID, uuid.NewString(), "", 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("another key's heartbeat: %v", err)
	}
	other := newEnv(t)
	if _, _, err := other.s.PrepareScanRun(e.ctx, other.org, key, good); !errors.Is(err, ErrNotFound) {
		t.Errorf("another organization: %v", err)
	}
	o := finding("1.3.6.1.4.1.25623.1.0.1", "someone-else", "")
	good.Findings = []Observation{o}
	run, _, err := e.s.PrepareScanRun(e.ctx, e.org, key, good)
	e.must(err)
	if f := run.Findings[0]; f.Subject != (Subject{Type: "host", ID: j.Ref, Name: j.Ref}) || f.Scope != j.Scope || !run.StartedAt.Equal(j.StartedAt) {
		t.Fatalf("%+v %s", f, run.StartedAt)
	}
	e.finish(j, key, RunComplete, o)
	if _, _, err := e.s.PrepareScanRun(e.ctx, e.org, key, good); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a finished scan takes results: %v", err)
	}
}

func TestAScannerThatDiesLeavesAFailedRunAndClosesNothing(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	h := e.hostTarget("h1", "10.0.0.1")
	e.finish(e.start(key), key, RunComplete, finding("vt", "x", ""))
	e.must(e.s.RequestScan(e.ctx, e.org, h.ID, e.actor))
	e.advance(time.Hour)
	j := e.start(key)
	e.advance(time.Minute)
	e.must(e.s.SweepScanJobs(e.ctx, e.org))
	e.idle(ScanIdleBusy)
	e.advance(5 * time.Minute)
	e.must(e.s.SweepScanJobs(e.ctx, ""))
	e.must(e.s.SweepScanJobs(e.ctx, "")) // nothing left to do
	got, err := e.s.ScanJob(e.ctx, e.org, j.ID)
	e.must(err)
	if got.Status != RunFailed || !got.FinishedAt.Equal(j.StartedAt.Add(scanLease)) {
		t.Fatalf("%+v", got)
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = 'vt' AND status = 'open'`, e.org); n != 1 {
		t.Fatal("a dead scan closed a finding")
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status = 'open'`, e.org, RuleScanFailed); n != 1 {
		t.Fatal("nobody was told that the scan failed")
	}
	// It ended after its results were stored and before the scan was: the result counts.
	e.must(e.s.RequestScan(e.ctx, e.org, h.ID, e.actor))
	j = e.start(key)
	run, _, err := e.s.PrepareScanRun(e.ctx, e.org, key, Run{Scanner: ScannerName(j.Scan), Key: j.ID, Scopes: []string{j.Scope}, Status: RunComplete, StartedAt: e.clock()})
	e.must(err)
	_, err = e.s.ApplyRun(e.ctx, e.org, run)
	e.must(err)
	e.advance(5 * time.Minute)
	e.must(e.s.SweepScanJobs(e.ctx, e.org))
	if got, err = e.s.ScanJob(e.ctx, e.org, j.ID); err != nil || got.Status != RunComplete {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestTargetsAreLimitedUniqueAndTenantScoped(t *testing.T) {
	e, other := newEnv(t), newEnv(t)
	first := e.hostTarget("h0", "10.0.0.1")
	if _, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "host", Ref: "h0", Address: "10.0.0.9", IntervalDays: 7}, e.actor); !errors.Is(err, ErrConflict) {
		t.Fatalf("one host on two addresses: %v", err)
	}
	var wg sync.WaitGroup
	for i := range MaxScanTargets + 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.s.AddScanTarget(e.ctx, e.org, ScanTarget{Kind: "host", Ref: fmt.Sprintf("h%d", i+1), Address: "10.0.1.1", IntervalDays: 7}, e.actor)
			if err != nil && !errors.Is(err, ErrLimit) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if n := e.count(`SELECT count(*) FROM security_scan_targets WHERE org_id = $1`, e.org); n != MaxScanTargets {
		t.Fatalf("%d targets", n)
	}
	if _, err := other.s.ScanTarget(e.ctx, other.org, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := other.s.DeleteScanTarget(e.ctx, other.org, first.ID, other.actor); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := other.s.RequestScan(e.ctx, other.org, first.ID, other.actor); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	e.must(e.s.DeleteScanTarget(e.ctx, e.org, first.ID, e.actor))
}

// ---- what a scan leaves in a host's log ----

const failuresRule = `title: SSH failure
id: acme.ssh-failure
level: low
logsource: {product: linux, service: sshd}
detection:
  a: {message|startswith: ['Failed password for ', 'Invalid user ', 'Connection closed by ', 'Accepted ']}
  condition: a
openlog: {finding: 'SSH: {message_kind}', item: '{message_kind}', extract: ['^(?P<message_kind>.*?) (?:from |\d|port )']}
`

func unknown(user, ip string, port int) string {
	return fmt.Sprintf("Failed password for invalid user %s from %s port %d ssh2", user, ip, port)
}

func TestAScansOwnLoginsAreExcusedAndNothingElseIs(t *testing.T) {
	const scanner, attacker = "10.9.9.9", "203.0.113.66"
	e := newEngineEnv(t)
	_, err := e.s.SaveRule(e.ctx, e.org, "", failuresRule, true, e.actor)
	e.must(err)
	en := e.engine("a")
	e.tick(en, 0)
	key := e.scanning(scanner)
	e.hostTarget("h1", "10.0.0.1")

	e.log(e.clock().Add(5*time.Second), "h1", "sshd", unknown("OpenVASVT0", scanner, 1)) // well before the scan
	e.tick(en, 5*time.Minute)
	j := e.start(key)
	at := e.clock().Add(10 * time.Second)
	log := func(host, program, message string) { e.log(at, host, program, message); at = at.Add(time.Second) }
	log("h1", "sshd", unknown("OpenVASVT1", scanner, 2))                           // excused
	log("h1", "sshd", "Connection closed by "+scanner+" port 3 [preauth]")         // excused
	log("h1", "sshd", unknown("OpenVASVT2", attacker, 4))                          // another address
	log("h2", "sshd", unknown("OpenVASVT3", scanner, 5))                           // a host that is not being scanned
	log("h1", "sshd", unknown("admin", scanner, 6))                                // not the scanner's name
	log("h1", "sshd", "Failed password for root from "+scanner+" port 7 ssh2")     // an account that exists
	log("h1", "sshd", "Accepted password for deploy from "+scanner+" port 8 ssh2") // somebody got in
	e.tick(en, time.Minute)
	e.advance(20 * time.Second)
	e.finish(j, key, RunComplete)
	e.log(e.clock().Add(10*time.Minute), "h1", "sshd", unknown("OpenVASVT9", scanner, 9)) // well after it
	e.tick(en, 15*time.Minute)
	e.want("acme.ssh-failure",
		"h1 Accepted password for deploy x1",
		"h1 Failed password for invalid user OpenVASVT0 x1", "h1 Failed password for invalid user OpenVASVT2 x1", "h1 Failed password for invalid user OpenVASVT9 x1",
		"h1 Failed password for invalid user admin x1", "h1 Failed password for root x1",
		"h2 Failed password for invalid user OpenVASVT3 x1")
	e.want("openlog.ssh-password-login", "h1 deploy x1") // the built-in rule still sees the login
	list, err := e.s.SuppressedEvents(e.ctx, e.org, j.ID)
	e.must(err)
	if len(list) != 2 || list[0].Source != scanner || list[0].HostID != "h1" {
		t.Fatalf("%+v", list)
	}
	// Reading the same logs again changes neither what is excused nor what is not.
	e.exec(`UPDATE security_rule_streams SET cursor_at = cursor_at - interval '2 hours', last_full_sweep_at = NULL WHERE org_id = $1`, e.org)
	e.tick(e.engine("b"), time.Minute)
	if again, _ := e.s.ScanJob(e.ctx, e.org, j.ID); again.Suppressed != 2 {
		t.Fatalf("%+v", again)
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = 'acme.ssh-failure'`, e.org); n != 7 {
		t.Fatalf("%d findings", n)
	}
}

// Adding an address after the fact, or never, excuses nothing.
func TestTheScannersAddressCountsFromTheScanOn(t *testing.T) {
	e := newEngineEnv(t)
	_, err := e.s.SaveRule(e.ctx, e.org, "", failuresRule, true, e.actor)
	e.must(err)
	en := e.engine("a")
	e.tick(en, 0)
	key := e.scanning()
	e.hostTarget("h1", "10.0.0.1")
	j := e.start(key)
	x, err := e.s.ScanSettings(e.ctx, e.org)
	e.must(err)
	x.SourceAddresses = []string{"10.9.9.9"}
	_, err = e.s.UpdateScanSettings(e.ctx, e.org, *x, 0, e.actor)
	e.must(err)
	e.log(e.clock().Add(5*time.Second), "h1", "sshd", unknown("OpenVASVT1", "10.9.9.9", 1))
	e.tick(en, time.Minute)
	e.want("acme.ssh-failure", "h1 Failed password for invalid user OpenVASVT1 x1")
	e.finish(j, key, RunComplete)
}

// A flood under the scanner's name does not fit under what a scan causes.
func TestExcusesAreLimited(t *testing.T) {
	const scanner = "10.9.9.9"
	e := newEngineEnv(t)
	_, err := e.s.SaveRule(e.ctx, e.org, "", failuresRule, true, e.actor)
	e.must(err)
	en := e.engine("a")
	e.tick(en, 0)
	key := e.scanning(scanner)
	e.hostTarget("h1", "10.0.0.1")
	j := e.start(key)
	at := e.clock().Add(time.Second)
	for i := range maxSuppressedLogins + 15 {
		e.log(at.Add(time.Duration(i)*time.Second), "h1", "sshd", unknown("OpenVASVTx", scanner, 1000+i))
	}
	e.tick(en, 2*time.Minute)
	e.want("acme.ssh-failure", "h1 Failed password for invalid user OpenVASVTx x15")
	if got, _ := e.s.ScanJob(e.ctx, e.org, j.ID); got.Suppressed != maxSuppressedLogins {
		t.Fatalf("%+v", got)
	}
}

// The scanner's failed logins and then an administrator's own password login from the same machine is not an attack; the same with
// guesses at a real account is.
func TestTheScannersFailuresDoNotCountAgainstALogin(t *testing.T) {
	const scanner = "10.9.9.9"
	e := newEngineEnv(t)
	en := e.engine("a")
	e.tick(en, 0)
	key := e.scanning(scanner)
	e.hostTarget("h1", "10.0.0.1")
	j := e.start(key)
	at := e.clock().Add(time.Second)
	for i := range 6 {
		e.log(at.Add(time.Duration(i)*time.Second), "h1", "sshd", unknown("OpenVASVTx", scanner, 1000+i))
	}
	e.log(at.Add(10*time.Second), "h1", "sshd", "Accepted password for admin from "+scanner+" port 50130 ssh2")
	e.tick(en, time.Minute)
	e.want("openlog.ssh-success-after-failures")
	e.want("openlog.ssh-password-login", "h1 admin x1")
	if got, _ := e.s.ScanJob(e.ctx, e.org, j.ID); got.Suppressed != 6 {
		t.Fatalf("%+v", got)
	}
	at = e.clock().Add(time.Second)
	for i := range 5 {
		e.log(at.Add(time.Duration(i)*time.Second), "h1", "sshd", fmt.Sprintf("Failed password for admin from %s port %d ssh2", scanner, 2000+i))
	}
	e.log(at.Add(10*time.Second), "h1", "sshd", "Accepted password for admin from "+scanner+" port 50131 ssh2")
	e.tick(en, time.Minute)
	e.want("openlog.ssh-success-after-failures", "h1 admin from "+scanner+" x1")
}

// Somebody who took the scanner over keeps the scan and its window for as long as the server allows, and no longer.
func TestAScannerCannotMakeItsTimeLonger(t *testing.T) {
	e := newEnv(t)
	key := e.scanning("10.9.9.9")
	e.hostTarget("h1", "10.0.0.1")
	j := e.start(key)
	for e.clock().Before(j.DeadlineAt.Add(scanReport + time.Minute)) {
		e.advance(time.Minute)
		if _, err := e.s.ScanHeartbeat(e.ctx, e.org, j.ID, key, "busy", 1); err != nil {
			t.Fatal(err)
		}
	}
	e.must(e.s.SweepScanJobs(e.ctx, e.org))
	got, err := e.s.ScanJob(e.ctx, e.org, j.ID)
	e.must(err)
	if got.Status != RunFailed {
		t.Fatalf("still running: %+v", got)
	}
	w, err := e.s.ScannerWindows(e.ctx, e.org, []string{"h1", "h2"}, j.StartedAt, e.clock())
	e.must(err)
	if len(w) != 1 || w[0].To.After(j.DeadlineAt.Add(scanClockSkew)) {
		t.Fatalf("%+v, deadline %s", w, j.DeadlineAt)
	}
}

// A scan that ends after scanning was switched off announces no next one, or its absence would be reported.
func TestNoScanIsExpectedOnceScanningIsOff(t *testing.T) {
	e := newEnv(t)
	key := e.scanning()
	e.hostTarget("h1", "10.0.0.1")
	j := e.start(key)
	x := *DefaultScanSettings()
	_, err := e.s.UpdateScanSettings(e.ctx, e.org, x, 0, e.actor)
	e.must(err)
	e.finish(j, key, RunPartial)
	if n := e.count(`SELECT count(*) FROM security_scan_scopes WHERE org_id = $1 AND next_due_at IS NOT NULL`, e.org); n != 0 {
		t.Fatalf("%d scans are expected", n)
	}
}
