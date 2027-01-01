package scanner

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sign(t *testing.T, key *ecdsa.PrivateKey, text string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(text))
	sig, err := ecdsa.SignASN1(rand.Reader, key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	_ = gob.NewEncoder(&b).Encode(sig)
	return fmt.Sprintf("%s\n%s%x:922c64590222798bb761d5b6d8e72950", text, templateSignature, b.Bytes())
}

func TestTemplateUpdates(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	builtin := t.TempDir()
	write := func(name, text string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(builtin, name)), 0o755)
		if err := os.WriteFile(filepath.Join(builtin, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 20 {
		write(fmt.Sprintf("http/%d.yaml", i), "old")
	}
	write("VERSION", "10.5.5\n")
	write("helpers/words.txt", "built-in")
	archive := func(version string, good int, more map[string]string) []byte {
		var b bytes.Buffer
		gz := gzip.NewWriter(&b)
		w := tar.NewWriter(gz)
		put := func(name, text string) {
			_ = w.WriteHeader(&tar.Header{Name: "nuclei-templates-" + version + "/" + name, Typeflag: tar.TypeReg, Size: int64(len(text)), Mode: 0o644})
			_, _ = w.Write([]byte(text))
		}
		for i := range good {
			put(fmt.Sprintf("http/%d.yaml", i), sign(t, key, fmt.Sprintf("id: t%d", i)))
		}
		for k, v := range more {
			put(k, v)
		}
		_ = w.Close()
		_ = gz.Close()
		return b.Bytes()
	}
	var body []byte
	latest, asked := "v10.6.0", 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		switch {
		case r.URL.Path == "/x/releases/latest":
			http.Redirect(w, r, "/x/releases/tag/"+latest, http.StatusFound)
		case strings.HasPrefix(r.URL.Path, "/x/archive/"):
			http.Redirect(w, r, "/download", http.StatusFound)
		default:
			_, _ = w.Write(body)
		}
	}))
	defer srv.Close()
	now := time.Now()
	f := &templateFeed{URL: srv.URL + "/x", Builtin: builtin, Dir: filepath.Join(t.TempDir(), "feed"), key: &key.PublicKey, now: func() time.Time { return now }}
	day := func(b []byte) string {
		t.Helper()
		body, now = b, now.Add(25*time.Hour)
		f.update(t.Context())
		_, v := f.current()
		return v
	}
	tampered := strings.Replace(sign(t, key, "id: evil"), "evil", "more", 1)
	for name, b := range map[string][]byte{"not an archive": []byte("<html>"), "too few": archive("10.6.0", 10, nil), "nobody's": archive("10.6.0", 0, map[string]string{"http/a.yaml": "x"}),
		"many without a signature": archive("10.6.0", 20, map[string]string{"http/a.yaml": "x", "http/b.yaml": tampered, "http/c.yaml": sign(t, other, "id: c")})} {
		if v := day(b); v != "10.5.5" || f.problem() == "" {
			t.Errorf("%s: %s is used, %q", name, v, f.problem())
		}
	}
	if v := day(archive("10.6.0", 20, map[string]string{"http/evil.yaml": tampered, "http/../../../escape.yaml": sign(t, key, "id: x"), "helpers/words.txt": "downloaded", "code/a.yaml": sign(t, key, "id: code")})); v != "10.6.0" || f.problem() != "" {
		t.Fatalf("%s %q", v, f.problem())
	}
	dir, _ := f.current()
	if b, _ := os.ReadFile(filepath.Join(dir, "helpers/words.txt")); string(b) != "built-in" || countTemplates(dir) != 20 {
		t.Errorf("%q, %d templates", b, countTemplates(dir))
	}
	for _, p := range []string{"http/evil.yaml", "code/a.yaml", "../escape.yaml", "../../escape.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err == nil {
			t.Errorf("%s was written", p)
		}
	}
	// Once a day, no older one, and the image wins when it is newer.
	n := asked
	f.update(t.Context())
	latest = "v10.5.9"
	if v := day(nil); v != "10.6.0" || asked != n+1 {
		t.Errorf("%s, asked %d times", v, asked-n)
	}
	write("VERSION", "10.7.0\n")
	if _, v := f.current(); v != "10.7.0" {
		t.Errorf("%s is used", v)
	}
	f.URL = ""
	if d, _ := f.current(); d != builtin {
		t.Errorf("%s is used although updates are off", d)
	}
}

func TestTemplateCertificate(t *testing.T) {
	k, err := templateKey()
	if err != nil || k.Curve != elliptic.P256() {
		t.Fatal(k, err)
	}
	if signedTemplate(k, []byte("id: x\n# digest: 4a0a0047")) || signedTemplate(k, []byte("id: x")) {
		t.Error("accepted without a signature")
	}
}
