package apps

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/vuln"
)

// archive writes a zip the way Go does (sizes behind the data) or the way most other tools do (sizes in front).
func archive(t *testing.T, sizesInFront bool, method uint16, files ...[2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, f := range files {
		h := &zip.FileHeader{Name: f[0], Method: method, Extra: []byte{0xfe, 0xca, 0, 0}}
		if !sizesInFront {
			e, err := w.CreateHeader(h)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.WriteString(e, f[1])
			continue
		}
		body := []byte(f[1])
		if method == zip.Deflate {
			var z bytes.Buffer
			fw, _ := flate.NewWriter(&z, 6)
			_, _ = fw.Write(body)
			_ = fw.Close()
			body = z.Bytes()
		}
		h.CRC32, h.CompressedSize64, h.UncompressedSize64 = crc32.ChecksumIEEE([]byte(f[1])), uint64(len(body)), uint64(len(f[1]))
		e, err := w.CreateRaw(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = e.Write(body)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestStreamZip(t *testing.T) {
	files := [][2]string{{"a.json", "{}"}, {"empty", ""}, {"b.json", strings.Repeat("openlog ", 20_000)}}
	for name, data := range map[string][]byte{"sizes behind": archive(t, false, zip.Deflate, files...), "sizes in front": archive(t, true, zip.Deflate, files...),
		"stored": archive(t, true, zip.Store, files...)} {
		var got [][2]string
		read := func(data []byte) error {
			got = nil
			return streamZip(bytes.NewReader(data), func(n string, b []byte) error { got = append(got, [2]string{n, string(b)}); return nil })
		}
		if err := read(data); err != nil || len(got) != 3 || got[0] != files[0] || got[1] != files[1] || got[2] != files[2] {
			t.Errorf("%s: %v, %d files", name, err, len(got))
		}
		// However it was cut off, it is not a complete archive.
		for _, n := range []int{0, 3, 20, len(data) / 4, len(data) / 2} {
			if err := read(data[:n]); err == nil {
				t.Errorf("%s: %d of %d bytes passed as an archive", name, n, len(data))
			}
		}
	}
	if err := streamZip(strings.NewReader("<html>not found</html>"), nil); err == nil {
		t.Error("a web page passed as an archive")
	}
}

func TestFeedRead(t *testing.T) {
	const ok = `{"id":"GHSA-1","database_specific":{"severity":"MODERATE"},"affected":[{"package":{"ecosystem":"npm","name":"x"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"2"}]}]}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/npm/all.zip":
			_, _ = w.Write(archive(t, false, zip.Deflate, [2]string{"GHSA-1.json", ok}, [2]string{"broken.json", "{"}, [2]string{"readme", "x"}))
		case "/Go/all.zip":
			_, _ = w.Write(archive(t, false, zip.Deflate))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	f := NewFeed(FeedOptions{BaseURL: srv.URL + "/"})
	var ids []string
	keep := func(v vuln.Vulnerability) error { ids = append(ids, v.ID+" "+v.Severity); return nil }
	if total, err := f.Read(t.Context(), "npm", keep); err != nil || total != 2 || len(ids) != 1 || ids[0] != "GHSA-1 medium" {
		t.Errorf("%d %v %v", total, ids, err)
	}
	for _, eco := range []string{"Go", "PyPI"} { // an empty archive would close every finding; a missing one must not either
		if _, err := f.Read(t.Context(), eco, keep); err == nil {
			t.Errorf("%s: no error", eco)
		}
	}
}
