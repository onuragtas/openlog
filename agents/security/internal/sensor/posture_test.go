package sensor

import (
	"slices"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestProgramsThatNameADecoy(t *testing.T) {
	var r recentStarts
	now := time.Now()
	start := func(cmd string, ago time.Duration) {
		r.add(&sensorevent.Process{PID: 7, User: "bob", CommandLine: cmd}, now.Add(-ago))
	}
	start("cat /root/old-passwords.txt", time.Minute)
	start("grep -r x old-passwords.txt", 2*time.Second)
	start("ls /root", time.Second)
	if got := r.naming("/root/old-passwords.txt", now); !slices.Equal(got, []string{"grep -r x old-passwords.txt (user bob, process 7)"}) {
		t.Fatalf("%q", got)
	}
	for range 1000 { // only the newest are kept
		start("true", 0)
	}
	if got := r.naming("/root/old-passwords.txt", now); got != nil {
		t.Fatalf("%q", got)
	}
}

func TestTheChecksGiveWay(t *testing.T) {
	share := maxCheckShare
	for range 10 {
		share = checkShare(share, 1.9, 2)
	}
	if share != minCheckShare {
		t.Fatalf("%v while the sensor is near its limit", share)
	}
	for range 100 {
		share = checkShare(share, 0.3, 2)
	}
	if share != maxCheckShare {
		t.Fatalf("%v with room to spare", share)
	}
}
