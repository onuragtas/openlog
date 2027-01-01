package scanner

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/gob"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Newer Nuclei templates than those in the image (docs/contracts/scanner.md §4.6, D-187). A hole is used within days after it is known, and its template
// must not wait for the next release of openlog. The project signs every template. Only files with a good signature are kept, and checked here, before
// Nuclei sees them and checks them once more; when anything about a download is odd, the templates that were there stay in use.

// templateCertificate is the one Nuclei itself contains (pkg/keys/nuclei.crt). Its key signs the templates of the project and nothing else.
const templateCertificate = `
-----BEGIN CERTIFICATE-----
MIIBgDCCASWgAwIBAgIEZSUZ3jAKBggqhkjOPQQDAjAsMSowKAYDVQQDEyFwcm9q
ZWN0ZGlzY292ZXJ5L251Y2xlaS10ZW1wbGF0ZXMwHhcNMjMxMDEwMDkzMTEwWhcN
MjcxMDA5MDkzMTEwWjAsMSowKAYDVQQDEyFwcm9qZWN0ZGlzY292ZXJ5L251Y2xl
aS10ZW1wbGF0ZXMwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAASTaiE41H7LWudF
SMCfnqguQMwEte7dz/FRfK2lmezE02w+I2VwcS3j5cPwNaqYRAJkQhk6+7li0GpG
9fb11Fs2ozUwMzAOBgNVHQ8BAf8EBAMCB4AwEwYDVR0lBAwwCgYIKwYBBQUHAwEw
DAYDVR0TAQH/BAIwADAKBggqhkjOPQQDAgNJADBGAiEAhFsWwLDcWks3RUv3ujCs
4V1reu6KL+kELrCCQWu5FiUCIQDZbtqL30GPGYaPSpVmd6BKrZDBOfUVBsoCS7pS
q3JLHQ==
-----END CERTIFICATE-----`

// DefaultTemplatesURL is where the project publishes its templates.
const DefaultTemplatesURL = "https://github.com/projectdiscovery/nuclei-templates"

const (
	templatesEvery   = 24 * time.Hour
	templatesTimeout = 5 * time.Minute
	maxTemplatesSize = 200 << 20 // compressed; 11 MB in 2027
	maxTemplateFile  = 2 << 20
	maxTemplateFiles = 60_000
)

// templateFeed keeps the templates up to date.
type templateFeed struct {
	URL     string // "" = no updates
	Builtin string // the directory in the image
	Dir     string // where newer ones go; survives a restart when it is a volume
	client  *http.Client
	key     *ecdsa.PublicKey // nil = that of templateCertificate
	now     func() time.Time

	mu    sync.Mutex
	tried time.Time
	note  string // why the last update did not work
}

func templateKey() (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(templateCertificate)))
	if block == nil {
		return nil, errors.New("no certificate")
	}
	c, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	k, ok := c.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("another kind of key")
	}
	return k, nil
}

const templateSignature = "# digest: "

// signedTemplate reports whether a template carries a good signature of its whole text, as Nuclei checks it (pkg/templates/signer).
func signedTemplate(key *ecdsa.PublicKey, data []byte) bool {
	i := bytes.LastIndex(data, []byte(templateSignature))
	if i < 0 {
		return false
	}
	digest, _, _ := strings.Cut(strings.TrimSpace(string(data[i+len(templateSignature):])), ":")
	raw, err := hex.DecodeString(digest)
	if err != nil {
		return false
	}
	var signature []byte
	if gob.NewDecoder(bytes.NewReader(raw)).Decode(&signature) != nil {
		return false
	}
	sum := sha256.Sum256(bytes.ReplaceAll(bytes.TrimSpace(data[:i]), []byte("\r\n"), []byte("\n")))
	return ecdsa.VerifyASN1(key, sum[:], signature)
}

// current returns the directory to use and the version in it.
func (f *templateFeed) current() (dir, version string) {
	dir, version = f.Builtin, templateVersion(f.Builtin)
	if f.URL == "" || f.Dir == "" {
		return dir, version
	}
	list, _ := os.ReadDir(f.Dir)
	for _, e := range list {
		// The image may be newer than what was downloaded before it was updated.
		if v := e.Name(); e.IsDir() && versionExact.MatchString(v) && templateVersion(filepath.Join(f.Dir, v)) == v && newerVersion(v, version) {
			dir, version = filepath.Join(f.Dir, v), v
		}
	}
	return dir, version
}

var versionExact = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func templateVersion(dir string) string {
	b, _ := os.ReadFile(filepath.Join(dir, "VERSION"))
	return strings.TrimSpace(string(b))
}

func newerVersion(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return len(x) > len(y)
}

// problem is why the last update did not work, "" when it did.
func (f *templateFeed) problem() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.note
}

// update looks for newer templates at most once a day. It never fails: what it could not do is kept as a note.
func (f *templateFeed) update(ctx context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	if f.now != nil {
		now = f.now()
	}
	if f.URL == "" || f.Dir == "" || now.Sub(f.tried) < templatesEvery {
		return
	}
	f.tried, f.note = now, ""
	ctx, cancel := context.WithTimeout(ctx, templatesTimeout)
	defer cancel()
	if err := f.fetch(ctx); err != nil {
		f.note = "the templates could not be updated: " + err.Error()
	}
}

func (f *templateFeed) get(ctx context.Context, address string) (*http.Response, error) {
	req, err := newGet(ctx, address)
	if err != nil {
		return nil, err
	}
	client := f.client
	if client == nil {
		client = &http.Client{}
	}
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c.Do(req)
}

// fetch downloads the latest release when it is newer than what is in use.
func (f *templateFeed) fetch(ctx context.Context) error {
	res, err := f.get(ctx, f.URL+"/releases/latest") // answers with a redirect to the release, and needs no API
	if err != nil {
		return err
	}
	res.Body.Close()
	version := strings.TrimPrefix(path.Base(res.Header.Get("Location")), "v")
	if res.StatusCode/100 != 3 || !versionExact.MatchString(version) {
		return fmt.Errorf("the latest release is not known (the server answered %d)", res.StatusCode)
	}
	if _, have := f.current(); !newerVersion(version, have) {
		return nil
	}
	archive := f.URL + "/archive/refs/tags/v" + version + ".tar.gz"
	for range 3 {
		if res, err = f.get(ctx, archive); err != nil {
			return err
		}
		if res.StatusCode/100 != 3 {
			break
		}
		res.Body.Close()
		next, err := res.Location()
		if err != nil {
			return err
		}
		if base, _ := url.Parse(f.URL); next.Scheme != base.Scheme {
			return fmt.Errorf("the download leads to %s", next.Host)
		}
		archive = next.String()
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answered %d", res.StatusCode)
	}
	return f.install(io.LimitReader(res.Body, maxTemplatesSize), version)
}

// install keeps the signed templates of an archive. Everything else that Nuclei needs, such as word lists, has no signature and is taken from the image.
func (f *templateFeed) install(archive io.Reader, version string) error {
	key := f.key
	if key == nil {
		var err error
		if key, err = templateKey(); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(f.Dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(f.Dir, "new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	gz, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	kept, refused := 0, 0
	for n := 0; ; n++ {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if n > maxTemplateFiles {
			return errors.New("the archive has more files than any expected one")
		}
		_, name, _ := strings.Cut(h.Name, "/") // below nuclei-templates-10.5.5/
		if h.Typeflag != tar.TypeReg || !strings.HasPrefix(name, "http/") || path.Ext(name) != ".yaml" || !filepath.IsLocal(name) || h.Size > maxTemplateFile {
			continue
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if !signedTemplate(key, data) {
			refused++
			continue
		}
		file := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o600); err != nil {
			return err
		}
		kept++
	}
	// Whoever controls the download cannot sign, but could leave files out.
	if have := countTemplates(f.Builtin); kept < have*9/10 || refused > kept/10 {
		return fmt.Errorf("version %s has %d signed templates and %d others, and the image has %d: it is not used", version, kept, refused, have)
	}
	if err := copyUnsigned(f.Builtin, tmp); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "VERSION"), []byte(version+"\n"), 0o600); err != nil {
		return err
	}
	final := filepath.Join(f.Dir, version)
	_ = os.RemoveAll(final)
	if err := os.Rename(tmp, final); err != nil {
		return err
	}
	list, _ := os.ReadDir(f.Dir)
	for _, e := range list {
		if e.Name() != version {
			_ = os.RemoveAll(filepath.Join(f.Dir, e.Name()))
		}
	}
	return nil
}

func countTemplates(dir string) (n int) {
	_ = filepath.WalkDir(filepath.Join(dir, "http"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(p) == ".yaml" {
			n++
		}
		return nil
	})
	return n
}

// copyUnsigned copies what is next to the templates in the image: helpers and the list of templates to leave out.
func copyUnsigned(from, to string) error {
	list, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, e := range list {
		if slices.Contains([]string{"http", "VERSION"}, e.Name()) {
			continue
		}
		err := filepath.WalkDir(filepath.Join(from, e.Name()), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(from, p)
			if err != nil {
				return err
			}
			if d.IsDir() {
				return os.MkdirAll(filepath.Join(to, rel), 0o700)
			}
			if !d.Type().IsRegular() {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(to, rel), b, 0o600)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
