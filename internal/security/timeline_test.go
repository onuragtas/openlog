package security

import (
	"slices"
	"testing"
	"time"
)

func TestFindingAddresses(t *testing.T) {
	for _, c := range []struct {
		item  string
		attrs map[string]string
		want  []string
	}{
		{"root from 203.0.113.7", map[string]string{"src_ip": "203.0.113.7"}, []string{"203.0.113.7"}},
		{"root from 2001:db8:1:2::/64", map[string]string{"src_ip": "2001:db8:1:2:3:4:5:6"}, []string{"2001:db8:1:2:3:4:5:6"}},
		{"443/tcp", map[string]string{"user": "10.0.0.1"}, nil},
		{"", map[string]string{"destination.address": "::ffff:198.51.100.4"}, []string{"198.51.100.4"}},
		{"127.0.0.1 0.0.0.0 1.2.3 dead:beef", nil, nil},
		{"1.1.1.1 1.1.1.2 1.1.1.3 1.1.1.4 1.1.1.5 1.1.1.6", nil, []string{"1.1.1.1", "1.1.1.2", "1.1.1.3", "1.1.1.4", "1.1.1.5"}},
	} {
		f := Finding{Item: c.item, Evidence: []Evidence{{Text: "from 192.0.2.99", Attributes: c.attrs}}}
		if got := f.Addresses(); !slices.Equal(got, c.want) {
			t.Errorf("%q %v: %q, want %q", c.item, c.attrs, got, c.want)
		}
	}
}

func TestParseLogin(t *testing.T) {
	rec := func(program, command, body string) LogRecord {
		return LogRecord{At: time.Now(), HostID: "h", Body: body, Attributes: map[string]string{attrLogSource: "journald", attrIdentifier: program, attrCommand: command}}
	}
	for _, c := range []struct {
		rec                 LogRecord
		kind, user, address string
	}{
		{rec("sshd", "sshd", "Accepted publickey for deploy from 203.0.113.7 port 50122 ssh2: ED25519 SHA256:x"), LoginAccepted, "deploy", "203.0.113.7"},
		{rec("sshd-session", "sshd-session", "Accepted password for root from 2001:db8::1 port 1 ssh2"), LoginAccepted, "root", "2001:db8::1"},
		{rec("sshd", "sshd", "Failed password for invalid user a b from 203.0.113.7 port 1 ssh2"), LoginFailed, "a b", "203.0.113.7"},
		{rec("sudo", "sudo", "ali : TTY=pts/0 ; PWD=/ ; USER=root ; COMMAND=/bin/ls"), LoginSudo, "ali", ""},
		{rec("su", "su", "pam_unix(su:session): session opened for user root(uid=0) by ali(uid=1000)"), LoginSu, "root", ""},
		{rec("sshd", "logger", "Accepted publickey for deploy from 203.0.113.7 port 50122 ssh2"), "", "", ""}, // anybody can write that
		{rec("sshd", "sshd", "Connection closed by 203.0.113.7 port 40022"), "", "", ""},
		{rec("app", "app", "Accepted password for root from 203.0.113.7 port 1 ssh2"), "", "", ""},
	} {
		got, ok := ParseLogin(c.rec)
		if ok != (c.kind != "") || got.Kind != c.kind || got.User != c.user || got.Address != c.address {
			t.Errorf("%q: %+v %v", c.rec.Body, got, ok)
		}
	}
	if got, _ := ParseLogin(rec("sudo", "sudo", "ali : TTY=pts/0 ; COMMAND=/usr/bin/mysql -phunter2")); got.Text != "ali : TTY=pts/0 ; COMMAND=/usr/bin/mysql -p***" {
		t.Errorf("not masked: %q", got.Text)
	}
}

func TestEveryChangeNeedsADeployment(t *testing.T) {
	a, b := Deployment{Service: "a"}, Deployment{Service: "b"}
	if got := everyChange([][]Deployment{{a}, {a, b}}); len(got) != 2 {
		t.Errorf("%+v", got)
	}
	if got := everyChange([][]Deployment{{a}, {}, {b}}); got != nil {
		t.Errorf("a change without a deployment is explained by those of others: %+v", got)
	}
}
