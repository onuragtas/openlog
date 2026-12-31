package hostidentity

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var t0 = time.UnixMilli(1_800_000_000_123)

func testRequest() Request {
	return Request{Method: "POST", Path: "/v1/logs", LicenseKey: "license", BodySHA256: BodyDigest([]byte("payload"))}
}

func mustSign(t *testing.T, k *Key, r Request) string {
	t.Helper()
	h, err := k.Sign(r, t0)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSignVerify(t *testing.T) {
	k, err := NewKey("host-1")
	if err != nil {
		t.Fatal(err)
	}
	h := mustSign(t, k, testRequest())
	c, err := Parse(h)
	if err != nil {
		t.Fatal(err)
	}
	if c.HostID != "host-1" || !c.Time.Equal(t0) || Fingerprint(c.PublicKey) != k.Fingerprint() {
		t.Fatalf("claim = %+v", c)
	}
	if !c.Verify(testRequest()) {
		t.Fatal("valid signature refused")
	}
	padded := testRequest()
	padded.LicenseKey = " license\n"
	if !c.Verify(padded) {
		t.Fatal("blanks around the license key break the signature; HTTP removes them on the way")
	}
	if h == mustSign(t, k, testRequest()) {
		t.Fatal("two signatures of the same request share a nonce")
	}

	for name, change := range map[string]func(*Request){
		"method":  func(r *Request) { r.Method = "PUT" },
		"path":    func(r *Request) { r.Path = "/v1/metrics" },
		"license": func(r *Request) { r.LicenseKey = "other organization" },
		"body":    func(r *Request) { r.BodySHA256 = BodyDigest([]byte("tampered")) },
	} {
		r := testRequest()
		change(&r)
		if c.Verify(r) {
			t.Errorf("signature still valid after changing the %s", name)
		}
	}

	other, _ := NewKey("host-1")
	for name, change := range map[string]func(*Claim){
		"host id": func(c *Claim) { c.HostID = "host-2" },
		"time":    func(c *Claim) { c.Time = c.Time.Add(time.Millisecond) },
		"nonce":   func(c *Claim) { c.Nonce[0]++ },
		"key":     func(c *Claim) { c.PublicKey = other.PublicKey() },
	} {
		forged := c
		change(&forged)
		if forged.Verify(testRequest()) {
			t.Errorf("signature still valid after changing the %s", name)
		}
	}
}

func TestParseRefusesMalformed(t *testing.T) {
	k, _ := NewKey("host-1")
	good := strings.Split(mustSign(t, k, testRequest()), ".")
	with := func(i int, v string) string {
		f := append([]string(nil), good...)
		f[i] = v
		return strings.Join(f, ".")
	}
	for name, v := range map[string]string{
		"empty":             "",
		"too few fields":    strings.Join(good[:5], "."),
		"too many fields":   strings.Join(good, ".") + ".x",
		"unknown version":   with(0, "v2"),
		"empty host":        with(1, ""),
		"host with newline": with(1, b64.EncodeToString([]byte("a\nb"))),
		"host with blanks":  with(1, b64.EncodeToString([]byte(" host-1"))),
		"host not base64":   with(1, "*"),
		"host too long":     with(1, b64.EncodeToString([]byte(strings.Repeat("a", MaxHostIDLen+1)))),
		"short key":         with(2, good[2][:40]),
		"time with sign":    with(3, "+"+good[3]),
		"time with zeros":   with(3, "0"+good[3]),
		"negative time":     with(3, "-1"),
		"huge time":         with(3, "9223372036854775807"),
		"short nonce":       with(4, "AAAA"),
		"short signature":   with(5, "AAAA"),
		"oversized":         strings.Repeat("a", maxHeaderLen+1),
	} {
		if _, err := Parse(v); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: err = %v, want ErrMalformed", name, err)
		}
	}
}

func TestLoadOrCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), Subdir)
	if _, err := Load(dir, "host-1"); !errors.Is(err, ErrNoKey) {
		t.Fatalf("Load before creation: %v", err)
	}
	k, created, err := LoadOrCreate(dir, "host-1")
	if err != nil || !created {
		t.Fatalf("created = %v, err = %v", created, err)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(Path(dir, "host-1"))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %v, err = %v", fi.Mode(), err)
		}
	}
	again, created, err := LoadOrCreate(dir, "host-1")
	if err != nil || created || again.Fingerprint() != k.Fingerprint() {
		t.Fatalf("second start: created = %v, err = %v, same key = %v", created, err, again.Fingerprint() == k.Fingerprint())
	}
	// A clone that got its own machine id must not reuse the image's key.
	clone, created, err := LoadOrCreate(dir, "host-2")
	if err != nil || !created || clone.Fingerprint() == k.Fingerprint() {
		t.Fatalf("new host id: created = %v, err = %v", created, err)
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 2 {
		t.Fatalf("temporary files left behind: %v", ents)
	}
}

func TestLoadOrCreateTightensMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no mode bits")
	}
	dir := t.TempDir()
	if _, _, err := LoadOrCreate(dir, "h"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(Path(dir, "h"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadOrCreate(dir, "h"); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(Path(dir, "h")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", fi.Mode())
	}
}

func TestLoadOrCreateCorruptAndUnusable(t *testing.T) {
	dir := t.TempDir()
	path := Path(dir, "h")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, created, err := LoadOrCreate(dir, "h"); err != nil || !created {
		t.Fatalf("damaged file: created = %v, err = %v", created, err)
	}
	if _, err := os.Stat(path + ".corrupt"); err != nil {
		t.Fatalf("damaged file not kept: %v", err)
	}

	// A key that cannot be stored must not be used.
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if k, _, err := LoadOrCreate(filepath.Join(blocked, Subdir), "h"); err == nil || k != nil {
		t.Fatalf("key = %v, err = %v", k, err)
	}

	if runtime.GOOS != "windows" {
		link := t.TempDir()
		if err := os.Symlink(path, Path(link, "h")); err != nil {
			t.Fatal(err)
		}
		if _, _, err := LoadOrCreate(link, "h"); err == nil {
			t.Fatal("followed a symlink")
		}
	}
}

func TestLoadOrCreateRace(t *testing.T) {
	dir := t.TempDir()
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		seen = map[string]bool{}
		made int
	)
	for range 16 {
		wg.Go(func() {
			k, created, err := LoadOrCreate(dir, "h")
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			seen[k.Fingerprint()] = true
			if created {
				made++
			}
		})
	}
	wg.Wait()
	if len(seen) != 1 || made != 1 {
		t.Fatalf("%d keys in use, %d created; want one", len(seen), made)
	}
}

func TestKeyNeverPrints(t *testing.T) {
	k, _ := NewKey("h")
	seed := k.private.Seed()
	secrets := []string{fmt.Sprintf("%x", seed), b64.EncodeToString(seed), fmt.Sprint(seed), fmt.Sprintf("%x", []byte(k.private))}
	var logged strings.Builder
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("key", "key", k)
	j, _ := k.MarshalJSON()
	out := fmt.Sprintf("%v %+v %#v %s %x %d", k, k, k, k, k, k) + logged.String() + string(j)
	for _, s := range secrets {
		if strings.Contains(out, s) {
			t.Fatal("private key printed")
		}
	}
	if !strings.Contains(out, k.Fingerprint()) {
		t.Fatal("fingerprint missing")
	}
}

func TestList(t *testing.T) {
	dir := filepath.Join(t.TempDir(), Subdir)
	if ks, err := List(dir); err != nil || len(ks) != 0 {
		t.Fatalf("missing directory: %v, %v", ks, err)
	}
	k, _, err := LoadOrCreate(dir, "h")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "junk.key"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	ks, err := List(dir)
	if err != nil || len(ks) != 1 || ks[0].HostID() != "h" || ks[0].Fingerprint() != k.Fingerprint() {
		t.Fatalf("List = %v, %v", ks, err)
	}
}
