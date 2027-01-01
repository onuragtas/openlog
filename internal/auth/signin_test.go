package auth

import (
	"testing"
	"time"
)

var t0 = time.Date(2027, 1, 5, 10, 0, 0, 0, time.UTC)

// attack tries every step as soon as it is let through, for a day, and returns how many tries it had and the longest wait.
func attack(r Throttle, d time.Duration) (n int, longest time.Duration) {
	var s ThrottleState
	for now := t0; now.Before(t0.Add(d)); {
		next, wait := r.Take(s, now)
		if wait > 0 {
			longest = max(longest, wait)
			now = now.Add(wait)
			continue
		}
		s = next
		n++
	}
	return n, longest
}

func TestThrottle(t *testing.T) {
	// The limits of an account and of an address with the default settings (begin).
	w := 15 * time.Minute
	account := Throttle{Limit: 10, Drain: w, Base: throttleBase, Max: w}
	if n, longest := attack(account, 24*time.Hour); n < 90 || n > 120 || longest != w {
		t.Errorf("an account: %d tries in a day, longest wait %v", n, longest)
	}
	address := Throttle{Limit: 50, Drain: w / 3, Base: throttleBase, Max: w}
	if n, longest := attack(address, 24*time.Hour); n < 250 || n > 400 || longest > w {
		t.Errorf("an address: %d tries in a day, longest wait %v", n, longest)
	}
	var (
		s    ThrottleState
		wait time.Duration
		got  []time.Duration
	)
	now := t0
	for range 16 {
		s, wait = account.Take(s, now)
		if wait != 0 {
			t.Fatalf("blocked for %v without waiting", wait)
		}
		if s.BlockedUntil.IsZero() {
			got = append(got, 0)
			continue
		}
		got = append(got, s.BlockedUntil.Sub(now))
		now = s.BlockedUntil
	}
	if got[8] != 0 || got[9] != 30*time.Second || got[10] != time.Minute || got[11] != 2*time.Minute || got[15] != w {
		t.Errorf("delays %v", got)
	}
	// It is over by itself.
	if s, wait = account.Take(s, now.Add(24*time.Hour)); wait != 0 || s.Level != 1 || !s.BlockedUntil.IsZero() {
		t.Errorf("a day later: %+v, wait %v", s, wait)
	}
}

// RFC 6238 appendix B, the SHA-1 rows, cut to six digits.
func TestTOTP(t *testing.T) {
	secret := []byte("12345678901234567890")
	for unix, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		at := time.Unix(unix, 0)
		if got := totpCode(secret, totpStep(at)); got != want {
			t.Errorf("%d: %s, want %s", unix, got, want)
		}
		for d, ok := range map[time.Duration]bool{0: true, 30 * time.Second: true, -30 * time.Second: true, 60 * time.Second: false, -60 * time.Second: false} {
			if at.Add(d).Unix() < 0 {
				continue
			}
			if step, got := matchTOTP(secret, want, at.Add(d)); got != ok || (ok && step != totpStep(at)) {
				t.Errorf("%d%+v: %v %d", unix, d, got, step)
			}
		}
	}
	for in, want := range map[string]bool{"123456": true, " 123 456 ": true, "123-456": true, "12345": false, "1234567": false, "12345a": false, "１２３４５６": false} {
		if _, got := normalizeCode(in); got != want {
			t.Errorf("%q is a code: %v", in, got)
		}
	}
}

func TestRecoveryCodesDiffer(t *testing.T) {
	codes, hashes, err := newRecoveryCodes()
	if err != nil || len(codes) != 10 || len(hashes) != 10 {
		t.Fatal(codes, err)
	}
	seen := map[string]bool{}
	for i, c := range codes {
		clean, totp := normalizeCode(c)
		if seen[c] || totp || len(clean) != recoveryCodeLen || string(HashSecret(clean)) != string(hashes[i]) {
			t.Errorf("%q", c)
		}
		seen[c] = true
	}
}

func TestSuspiciousSignIn(t *testing.T) {
	for _, tc := range []struct {
		source, total int
		want          bool
	}{{0, 0, false}, {4, 9, false}, {5, 5, true}, {0, 10, true}} {
		if SuspiciousSignIn(tc.source, tc.total) != tc.want {
			t.Errorf("%+v", tc)
		}
	}
}
