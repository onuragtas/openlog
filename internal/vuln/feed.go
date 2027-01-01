package vuln

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// The feed sync. OSV publishes one zip per distribution, and openlog reads the ones its hosts actually run. The base URL is
// configurable so an installation without internet access can point at a mirror it fills itself — the catalog is public
// data, so mirroring it is a copy, not an integration.
//
// A pass reads the archive's directory and then only the advisories whose checksum is not the one seen last (archive.go).
// Of those it keeps what is about a release that a host runs.

// DefaultBaseURL is the OSV export bucket.
const DefaultBaseURL = "https://osv-vulnerabilities.storage.googleapis.com"

// SourceOSV names the feed in the catalog.
const SourceOSV = "osv"

// MaxArchiveBytes bounds one export. Ubuntu's is a gigabyte; the cap is what keeps a wrong URL from being read for hours.
const MaxArchiveBytes = 8 << 30

// parserVersion is part of the scope: raising it makes every installation read the exports again in full, which is needed
// when the parser learns to see more in an advisory that has not changed.
const parserVersion = 1

// FetcherOptions configure a Fetcher.
type FetcherOptions struct {
	// BaseURL is where the exports are downloaded from (OPENLOG_VULN_FEED_URL).
	BaseURL string
	// HTTPClient is used for the downloads; nil means a client with Timeout.
	HTTPClient *http.Client
	// Timeout bounds one request.
	Timeout time.Duration
	// UserAgent identifies openlog to the mirror.
	UserAgent string
	Log       *slog.Logger
}

// Fetcher reads exports into a catalog.
type Fetcher struct {
	o      FetcherOptions
	client *http.Client
}

// NewFetcher creates a fetcher.
func NewFetcher(o FetcherOptions) *Fetcher {
	if o.BaseURL == "" {
		o.BaseURL = DefaultBaseURL
	}
	if o.Timeout <= 0 {
		o.Timeout = 10 * time.Minute
	}
	if o.UserAgent == "" {
		o.UserAgent = "openlog"
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	client := o.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: o.Timeout}
	}
	return &Fetcher{o: o, client: client}
}

// ArchiveURL is where one export lives. Its name is part of the path, so it is escaped: "Rocky Linux" has a space.
func (f *Fetcher) ArchiveURL(export string) string {
	return strings.TrimSuffix(f.o.BaseURL, "/") + "/" + url.PathEscape(export) + "/all.zip"
}

// ErrNoSuchEcosystem is returned for an export the feed does not publish.
var ErrNoSuchEcosystem = errors.New("the feed has no such ecosystem")

// Wanted is what the hosts of the installation need from the feed.
type Wanted struct {
	// Releases are the hosts' ("Ubuntu:22.04").
	Releases []string
	// Kernels are the kernel sources they have. Ubuntu lists every flaw for some thirty flavours of the kernel, a million
	// rows per release, of which a host runs one.
	Kernels []string
}

// scope is what was kept of an export.
type scope struct {
	Parser   int      `json:"parser"`
	Releases []string `json:"releases"`
	Kernels  []string `json:"kernels,omitempty"`
}

func (s scope) covers(o scope) bool {
	in := func(have, want []string) bool {
		return !slices.ContainsFunc(want, func(v string) bool { return !slices.Contains(have, v) })
	}
	return s.Parser == o.Parser && in(s.Releases, o.Releases) && in(s.Kernels, o.Kernels)
}

// exportsOf lists the exports to read, each with the scope wanted from it.
func exportsOf(w Wanted) map[string]scope {
	out := map[string]scope{}
	for _, release := range w.Releases {
		d, ok := distributionOf(release)
		if !ok {
			continue
		}
		for _, export := range d.exports {
			s := out[export]
			s.Parser = parserVersion
			s.Releases = append(s.Releases, release)
			if d.scheme == SchemeDpkg {
				s.Kernels = w.Kernels
			}
			out[export] = s
		}
	}
	return out
}

// keep reports whether an affected range is wanted. All releases count and not only the export's: SUSE and openSUSE share
// advisories, and whichever is read last must not undo the other.
func (w Wanted) keep(a Affected) bool {
	if !slices.Contains(w.Releases, a.Ecosystem) {
		return false
	}
	if d, _ := distributionOf(a.Ecosystem); d.scheme == SchemeDpkg && isKernelSource(a.Package) {
		return slices.Contains(w.Kernels, a.Package)
	}
	return true
}

// Sync brings the catalog up to date with every export the hosts need, recording the outcome of each one. A failing export
// does not stop the others: an installation with Debian and Alpine hosts must not lose both because one was unavailable.
func Sync(ctx context.Context, f *Fetcher, catalog Catalog, wanted Wanted, log *slog.Logger) error {
	exports := exportsOf(wanted)
	names := make([]string, 0, len(exports))
	for name := range exports {
		names = append(names, name)
	}
	slices.Sort(names)
	var firstErr error
	for _, export := range names {
		start := time.Now()
		var total, changed int
		var err error
		// The export is replaced while it is read now and then. Reading it again is cheap: what was stored stays stored.
		for range 3 {
			if total, changed, err = f.syncExport(ctx, catalog, export, exports[export], wanted); !errors.Is(err, errArchiveChanged) {
				break
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_ = catalog.MarkSync(ctx, SourceOSV, export, time.Now().UTC(), total, err)
		if err != nil {
			log.Warn("cannot sync vulnerability feed", "ecosystem", export, "err", err)
			if firstErr == nil {
				firstErr = fmt.Errorf("%s: %w", export, err)
			}
			continue
		}
		log.Info("vulnerability feed synced", "ecosystem", export, "releases", exports[export].Releases, "advisories", total,
			"changed", changed, "duration", time.Since(start).Round(time.Second))
	}
	return firstErr
}

// repeatsEntries reports an Ubuntu notice (USN) whose CVEs all have an entry of their own. A notice lists several CVEs for
// several releases, and only the entries say which release each of them is about: one that does not name a release means the
// release is not affected. (Debian's entries leave out releases for another reason, the end of regular support, so its
// bulletins are weighed per release when matching: see redundant.)
func repeatsEntries(v Vulnerability, entries map[string]uint32) bool {
	if !strings.HasPrefix(v.ID, "USN-") {
		return false
	}
	n := 0
	for _, a := range v.Aliases {
		if strings.HasPrefix(a, "CVE-") {
			if _, ok := entries["UBUNTU-"+a]; !ok {
				return false
			}
			n++
		}
	}
	return n > 0
}

// namesNoFlaw reports a bulletin that is about something else: a time zone database, a repair of an earlier update. Some
// real flaws have no CVE either, and those say what they are.
func namesNoFlaw(v Vulnerability) bool {
	bulletin := strings.HasPrefix(v.ID, "USN-") || strings.HasPrefix(v.ID, "DSA-") || strings.HasPrefix(v.ID, "DLA-")
	return bulletin && !slices.ContainsFunc(v.Aliases, func(a string) bool { return strings.HasPrefix(a, "CVE-") }) &&
		!strings.Contains(v.Summary, "security update") && !strings.Contains(v.Summary, "vulnerabilit")
}

func (f *Fetcher) syncExport(ctx context.Context, catalog Catalog, export string, want scope, wanted Wanted) (total, changed int, err error) {
	seen, stored, err := catalog.FeedEntries(ctx, export)
	if err != nil {
		return 0, 0, err
	}
	var have scope
	full := json.Unmarshal([]byte(stored), &have) != nil || !have.covers(want)

	z, archive, err := openRemoteZip(ctx, f.client, f.ArchiveURL(export), f.o.UserAgent)
	if err != nil {
		return 0, 0, err
	}
	current := make(map[string]uint32, len(archive.File))
	var read []*zip.File
	for _, file := range archive.File {
		id, ok := strings.CutSuffix(file.Name, ".json")
		if !ok || id == "" || len(id) > 128 {
			continue
		}
		current[id] = file.CRC32
		if crc, ok := seen[id]; full || !ok || crc != file.CRC32 {
			read = append(read, file)
		}
	}
	// Advisories that left the archive are deleted from the catalog, so an archive that lost most of them is not believed.
	if len(current) == 0 || len(current) < len(seen)/2 {
		return 0, 0, fmt.Errorf("the archive has %d advisories and had %d", len(current), len(seen))
	}

	const batchSize = 500
	var upsert []Vulnerability
	var remove []string
	flush := func(limit int) error {
		if len(upsert) > limit {
			if err := catalog.Upsert(ctx, SourceOSV, upsert); err != nil {
				return err
			}
			upsert = upsert[:0]
		}
		if len(remove) > limit {
			if err := catalog.Remove(ctx, SourceOSV, remove); err != nil {
				return err
			}
			remove = remove[:0]
		}
		return nil
	}
	skipped := 0
	err = z.entries(read, func(file *zip.File, body []byte) error {
		id := strings.TrimSuffix(file.Name, ".json")
		v, ok := ParseOSV(body)
		if !ok && len(body) == 0 {
			skipped++
			delete(current, id) // so that the next pass tries it again
			return nil
		}
		v.Affected = slices.DeleteFunc(v.Affected, func(a Affected) bool { return !wanted.keep(a) })
		if !ok || v.Withdrawn || len(v.Affected) == 0 || repeatsEntries(v, current) || namesNoFlaw(v) {
			remove = append(remove, id)
		} else {
			upsert = append(upsert, v)
		}
		return flush(batchSize)
	})
	if err != nil {
		return 0, 0, err
	}
	if err := flush(0); err != nil {
		return 0, 0, err
	}
	if skipped > 0 {
		f.o.Log.Warn("some advisories could not be read", "ecosystem", export, "skipped", skipped)
	}
	if !full { // what else was kept stays kept
		want = have
	}
	text, err := json.Marshal(want)
	if err != nil {
		return 0, 0, err
	}
	return len(current), len(read), catalog.FinishExport(ctx, SourceOSV, export, string(text), current)
}
