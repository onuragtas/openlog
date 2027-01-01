package security

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// what the built-in rules say about the changes of a report.
func ruleHits(t *testing.T, known map[string]sensorevent.File, rep *sensorevent.Files) []string {
	t.Helper()
	rules, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	changes := diffFiles(known, rep).Changes
	if known == nil {
		changes = programBaseline(rep)
	}
	var out []string
	for _, c := range changes {
		e := Event{Category: CategoryFile, Fields: c.fields(rep.Category)}
		for _, b := range rules {
			if b.rule.Category != CategoryFile {
				continue
			}
			if f, ok := b.rule.Match(&e); ok {
				out = append(out, strings.TrimPrefix(b.rule.ID, "openlog.")+" "+fill(b.rule.Item, f))
			}
		}
	}
	return out
}

func TestAccountChanges(t *testing.T) {
	type account = sensorevent.Account
	passwd := func(writer string, l ...account) *sensorevent.Files {
		return &sensorevent.Files{Category: sensorevent.CategoryAccounts, Entries: []sensorevent.File{{Path: "/etc/passwd", Type: "file", SHA256: fmt.Sprint(l), Mode: "644", Accounts: l, Writer: writer}}}
	}
	base := []account{{Name: "root", Login: true}, {Name: "www-data", UID: 33}, {Name: "alice", UID: 1000, Login: true}}
	known := map[string]sensorevent.File{"/etc/passwd": passwd("", base...).Entries[0]}
	shell := slices.Clone(base)
	shell[1].Login = true
	for name, tc := range map[string]struct {
		rep  *sensorevent.Files
		want []string
	}{
		"nothing":                    {passwd("none", base...), nil},
		"useradd":                    {passwd("useradd", append(slices.Clone(base), account{Name: "bob", UID: 1001, Login: true})...), nil},
		"a package's account":        {passwd("useradd", append(slices.Clone(base), account{Name: "postgres", UID: 110, Login: true})...), nil},
		"an editor":                  {passwd("none", append(slices.Clone(base), account{Name: "x", Login: true})...), []string{"sensor-account-file /etc/passwd"}},
		"while nobody looked":        {passwd("", append(slices.Clone(base), account{Name: "bob", UID: 1001})...), nil},
		"a service gets a shell":     {passwd("usermod", shell...), nil}, // openlog.account-shell reads it in the log
		"the same, written by hand":  {passwd("none", shell...), []string{"sensor-account-file /etc/passwd", "sensor-account-shell www-data"}},
		"the file is gone":           {&sensorevent.Files{Category: sensorevent.CategoryAccounts, Removed: []sensorevent.RemovedFile{{Path: "/etc/passwd"}}}, []string{"sensor-account-file /etc/passwd"}},
		"only the time of the inode": {&sensorevent.Files{Category: sensorevent.CategoryAccounts, Entries: []sensorevent.File{{Path: "/etc/shadow", Type: "file", Stamp: "2", Mode: "640", Writer: "none"}}}, []string{"sensor-account-file /etc/shadow"}},
	} {
		k := map[string]sensorevent.File{"/etc/passwd": known["/etc/passwd"], "/etc/shadow": {Path: "/etc/shadow", Type: "file", Stamp: "1", Mode: "640"}}
		if got := ruleHits(t, k, tc.rep); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}

	group := func(writer string, members ...string) *sensorevent.Files {
		return &sensorevent.Files{Category: sensorevent.CategoryAccounts, Entries: []sensorevent.File{{Path: "/etc/group", Type: "file", SHA256: fmt.Sprint(members), Mode: "644", Writer: writer,
			Groups: []sensorevent.Group{{Name: "sudo", Members: members}}}}}
	}
	known = map[string]sensorevent.File{"/etc/group": group("", "alice").Entries[0]}
	if got := ruleHits(t, known, group("gpasswd", "alice", "bob")); got != nil { // the log says it
		t.Errorf("%q", got)
	}
	if got := ruleHits(t, known, group("", "alice", "bob")); !slices.Equal(got, []string{"sensor-account-group bob in sudo"}) {
		t.Errorf("%q", got)
	}
	// An account got the group as its main one: /etc/group itself is the same.
	main := group("none", "alice", "x")
	main.Entries[0].SHA256 = known["/etc/group"].SHA256
	if got := ruleHits(t, known, main); !slices.Equal(got, []string{"sensor-account-group x in sudo"}) {
		t.Errorf("%q", got)
	}
	d := diffFiles(map[string]sensorevent.File{"/etc/passwd": passwd("", base...).Entries[0]}, passwd("none", append(slices.Clone(base), account{Name: "x"})...))
	if s := d.Changes[0].text(); !strings.Contains(s, "account x with the id 0 is new") || !strings.Contains(s, "None of the tools for accounts") {
		t.Error(s)
	}
}

func TestProgramChanges(t *testing.T) {
	rep := func(paths ...string) *sensorevent.Files {
		r := &sensorevent.Files{Category: sensorevent.CategoryPrograms, Complete: true}
		for _, p := range paths {
			r.Entries = append(r.Entries, sensorevent.File{Path: p, Type: "file", SHA256: "1", Mode: "755"})
		}
		return r
	}
	if got := ruleHits(t, nil, rep("/usr/local/bin/tool")); !slices.Equal(got, []string{"sensor-program-baseline programs from before"}) {
		t.Errorf("the first look: %q", got)
	}
	if got := ruleHits(t, nil, rep()); got != nil {
		t.Errorf("an ordinary host: %q", got)
	}
	known := map[string]sensorevent.File{"/usr/local/bin/tool": rep("/usr/local/bin/tool").Entries[0]}
	if got := ruleHits(t, known, rep("/usr/bin/kworkerd", "/usr/local/bin/new", "/usr/local/bin/tool")); !slices.Equal(got, []string{"sensor-program-system /usr/bin/kworkerd", "sensor-program-local /usr/local/bin/new"}) {
		t.Errorf("new ones: %q", got)
	}
	again := rep("/usr/local/bin/tool")
	again.Entries[0].SHA256 = "2" // a release that replaces it
	if got := ruleHits(t, known, again); got != nil {
		t.Errorf("another version: %q", got)
	}
}

func TestInboundPolicy(t *testing.T) {
	p := &inboundPolicy{}
	for _, e := range []string{"198.51.100.0/24", "any 25", "any 443 mail-1", "2001:db8::/32 443", "203.0.113.7 host-2"} {
		r, err := parseInbound(e)
		if err != nil {
			t.Fatalf("%s: %v", e, err)
		}
		p.rules = append(p.rules, r)
	}
	for _, tc := range []struct {
		ip, host string
		port     uint16
		expected bool
	}{
		{"198.51.100.9", "web-1", 443, true}, {"203.0.113.9", "web-1", 443, false}, {"203.0.113.9", "web-1", 25, true}, {"203.0.113.9", "MAIL-1", 443, true}, {"203.0.113.9", "mail-1", 22, false},
		{"2001:db8:1:2::/64", "web-1", 443, true}, {"2001:db8:1:2::/64", "web-1", 80, false}, {"203.0.113.7", "host-2", 22, true}, {"rubbish", "web-1", 22, true},
	} {
		x := &sensorevent.Inbound{Port: tc.port, Sources: []sensorevent.InboundSource{{IP: tc.ip, Count: 1}}}
		if got := len(p.unexpected(x, "id", tc.host)) == 0; got != tc.expected {
			t.Errorf("%s to %s:%d: %t", tc.ip, tc.host, tc.port, got)
		}
	}
	for _, bad := range []string{"", "any", "example.com", "198.51.100.0/24 0", "198.51.100.0/24 443 a b"} {
		if _, err := parseInbound(bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
}

func TestHardeningTexts(t *testing.T) {
	for _, id := range sensorevent.HardeningControls {
		if x := HardeningTextOf(id); x.Fix == "" || x.Title.EN == "" || x.Title.TR == "" || x.Title.EN == id {
			t.Errorf("%s has no words", id)
		}
	}
	if len(sensorevent.HardeningControls) != len(hardeningTexts) {
		t.Error("words for a setting no sensor sends")
	}
	got := cleanControls([]sensorevent.HardeningControl{{ID: "aslr", OK: true}, {ID: "newer"}, {ID: "redirects"}, {ID: "firewall"}, {ID: ""}})
	var ids []string
	for _, c := range got {
		ids = append(ids, c.ID)
	}
	if !slices.Equal(ids, []string{"firewall", "redirects", "newer", "aslr"}) {
		t.Errorf("%q", ids)
	}
	if x := HardeningTextOf("newer"); x.Title.EN != "newer" {
		t.Errorf("%+v", x)
	}
}
