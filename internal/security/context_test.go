package security

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLogContext(t *testing.T) {
	e := ParseEvent(LogRecord{At: time.Now(), HostID: "h", Attributes: map[string]string{attrLogSource: "journald", attrIdentifier: "sudo", attrCommand: "sudo"},
		Body: "alice : TTY=pts/0 ; PWD=/home/alice ; USER=root ; COMMAND=/usr/bin/mysql -psecret123 -e select"})
	c := cleanContext(logContext(&e, map[string]string{"program": "sudo"}))
	if c[CtxUser] != "alice" || c[CtxTargetUser] != "root" || c[CtxDirectory] != "/home/alice" || !strings.HasPrefix(c[CtxCommandLine], "/usr/bin/mysql") || strings.Contains(c[CtxCommandLine], "secret123") {
		t.Errorf("%+v", c)
	}
	e = ParseEvent(LogRecord{At: time.Now(), HostID: "h", Attributes: map[string]string{attrLogSource: "journald", attrIdentifier: "sshd", attrCommand: "sshd"}, Body: "Accepted password for bob from ::ffff:192.0.2.9 port 50130 ssh2"})
	c = cleanContext(logContext(&e, map[string]string{"program": "sshd", "user": "bob", "method": "password", "src_ip": "::ffff:192.0.2.9"}))
	if c[CtxRemoteAddress] != "192.0.2.9" || c[CtxRemotePort] != "50130" || c[CtxLoginMethod] != "password" {
		t.Errorf("%+v", c)
	}
	if c := cleanContext(map[string]string{"anything": "x", CtxUser: "a\nb\x1b[0m", CtxCommandLine: strings.Repeat("x", 5000)}); len(c) != 2 || strings.ContainsAny(c[CtxUser], "\n\x1b") || len(c[CtxCommandLine]) > 1024 {
		t.Errorf("%+v", c)
	}
}

func TestTheContextIsNotPartOfTheIdentity(t *testing.T) {
	a := Observation{Source: SourceRules, RuleID: "r", Subject: Subject{Type: SubjectHost, ID: "h"}, Item: "i"}
	b := a
	b.Context, b.Links, b.Phase = map[string]string{CtxPID: "1"}, []string{"x"}, PhaseAccess
	if a.Fingerprint() != b.Fingerprint() {
		t.Error("it changes the identity")
	}
}

func TestEventLinks(t *testing.T) {
	for name, tc := range map[string]struct {
		c    map[string]string
		want string
	}{
		"login":           {map[string]string{CtxUser: "root", CtxLoginMethod: "publickey", CtxRemoteAddress: "203.0.113.9"}, "ip:203.0.113.9 user:h:root"},
		"ipv6 network":    {map[string]string{CtxRemoteAddress: "2001:db8:1:2:3::4"}, "ip:2001:db8:1:2::/64"},
		"private":         {map[string]string{CtxRemoteAddress: "10.0.0.1"}, ""},
		"service of root": {map[string]string{CtxUser: "root", CtxProcess: "/opt/a", CtxParent: "/usr/lib/systemd/systemd"}, "process:h:/opt/a"},
		"who logged in":   {map[string]string{CtxUser: "root", CtxLoginUser: "alice", CtxProcess: "/usr/bin/sudo"}, "user:h:alice"},
		"child":           {map[string]string{CtxProcess: "/tmp/y", CtxParent: "/tmp/x"}, "process:h:/tmp/y process:h:/tmp/x"},
		"from a shell":    {map[string]string{CtxProcess: "/tmp/y", CtxParent: "/usr/bin/bash"}, "process:h:/tmp/y"},
		"file":            {map[string]string{CtxSHA256: strings.Repeat("AB", 32)}, "hash:" + strings.Repeat("ab", 32)},
	} {
		if got := strings.Join(eventLinks(CategoryProcess, "h", tc.c), " "); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
	if l := eventLinks(CategoryHostState, "h", map[string]string{CtxUser: "alice"}); l != nil {
		t.Errorf("%v", l)
	}
}

func TestRaiseSeverity(t *testing.T) {
	for _, tc := range []struct {
		base          string
		hosts, phases int
		want, reasons string
	}{{SeverityHigh, 1, 1, SeverityHigh, ""}, {SeverityHigh, 2, 3, SeverityCritical, "hosts,phases"}, {SeverityMedium, 1, 2, SeverityHigh, "phases"}, {SeverityCritical, 2, 1, SeverityCritical, "hosts"}} {
		if got, r := raiseSeverity(tc.base, tc.hosts, tc.phases); got != tc.want || strings.Join(r, ",") != tc.reasons {
			t.Errorf("%+v: %s %v", tc, got, r)
		}
	}
}

func TestParseLists(t *testing.T) {
	// What must never be on a list, whoever publishes it, is left out.
	p, err := parseDrop([]byte(`{"cidr":"1.10.16.0/20","sblid":"SBL1","rir":"apnic"}` + "\n" + `{"cidr":"0.0.0.0/0"}` + "\n" + `{"cidr":"10.0.0.0/8"}` + "\n" + `{"type":"metadata","timestamp":1}`))
	if err != nil || !slices.Equal(p, []netip.Prefix{netip.MustParsePrefix("1.10.16.0/20")}) {
		t.Errorf("%v %v", p, err)
	}
	if _, err := parseFeodo([]byte("<html>blocked</html>")); err == nil {
		t.Error("a page passed for an empty list")
	}
	if p, err := parseFeodo([]byte("# abuse.ch Feodo Tracker Botnet C2 IP Blocklist\n")); err != nil || len(p) != 0 {
		t.Errorf("%v %v", p, err)
	}
	if _, err := parseAddressLines([]byte("1.1.1.1\n<a>\n<b>\n<c>\n")); err == nil {
		t.Error("accepted")
	}
	if got := originName(netip.MustParseAddr("2001:4860:4860::8888")); got != "8.8.8.8.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.6.8.4.0.6.8.4.1.0.0.2.origin6.asn.cymru.com" {
		t.Error(got)
	}
}
