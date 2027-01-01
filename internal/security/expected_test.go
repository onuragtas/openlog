package security

import (
	"testing"
	"time"
)

func TestWildcard(t *testing.T) {
	for _, c := range []struct {
		pattern, s string
		want       bool
	}{
		{"/usr/bin/apt-get update", "/usr/bin/apt-get update", true},
		{"/usr/bin/apt-get update", "/usr/bin/apt-get update x", false},
		{"/usr/bin/apt-get *", "/usr/bin/apt-get install nginx", true},
		{"/usr/bin/apt-get *", "/usr/bin/apt-get", false},
		{"/usr/bin/apt-get *", "/tmp/usr/bin/apt-get x", false},
		{"/bin/systemctl * nginx", "/bin/systemctl restart nginx", true},
		{"/bin/systemctl * nginx", "/bin/systemctl nginx", false},
		{"/a*b*a", "/aba", true},
		{"/a*a", "/a", false},
		{"/a.c", "/abc", false}, // not a regular expression
	} {
		if got := wildcard(c.pattern, c.s); got != c.want {
			t.Errorf("%q on %q: %v", c.pattern, c.s, got)
		}
	}
}

func TestAnEntryCoversWhatItSays(t *testing.T) {
	sudo := func(line string) *expectedFact {
		e := sample{Program: "sudo", Message: line}.event(time.Now())
		rules, err := expectedRules()
		if err != nil {
			t.Fatal(err)
		}
		r := rules["openlog.sudo-new-user"]
		fields, ok := r.Match(&e)
		if !ok {
			t.Fatalf("no match: %s", line)
		}
		return (&hit{rule: r, event: &e, fields: fields}).fact()
	}
	apt := Expected{Kind: ExpectSudo, User: "alice", Target: "root", Command: "/usr/bin/apt-get *"}
	all := Expected{Kind: ExpectSudo, User: "alice"}
	plain := "   alice : TTY=pts/0 ; PWD=/home/alice ; USER=root ; COMMAND=/usr/bin/apt-get update"
	if f := sudo(plain); !apt.covers(f) || !all.covers(f) {
		t.Fatalf("%+v", f)
	}
	// Directory and arguments are the user's: neither may make another command look like an expected one.
	for _, line := range []string{
		"alice : TTY=pts/0 ; PWD=/tmp/x ; USER=root ; COMMAND=/usr/bin/apt-get x ; USER=root ; COMMAND=/bin/bash",
		"alice : TTY=pts/0 ; PWD=/tmp ; USER=root ; COMMAND=/bin/bash ; COMMAND=/usr/bin/apt-get x",
	} {
		if f := sudo(line); apt.covers(f) || !all.covers(f) {
			t.Errorf("%s: %+v", line, f)
		}
	}
	login := func(user, ip, host string) *expectedFact {
		return newFact(ExpectSSH, host, "", map[string]string{"user": user, "src_ip": ip})
	}
	net := Expected{Kind: ExpectSSH, User: "ada", Network: "192.0.2.0/24", HostID: "h1"}
	for _, c := range []struct {
		f    *expectedFact
		want bool
	}{{login("ada", "192.0.2.9", "h1"), true}, {login("ada", "::ffff:192.0.2.9", "h1"), true}, {login("bob", "192.0.2.9", "h1"), false},
		{login("ada", "192.0.3.9", "h1"), false}, {login("ada", "192.0.2.9", "h2"), false}, {login("ada", "UNKNOWN", "h1"), false}} {
		if net.covers(c.f) != c.want {
			t.Errorf("%+v: want %v", c.f, c.want)
		}
	}
}

func TestExpectedEntriesAreChecked(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	for name, x := range map[string]Expected{
		"no reason":       {Kind: ExpectSSH, User: "a"},
		"everything":      {Kind: ExpectSSH, User: "*", Network: "*", Reason: "r"},
		"bad network":     {Kind: ExpectSSH, Network: "office", Reason: "r"},
		"sudo of anybody": {Kind: ExpectSudo, Reason: "r"},
		"bare name":       {Kind: ExpectSudo, User: "a", Command: "apt-get *", Reason: "r"},
		"over already":    {Kind: ExpectSSH, User: "a", Reason: "r", ExpiresAt: &past},
		"kind":            {Kind: "x", User: "a", Reason: "r"},
	} {
		if x.normalize(now) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	x := Expected{Kind: ExpectSSH, User: " ada ", Network: "192.0.2.77/24", Reason: "r"}
	if err := x.normalize(now); err != nil || x.User != "ada" || x.Network != "192.0.2.0/24" {
		t.Fatalf("%+v %v", x, err)
	}
}

func TestAnEndCountsForWhatHadBegunBefore(t *testing.T) {
	day := func(n int) time.Time { return time.Date(2027, 1, n, 0, 0, 0, 0, time.UTC) }
	ends := learningEnds{{"", "", day(3)}, {"r", "h2", day(6)}, {"", "", day(20)}}
	week := 7 * 24 * time.Hour
	for _, c := range []struct {
		rule, host string
		since      time.Time
		want       time.Time
		ended      bool
	}{{"r", "h1", day(1), day(3), true}, {"r", "h1", day(4), day(11), false}, {"r", "h2", day(4), day(6), true}, {"q", "h2", day(4), day(11), false}} {
		if got, ended := ends.until(c.rule, c.host, c.since, week); !got.Equal(c.want) || ended != c.ended {
			t.Errorf("%+v: %s %v", c, got, ended)
		}
	}
}

func TestTheThresholdDecidesWhatIsSentAtOnce(t *testing.T) {
	event := func(sev string) *notifiable { return &notifiable{kind: KindEvent, severity: sev} }
	for _, c := range []struct {
		n    *notifiable
		from string
		want bool
	}{{event(SeverityHigh), SeverityHigh, true}, {event(SeverityMedium), SeverityHigh, false}, {event(SeverityMedium), SeverityMedium, true},
		{event(SeverityHigh), SeverityCritical, false}, {event(SeverityInfo), SeverityLow, false},
		{&notifiable{kind: KindState, severity: SeverityCritical}, SeverityLow, false},
		{&notifiable{kind: KindEvent, severity: SeverityLow, raisedAttack: SeverityHigh}, SeverityHigh, true},
		{&notifiable{kind: KindEvent, severity: SeverityLow, raisedAttack: SeverityHigh}, SeverityCritical, false}} {
		if c.n.immediate(c.from) != c.want {
			t.Errorf("%+v from %s: want %v", c.n, c.from, c.want)
		}
	}
}
