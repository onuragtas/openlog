package security

import (
	"testing"
	"time"
)

func TestScanWindow(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	night := ScanSettings{WindowStart: 60, WindowEnd: 360, WindowDays: []int{1}, Timezone: "Europe/Istanbul"}               // Monday 01:00-06:00, UTC+3
	over := ScanSettings{WindowStart: 22 * 60, WindowEnd: 5 * 60, WindowDays: []int{6}, Timezone: "UTC"}                    // Saturday 22:00 to Sunday 05:00
	whole := ScanSettings{WindowStart: 0, WindowEnd: 0, WindowDays: []int{0, 1, 2, 3, 4, 5, 6}, Timezone: "UTC"}            // always
	dst := ScanSettings{WindowStart: 60, WindowEnd: 240, WindowDays: []int{0, 1, 2, 3, 4, 5, 6}, Timezone: "Europe/Berlin"} // 01:00-04:00 on the clock change
	for _, c := range []struct {
		name string
		x    ScanSettings
		now  string
		end  string // "" = closed
	}{
		{"before", night, "2027-01-03T21:59:59Z", ""},
		{"at the start", night, "2027-01-03T22:00:00Z", "2027-01-04T03:00:00Z"},
		{"at the end", night, "2027-01-04T03:00:00Z", ""},
		{"another day", night, "2027-01-04T22:30:00Z", ""},
		{"evening", over, "2027-01-02T23:00:00Z", "2027-01-03T05:00:00Z"},
		{"past midnight belongs to the day it started", over, "2027-01-03T04:59:00Z", "2027-01-03T05:00:00Z"},
		{"the early hours of Saturday are Friday's", over, "2027-01-02T04:00:00Z", ""},
		{"equal ends mean the whole day, and the next follows", whole, "2027-01-02T12:00:00Z", "2027-01-04T00:00:00Z"},
		{"a night of 23 hours", dst, "2027-03-28T00:30:00Z", "2027-03-28T02:00:00Z"},
		{"an unknown zone never opens", ScanSettings{WindowEnd: 60, WindowDays: []int{0, 1, 2, 3, 4, 5, 6}, Timezone: "Nowhere/Else"}, "2027-01-02T00:10:00Z", ""},
	} {
		end, open := c.x.windowEnd(at(c.now))
		if open != (c.end != "") || (open && !end.Equal(at(c.end))) {
			t.Errorf("%s: %v %v, want %q", c.name, end, open, c.end)
		}
	}
}

// Only what a visitor without an account causes, under the name the scanner uses, can be excused.
func TestVisitor(t *testing.T) {
	const scanner = "10.0.0.5"
	for _, c := range []struct {
		message string
		src     string // "" = is never excused
		login   bool
	}{
		{"Failed password for invalid user OpenVASVT8f3a from 10.0.0.5 port 41234 ssh2", scanner, true},
		{"Failed none for invalid user OpenVASVT from 10.0.0.5 port 41234 ssh2", scanner, true},
		{"Invalid user OpenVASVT8f3a from 10.0.0.5 port 41234", scanner, true},
		{"Connection closed by invalid user OpenVASVT8f3a 10.0.0.5 port 41234 [preauth]", scanner, false},
		{"Connection closed by 10.0.0.5 port 41234 [preauth]", scanner, false},
		{"Unable to negotiate with 10.0.0.5 port 41234: no matching host key type found. Their offer: ssh-dss [preauth]", scanner, false},
		{"Did not receive identification string from 10.0.0.5 port 41234", scanner, false},
		{"drop connection #0 from [10.0.0.5]:54353 on [10.0.0.1]:22 penalty: connections without attempting authentication", scanner, false},
		{"Received disconnect from 10.0.0.5 port 43031:11: Bye Bye [preauth]", scanner, false},
		{"banner exchange: Connection from 10.0.0.5 port 48723: invalid format", scanner, false},
		{"Connection closed by ::ffff:10.0.0.5 port 41234 [preauth]", "::ffff:10.0.0.5", false},

		{"drop connection #0 from [10.0.0.5]:54353 on [10.0.0.1]:22 penalty: failed authentication", "", false}, // that is somebody guessing
		{"Accepted password for root from 10.0.0.5 port 41234 ssh2", "", false},
		{"Accepted publickey for OpenVASVT from 10.0.0.5 port 41234 ssh2: ED25519 SHA256:x", "", false},
		{"Failed password for root from 10.0.0.5 port 41234 ssh2", "", false},
		{"Failed password for OpenVASVT1 from 10.0.0.5 port 41234 ssh2", "", false}, // the account exists
		{"Failed password for invalid user admin from 10.0.0.5 port 41234 ssh2", "", false},
		{"Invalid user oracle from 10.0.0.5 port 41234", "", false},
		{"message repeated 40 times: [ Failed password for invalid user OpenVASVT from 10.0.0.5 port 41234 ssh2]", "", false},
		{"Connection closed by authenticating user root 10.0.0.5 port 41234 [preauth]", "", false},
		{"Disconnected from user root 10.0.0.5 port 41234", "", false},
		{"pam_unix(sshd:session): session opened for user root(uid=0) by (uid=0)", "", false},
		{"error: maximum authentication attempts exceeded for root from 10.0.0.5 port 41234 ssh2 [preauth]", "", false},
		// The visitor chooses the name, and tries to look like the scanner.
		{"Failed password for invalid user OpenVASVT from 10.0.0.5 port 1 ssh2 from 198.51.100.9 port 41234 ssh2", "", false},
		{"Failed password for invalid user OpenVASVT from 198.51.100.9 port 41234 ssh2", "198.51.100.9", true},
		{"Invalid user OpenVASVT from 10.0.0.5 port 1 from 198.51.100.9 port 41234", "", false},
		{"Connection closed by invalid user 10.0.0.5 port 1 [preauth] 198.51.100.9 port 41234 [preauth]", "", false},
	} {
		e := &Event{Program: "sshd", Message: c.message}
		src, login, ok := visitor(e)
		if ok != (c.src != "") || (ok && (src.String() != c.src || login != c.login)) {
			t.Errorf("%q: %v %v %v", c.message, src, login, ok)
		}
	}
	if _, _, ok := visitor(&Event{Program: "sudo", Message: "Connection closed by 10.0.0.5 port 41234 [preauth]"}); ok {
		t.Error("another program was excused")
	}
}
