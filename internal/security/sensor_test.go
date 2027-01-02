package security

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func file(path, sha, mode string) sensorevent.File {
	return sensorevent.File{Path: path, Type: "file", SHA256: sha, Mode: mode, Owner: "root", Group: "root"}
}

func pristine(f sensorevent.File) sensorevent.File { f.Package, f.Pristine = "pkg", true; return f }

func TestDiffFiles(t *testing.T) {
	known := func(l ...sensorevent.File) map[string]sensorevent.File {
		m := map[string]sensorevent.File{}
		for _, f := range l {
			m[f.Path] = f
		}
		return m
	}
	keys := func(mode string, k ...string) sensorevent.File {
		f := file("/root/.ssh/authorized_keys", strings.Join(k, ""), mode)
		for _, x := range k {
			fp, opt, _ := strings.Cut(x, " ")
			f.Keys = append(f.Keys, sensorevent.AuthorizedKey{Fingerprint: fp, Type: "ssh-ed25519", Options: opt})
		}
		return f
	}
	a, b := file("/etc/a", "1", "644"), file("/etc/b", "1", "644")
	for name, tc := range map[string]struct {
		known map[string]sensorevent.File
		rep   sensorevent.Files
		want  []string
	}{
		"the first report is the baseline": {nil, sensorevent.Files{Complete: true, Entries: []sensorevent.File{a, b}}, nil},
		"nothing changed":                  {known(a), sensorevent.Files{Complete: true, Entries: []sensorevent.File{a}}, nil},
		"added, changed and removed": {known(a, b), sensorevent.Files{Complete: true, Entries: []sensorevent.File{file("/etc/a", "2", "644"), file("/etc/c", "1", "644")}},
			[]string{"/etc/a modified content", "/etc/c added ", "/etc/b removed "}},
		"a report of changes says nothing about the rest": {known(a, b), sensorevent.Files{Entries: []sensorevent.File{file("/etc/a", "1", "600")}}, []string{"/etc/a modified mode"}},
		"removed with and without a package behind it": {known(a, b), sensorevent.Files{Removed: []sensorevent.RemovedFile{{Path: "/etc/a", Explained: true}, {Path: "/etc/b"}, {Path: "/etc/never"}}},
			[]string{"/etc/b removed "}},
		"an upgrade":                            {known(pristine(a)), sensorevent.Files{Entries: []sensorevent.File{pristine(file("/etc/a", "2", "644"))}}, nil},
		"a package's file is no longer its own": {known(pristine(a)), sensorevent.Files{Entries: []sensorevent.File{{Path: "/etc/a", Type: "file", SHA256: "2", Mode: "644", Package: "pkg"}}}, []string{"/etc/a modified content"}},
		"a key": {known(keys("600", "k1", "k2")), sensorevent.Files{Category: sensorevent.CategoryAuthorizedKeys, Complete: true, Entries: []sensorevent.File{keys("600", "k1 from=x", "k3")}},
			[]string{"/root/.ssh/authorized_keys key_changed k1", "/root/.ssh/authorized_keys key_added k3", "/root/.ssh/authorized_keys key_removed k2"}},
		"a new file with keys": {known(), sensorevent.Files{Category: sensorevent.CategoryAuthorizedKeys, Complete: true, Entries: []sensorevent.File{keys("600", "k1")}},
			[]string{"/root/.ssh/authorized_keys key_added k1"}},
		"who may write the keys": {known(keys("600", "k1")), sensorevent.Files{Category: sensorevent.CategoryAuthorizedKeys, Complete: true, Entries: []sensorevent.File{keys("666", "k1")}},
			[]string{"/root/.ssh/authorized_keys modified mode"}},
	} {
		var got []string
		for _, c := range diffFiles(tc.known, &tc.rep).Changes {
			got = append(got, c.Path+" "+c.Change+" "+c.Detail)
			if c.text() == "" {
				t.Errorf("%s: no text", name)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

func TestDestination(t *testing.T) {
	for addr, want := range map[string]string{
		"127.0.0.1": "loopback loopback", "::1": "loopback loopback", "0.0.0.0": "loopback loopback", "::ffff:127.0.0.1": "loopback loopback",
		"192.168.1.4": "internal internal", "172.16.0.9": "internal internal", "100.64.3.2": "internal internal", "169.254.169.254": "internal internal", "255.255.255.255": "internal internal",
		"fd00::1": "internal internal", "fe80::1": "internal internal", "203.0.113.9": "external 203.0.113.9", "::ffff:203.0.113.9": "external 203.0.113.9",
		"2001:db8:1:2::5": "external 2001:db8:1:2::/64", "x": " ",
	} {
		scope, dest := destination(addr)
		if got := scope + " " + dest; got != want {
			t.Errorf("%s: %q, want %q", addr, got, want)
		}
	}
}

func TestOutboundPolicy(t *testing.T) {
	now := time.Now()
	p := &outboundPolicy{alerts: true, learning: map[learner]time.Time{{"h1", ""}: now.Add(-time.Hour), {"h2", ""}: now.Add(time.Hour)}, rules: map[string][]OutboundRule{
		"/app": {{Program: "/app", Destination: "203.0.113.0/24", Port: 443, Decision: OutboundAllow}, {HostID: "h9", Program: "/app", Destination: DestinationAny, Decision: OutboundAllow},
			{Program: "/app", Destination: "198.51.100.1", Decision: OutboundReject}}}}
	for _, tc := range []struct {
		host, program, addr string
		port                int
		want                string
	}{
		{"h1", "/app", "203.0.113.9", 443, "true"}, {"h1", "/app", "::ffff:203.0.113.9", 443, "true"}, {"h1", "/app", "203.0.113.9", 80, "false"},
		{"h1", "/app", "198.51.100.1", 443, "false"}, {"h1", "/other", "203.0.113.9", 443, "false"}, {"h1", "/app", "192.168.0.1", 443, ""},
		{"h2", "/app", "198.51.100.7", 443, ""}, {"h3", "/app", "198.51.100.7", 443, ""},
	} {
		scope, _ := destination(tc.addr)
		if got := p.allowed(tc.host, tc.program, "", scope, tc.addr, tc.port, now); got != tc.want {
			t.Errorf("%+v: %q", tc, got)
		}
	}
	p.alerts = false
	if p.allowed("h1", "/app", "", ScopeExternal, "198.51.100.7", 443, now) != "" {
		t.Error("asked although alerts are off")
	}
}

func TestProposeOutbound(t *testing.T) {
	at := time.Now()
	seen := func(host, program, dest string, port int) outboundObservation {
		return outboundObservation{host, OutboundProposal{Program: program, Destination: dest, Port: port, Tool: sensorevent.Tool(program), FirstSeen: at, LastSeen: at}}
	}
	in := []outboundObservation{seen("h1", "/usr/bin/curl", "203.0.113.1", 443), seen("h1", "/app", ScopeInternal, 5432), seen("h2", "/app", ScopeInternal, 5432),
		seen("h1", "/done", "203.0.113.1", 443), seen("h1", "/no", "203.0.113.1", 443), seen("h1", "/one", "203.0.113.1", 443)}
	for i := range maxSingleDestinations + 1 {
		in = append(in, seen("h1", "/cdn", netip.AddrFrom4([4]byte{198, 51, 100, byte(i)}).String(), 443))
	}
	rules := map[string][]OutboundRule{"/done": {{Program: "/done", Destination: "203.0.113.0/24", Decision: OutboundAllow}},
		"/no": {{Program: "/no", Destination: DestinationAny, Decision: OutboundReject}}}
	var got []string
	for _, p := range proposeOutbound(in, &outboundPolicy{rules: rules}) {
		got = append(got, strings.Join([]string{p.HostID, p.Program, p.Destination, p.Tool}, " "))
	}
	want := []string{" /app internal ", "h1 /one 203.0.113.1 ", "h1 /cdn any ", "h1 /usr/bin/curl 203.0.113.1 download"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestOutboundRuleNormalize(t *testing.T) {
	for dest, want := range map[string]string{"203.0.113.9/24": "203.0.113.0/24", " ANY ": "any", "Internal": "internal", "::ffff:203.0.113.9": "203.0.113.9",
		"example.com": "", "": "", "fe80::1%eth0": ""} {
		r := OutboundRule{Program: "/app", Destination: dest, Decision: OutboundAllow}
		err := r.normalize()
		if (err == nil) != (want != "") || err == nil && r.Destination != want {
			t.Errorf("%q: %q, %v", dest, r.Destination, err)
		}
	}
}

// UDP and TCP to the same address and port are two things, also where only one of them was learned or decided about.
func TestOutboundPolicyOfUDP(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	const udp = sensorevent.ProtocolUDP
	l := &learnedOutbound{cutoff: map[learner]time.Time{{"h1", ""}: past, {"h1", udp}: past, {"h2", ""}: past, {"h2", udp}: now.Add(time.Hour), {"h3", ""}: past},
		dests: map[outboundKey]map[string]bool{}, near: map[outboundKey]map[netip.Prefix]bool{}, ports: map[outboundKey]map[int]bool{}}
	l.add("h1", "/app", "", "203.0.113.7", 443)
	l.add("h1", "/dns", udp, "198.51.100.1", 53)
	l.add("h1", "/game", udp, "198.51.100.1", 40001)
	for i := range maxSingleDestinations + 1 {
		l.add("h1", "/peers", udp, "198.51.100.1", 6000+i)
	}
	l.add("h1", "/many", udp, DestinationAny, 0)
	p := &outboundPolicy{alerts: true, learnedCounts: true, learning: l.cutoff, learned: l, rules: map[string][]OutboundRule{
		"/both": {{Program: "/both", Destination: "192.0.2.1", Port: 443, Decision: OutboundAllow}},
		"/udp":  {{Program: "/udp", Destination: "192.0.2.1", Port: 443, Protocol: udp, Decision: OutboundAllow}},
		"/tcp":  {{Program: "/tcp", Destination: "192.0.2.1", Decision: OutboundAllow}, {Program: "/tcp", Destination: DestinationAny, Protocol: udp, Decision: OutboundReject}}}}
	for _, tc := range []struct {
		host, program, protocol, addr string
		port                          int
		want                          string
	}{
		{"h1", "/app", "", "203.0.113.7", 443, "true"}, {"h1", "/app", udp, "203.0.113.7", 443, "false"},
		{"h1", "/dns", udp, "198.51.100.2", 53, "true"}, {"h1", "/dns", "", "198.51.100.1", 53, "false"}, {"h1", "/dns", udp, "192.0.2.9", 53, "false"},
		{"h1", "/game", udp, "198.51.100.1", 61234, "true"}, {"h1", "/game", udp, "198.51.100.1", 1234, "false"},
		{"h1", "/peers", udp, "192.0.2.9", 9, "true"}, {"h1", "/peers", "", "192.0.2.9", 9, "false"}, {"h1", "/many", udp, "192.0.2.9", 9, "true"},
		{"h1", "/both", "", "192.0.2.1", 443, "true"}, {"h1", "/both", udp, "192.0.2.1", 443, "true"},
		{"h1", "/udp", "", "192.0.2.1", 443, "false"}, {"h1", "/udp", udp, "192.0.2.1", 443, "true"},
		{"h1", "/tcp", "", "192.0.2.1", 443, "true"}, {"h1", "/tcp", udp, "192.0.2.1", 443, "false"},
		{"h2", "/x", "", "192.0.2.1", 443, "false"}, {"h2", "/x", udp, "192.0.2.1", 443, ""}, // still learns UDP
		{"h3", "/x", udp, "192.0.2.1", 443, ""}, // has not said yet that it sees UDP
	} {
		if got := p.allowed(tc.host, tc.program, tc.protocol, ScopeExternal, tc.addr, tc.port, now); got != tc.want {
			t.Errorf("%+v: %q", tc, got)
		}
	}
}

func TestOutboundItemOfUDP(t *testing.T) {
	for item, want := range map[string]OutboundRule{
		"/app to 203.0.113.7:443":        {Program: "/app", Destination: "203.0.113.7", Port: 443},
		"/app to 203.0.113.7:443/udp":    {Program: "/app", Destination: "203.0.113.7", Port: 443, Protocol: "udp"},
		"/app to 2001:db8::/64:53/udp":   {Program: "/app", Destination: "2001:db8::/64", Port: 53, Protocol: "udp"},
		"/app to many addresses:443":     {Program: "/app", Destination: DestinationAny, Port: 443},
		"/app to many addresses:any/udp": {Program: "/app", Destination: DestinationAny, Protocol: "udp"},
		"/app to many addresses:any":     {},
		"/app to 203.0.113.7:443/sctp":   {},
		"/app to 203.0.113.7:port":       {},
	} {
		want.Decision = OutboundAllow
		got, ok := outboundOfItem(item)
		if ok != (want.Program != "") || ok && got != want {
			t.Errorf("%s: %+v, %t", item, got, ok)
		}
	}
}

func TestProposeOutboundOfUDP(t *testing.T) {
	at := time.Now()
	seen := func(program, protocol, dest string, port int) outboundObservation {
		return outboundObservation{"h1", OutboundProposal{Program: program, Protocol: protocol, Destination: dest, Port: port, FirstSeen: at, LastSeen: at}}
	}
	in := []outboundObservation{seen("/app", "", "203.0.113.1", 443), seen("/app", "udp", "203.0.113.1", 443), seen("/peers", "udp", ScopeInternal, 53)}
	for i := range maxSingleDestinations + 1 {
		in = append(in, seen("/peers", "udp", "198.51.100.1", 40000+i))
	}
	var got []string
	for _, p := range proposeOutbound(in, &outboundPolicy{}) {
		got = append(got, p.Program+" "+p.Destination+" "+portText(p.Protocol, p.Port))
	}
	if want := []string{"/app 203.0.113.1 443", "/app 203.0.113.1 443/udp", "/peers internal 53/udp", "/peers any 0/udp"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// A rule somebody wrote when the sensor saw TCP only does not begin to report UDP.
func TestOwnRulesAskForUDP(t *testing.T) {
	rule := func(detection string) *Rule {
		r, err := ParseRule([]byte("title: x\nid: custom.x\nlevel: high\nlogsource: {product: linux, category: network_connection}\ndetection:\n  selection: " + detection +
			"\n  condition: selection\nopenlog: {finding: x, item: '{Image}'}\n"))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	run := &sensorRun{rules: []*Rule{rule("{DestinationPort: '53'}")}}
	tcp := Event{Category: CategoryConnection, HostID: "h", Fields: map[string]string{"Image": "/a", "DestinationPort": "53", "Protocol": "tcp"}}
	udp := Event{Category: CategoryConnection, HostID: "h", Fields: map[string]string{"Image": "/a", "DestinationPort": "53", "Protocol": "udp"}}
	if len(run.match(&tcp, "")) != 1 || len(run.match(&udp, "")) != 0 {
		t.Error("an old rule means TCP")
	}
	run.rules = []*Rule{rule("{DestinationPort: '53', Protocol: [udp, tcp]}")}
	if len(run.match(&tcp, "")) != 1 || len(run.match(&udp, "")) != 1 {
		t.Error("this one means both")
	}
}
