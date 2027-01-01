//go:build integration

package security

import (
	"context"
	"strings"
	"testing"
	"time"
)

// fakeNetworks is the inventory of an organization's hosts as the test wants it.
type fakeNetworks struct {
	tenant string
	hosts  []HostNetwork
}

func (f *fakeNetworks) HostNetworks(_ context.Context, tenant string, _ time.Time) ([]HostNetwork, bool, error) {
	if tenant != f.tenant {
		return nil, false, nil
	}
	return f.hosts, false, nil
}

func (f *fakeNetworks) LinuxHosts(context.Context, string, time.Time) ([]HostNetwork, error) {
	return f.hosts, nil
}

// From a neighbour in an inventory to an entry, a decision, a finding, and the agent that closes both.
func TestMachinesLifecycle(t *testing.T) {
	e := newEnv(t)
	f := &fakeNetworks{tenant: e.tenant}
	engine := NewEngine(e.s, nil, EngineOptions{Machines: f, Now: e.clock})
	report := func(neighbors ...HostNeighbor) {
		e.Helper()
		e.advance(time.Hour)
		for i := range neighbors {
			neighbors[i].ConfirmedAt, neighbors[i].Interface, neighbors[i].Seen = "", "eth0", []string{"neighbor"}
		}
		f.hosts = []HostNetwork{{HostID: "h1", HostName: "web-1", ReportedAt: e.clock(), Neighbors: neighbors, Interfaces: []HostInterface{{Name: "eth0", MAC: macA, Addresses: []string{"10.0.0.1/24"}}}}}
	}
	run := func() {
		e.Helper()
		e.must(engine.machines(e.ctx))
	}
	list := func(filter MachineFilter) *MachineList {
		e.Helper()
		filter.Limit = 50
		l, err := e.s.Machines(e.ctx, e.org, filter)
		e.must(err)
		return l
	}
	findings := func(status string) int {
		return e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = 'openlog.machine-new' AND status = $2`, e.org, status)
	}

	first := HostNeighbor{Address: "10.0.0.9", MAC: macB, Gateway: true}
	report(first)
	run()
	l := list(MachineFilter{})
	if l.Total != 1 || l.ByState[MachineNew] != 1 || l.Machines[0].Address.String() != "10.0.0.9" || !l.Machines[0].Gateway || l.Machines[0].SeenBy[0].Name != "web-1" {
		t.Fatalf("%+v", l)
	}
	id := l.Machines[0].ID
	d, err := e.s.Discovery(e.ctx, e.org)
	e.must(err)
	if d.AlertNew || d.Observers != 1 || d.LearningUntil == nil || d.LastRunAt == nil || d.LastError != "" {
		t.Fatalf("%+v", d)
	}
	// Not due again for five minutes, whoever asks.
	if orgs, err := e.s.claimMachineOrgs(e.ctx); err != nil || len(orgs) != 0 {
		t.Fatalf("%v, %v", orgs, err)
	}

	// Another address: the same entry.
	first.Address = "10.0.0.19"
	report(first)
	run()
	if l = list(MachineFilter{Query: "10.0.0.9"}); l.Total != 1 || l.Machines[0].ID != id || l.Machines[0].Address.String() != "10.0.0.19" {
		t.Fatalf("%+v", l.Machines)
	}
	for q, want := range map[string]int{macB: 1, "0.0.19": 1, "nothing": 0} {
		if l = list(MachineFilter{Query: q}); l.Total != want {
			t.Errorf("%q finds %d", q, l.Total)
		}
	}

	// What people decide, and what they must say.
	until := e.clock().Add(48 * time.Hour)
	past := e.clock().Add(-time.Hour)
	for _, c := range []struct {
		state, reason string
		until         *time.Time
	}{{MachineCannotInstall, " ", nil}, {MachineIgnored, "", nil}, {MachineIgnored, "", &past}, {"gone", "", nil}} {
		if _, err := e.s.DecideMachines(e.ctx, e.org, []string{id}, c.state, c.reason, c.until, e.actor); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
	other := newEnv(t)
	if _, err := other.s.DecideMachines(e.ctx, other.org, []string{id}, MachineNotOurs, "", nil, other.actor); err != ErrNotFound {
		t.Errorf("another organization: %v", err)
	}
	if n, err := e.s.DecideMachines(e.ctx, e.org, []string{id}, MachineIgnored, "moving out", &until, e.actor); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if l = list(MachineFilter{States: []string{MachineIgnored}}); l.Total != 1 || l.Machines[0].Reason != "moving out" || l.Machines[0].DecidedEmail != e.actor.Email {
		t.Fatalf("%+v", l)
	}
	e.advance(49 * time.Hour) // the date has passed
	if l = list(MachineFilter{States: []string{MachineNew}}); l.Total != 1 || l.ByState[MachineIgnored] != 0 {
		t.Fatalf("%+v", l)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'discovery.machine.decide'`, e.org); n != 1 {
		t.Errorf("%d audit entries", n)
	}

	// A machine that turns up while openlog is still learning, and one after, before and after somebody wanted to know.
	second, third, fourth := HostNeighbor{Address: "10.0.0.20", MAC: "00:11:22:00:00:20"}, HostNeighbor{Address: "10.0.0.30", MAC: "00:11:22:00:00:30"}, HostNeighbor{Address: "10.0.0.40", MAC: "00:11:22:00:00:40"}
	e.must(e.s.SetDiscovery(e.ctx, e.org, true, e.actor))
	report(first, second)
	run()
	for range 6 {
		e.advance(23 * time.Hour)
		report(first, second)
		run()
	}
	if findings("open") != 0 {
		t.Fatal("reported while learning")
	}
	e.must(e.s.SetDiscovery(e.ctx, e.org, false, e.actor))
	report(first, second, third)
	run()
	e.must(e.s.SetDiscovery(e.ctx, e.org, true, e.actor))
	report(first, second, third, fourth)
	run()
	if findings("open") != 1 {
		t.Fatalf("%d findings", findings("open"))
	}
	fs, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: "openlog.machine-new"})
	e.must(err)
	if x := fs[0]; x.Title != "New machine on the network: 10.0.0.40" || x.Severity != SeverityMedium || x.Subject.ID != "h1" || x.Subject.Type != SubjectHost {
		t.Fatalf("%+v", x)
	}
	// Another address changes nothing, and a decision ends it.
	fourth.Address = "10.0.0.41"
	report(first, second, third, fourth)
	run()
	if findings("open") != 1 || findings("resolved") != 0 {
		t.Fatal("a new address made another finding")
	}
	id = list(MachineFilter{Query: "10.0.0.41"}).Machines[0].ID
	_, err = e.s.DecideMachines(e.ctx, e.org, []string{id}, MachineNotOurs, "", nil, e.actor)
	e.must(err)
	run() // at once, not in five minutes
	if findings("resolved") != 1 {
		t.Fatal("still open after a decision")
	}
	_, err = e.s.DecideMachines(e.ctx, e.org, []string{id}, MachineNew, "", nil, e.actor)
	e.must(err)
	e.advance(time.Minute)
	run()
	if findings("open") != 1 {
		t.Fatal("not open again")
	}

	// Its agent reports: the entry and the finding close by themselves.
	report(first, second, third, fourth)
	f.hosts = append(f.hosts, HostNetwork{HostID: "h4", HostName: "db-4", ReportedAt: e.clock(), Interfaces: []HostInterface{{Name: "eth0", MAC: fourth.MAC, Addresses: []string{"10.0.0.41/24"}}}})
	run()
	if l = list(MachineFilter{Closed: true}); l.Total != 1 || l.Closed != 1 || l.Machines[0].HostID != "h4" || findings("open") != 0 {
		t.Fatalf("%+v, %d open", l, findings("open"))
	}

	// Kept for 90 days after it was last seen.
	e.advance(89 * 24 * time.Hour)
	e.must(e.s.Prune(e.ctx))
	if l = list(MachineFilter{}); l.Total != 3 {
		t.Fatalf("%d after 89 days", l.Total)
	}
	e.advance(2 * 24 * time.Hour)
	e.must(e.s.Prune(e.ctx))
	if l = list(MachineFilter{}); l.Total != 0 {
		t.Fatalf("%d after 91 days", l.Total)
	}
}

// Two entries for one machine become one in the database too, although its hardware address is unique there.
func TestMachinesMerge(t *testing.T) {
	e := newEnv(t)
	hosts := func(list ...HostNeighbor) []HostNetwork {
		return []HostNetwork{{HostID: "h1", HostName: "web-1", ReportedAt: e.clock(), Neighbors: list, Interfaces: []HostInterface{{Name: "eth0", MAC: macA, Addresses: []string{"10.0.0.1/24"}}}}}
	}
	save := func(list ...HostNeighbor) {
		e.Helper()
		e.advance(time.Hour)
		_, err := e.s.saveSightings(e.ctx, e.org, hosts(list...), "", nil)
		e.must(err)
	}
	save(HostNeighbor{Address: "10.9.0.5", Seen: []string{"connection"}, Ports: []int{5432}}, HostNeighbor{Address: "10.0.0.7", MAC: macB, Seen: []string{"neighbor"}})
	l, err := e.s.Machines(e.ctx, e.org, MachineFilter{Query: "10.9.0.5", Limit: 5})
	e.must(err)
	_, err = e.s.DecideMachines(e.ctx, e.org, []string{l.Machines[0].ID}, MachineNotOurs, "", nil, e.actor)
	e.must(err)
	save(HostNeighbor{Address: "10.9.0.5", MAC: macB, Seen: []string{"neighbor"}})
	if l, err = e.s.Machines(e.ctx, e.org, MachineFilter{Limit: 5}); err != nil || l.Total != 1 || l.Machines[0].MAC != macB || l.Machines[0].Decision != MachineNotOurs || len(l.Machines[0].Ports) != 1 {
		t.Fatalf("%+v, %v", l, err)
	}
}

func TestComplianceKnowsWhetherNewMachinesAreReported(t *testing.T) {
	e := newEnv(t)
	state := func() CheckState {
		e.Helper()
		states, _, err := e.s.ComplianceStates(e.ctx, e.org, true)
		e.must(err)
		return states["rule:openlog.machine-new"]
	}
	if st := state(); st.Active || st.Reason != IdleDisabled {
		t.Errorf("switched off: %+v", st)
	}
	e.must(e.s.SetDiscovery(e.ctx, e.org, true, e.actor))
	if st := state(); st.Active || strings.TrimSpace(st.Reason) == IdleDisabled {
		t.Errorf("without a host that looks: %+v", st)
	}
}
