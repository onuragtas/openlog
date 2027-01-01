package apps

import (
	"bufio"
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/vuln"
)

// The exports of the language ecosystems are read from OSV's bucket like those of the distributions, and can be mirrored with a plain
// copy the same way. npm's is some 200 MB with hundreds of thousands of advisories, of which an installation needs a few hundred, so an
// archive is read as it arrives and only what is about a library in use is kept: neither the memory nor the disk of the api's pod
// has room for the whole.

const (
	// maxExport bounds one download, far above today's sizes.
	maxExport = 2 << 30
	// maxAdvisory bounds one unpacked advisory; a few list thousands of versions.
	maxAdvisory = 32 << 20
	batchSize   = 200
)

// FeedOptions configure a Feed.
type FeedOptions struct {
	// BaseURL is the bucket or a mirror of it (OPENLOG_VULN_FEED_URL).
	BaseURL   string
	Client    *http.Client
	Timeout   time.Duration
	UserAgent string
	Log       *slog.Logger
}

// Feed downloads exports.
type Feed struct{ o FeedOptions }

// NewFeed creates a feed.
func NewFeed(o FeedOptions) *Feed {
	if o.Timeout <= 0 {
		o.Timeout = 10 * time.Minute
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: o.Timeout}
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	return &Feed{o: o}
}

// Read calls keep for every advisory of an ecosystem's export. An error means that the export was not read to its end.
func (f *Feed) Read(ctx context.Context, ecosystem string, keep func(vuln.Vulnerability) error) (total int, err error) {
	target := strings.TrimSuffix(f.o.BaseURL, "/") + "/" + url.PathEscape(ecosystem) + "/all.zip"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", f.o.UserAgent)
	resp, err := f.o.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("download %s: %w", ecosystem, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("download %s: HTTP %s", ecosystem, resp.Status)
	}
	unreadable := 0
	err = streamZip(io.LimitReader(resp.Body, maxExport), func(name string, body []byte) error {
		if !strings.HasSuffix(name, ".json") {
			return nil
		}
		total++
		v, ok := vuln.ParseOSV(body)
		if !ok { // also an advisory without a range, which says nothing about a version
			unreadable++
			return nil
		}
		if v.Score == 0 {
			v.Severity = rated(body)
		}
		return keep(v)
	})
	if err != nil {
		return total, fmt.Errorf("read %s: %w", ecosystem, err)
	}
	if total == 0 {
		return 0, fmt.Errorf("read %s: the archive has no advisories", ecosystem)
	}
	f.o.Log.Debug("vulnerability export read", "ecosystem", ecosystem, "advisories", total, "without_a_range", unreadable)
	return total, nil
}

// rated is GitHub's own word for the severity, for an advisory whose score openlog cannot compute (CVSS 4) or that has none. The Go
// project rates nothing, so its advisories stay without one.
func rated(body []byte) string {
	var doc struct {
		Specific struct {
			Severity string `json:"severity"`
		} `json:"database_specific"`
	}
	_ = json.Unmarshal(body, &doc) // it was parsed before
	switch strings.ToUpper(doc.Specific.Severity) {
	case "CRITICAL":
		return vuln.SeverityCritical
	case "HIGH":
		return vuln.SeverityHigh
	case "MODERATE", "MEDIUM":
		return vuln.SeverityMedium
	case "LOW":
		return vuln.SeverityLow
	}
	return vuln.SeverityNone
}

// Signatures of the parts of a zip archive.
const (
	sigFile       = 0x04034b50
	sigDirectory  = 0x02014b50
	sigEnd        = 0x06054b50
	sigDescriptor = 0x08074b50
)

var errZip = errors.New("not a zip archive that can be read while it arrives")

// streamZip reads a zip archive from its beginning. archive/zip needs the whole file, because the directory is at its end; the parts
// in front of it repeat what is needed. It returns nil only when it got as far as the directory, so an archive that was cut off is
// an error.
func streamZip(r io.Reader, fn func(name string, body []byte) error) error {
	br := bufio.NewReaderSize(r, 1<<16)
	for {
		var sig [4]byte
		if _, err := io.ReadFull(br, sig[:]); err != nil {
			return fmt.Errorf("%w: %w", errZip, noEOF(err))
		}
		switch binary.LittleEndian.Uint32(sig[:]) {
		case sigFile:
		case sigDirectory, sigEnd:
			return nil
		default:
			return errZip
		}
		var h [26]byte
		if _, err := io.ReadFull(br, h[:]); err != nil {
			return noEOF(err)
		}
		flags, method := binary.LittleEndian.Uint16(h[2:]), binary.LittleEndian.Uint16(h[4:])
		packed := int64(binary.LittleEndian.Uint32(h[14:]))
		name := make([]byte, binary.LittleEndian.Uint16(h[22:]))
		if _, err := io.ReadFull(br, name); err != nil {
			return noEOF(err)
		}
		if _, err := br.Discard(int(binary.LittleEndian.Uint16(h[24:]))); err != nil {
			return noEOF(err)
		}
		// With a descriptor the size comes after the data; only a deflated entry shows by itself where it ends.
		later := flags&8 != 0
		if flags&1 != 0 || packed == 0xffffffff || (method == 0 && later) {
			return errZip
		}
		var body bytes.Buffer
		switch method {
		case 0:
			if packed > maxAdvisory {
				return errZip
			}
			if _, err := io.CopyN(&body, br, packed); err != nil {
				return noEOF(err)
			}
		case 8:
			src := io.Reader(br)
			var limited *io.LimitedReader
			if !later {
				limited = &io.LimitedReader{R: br, N: packed}
				src = bufio.NewReader(limited) // flate reads byte by byte from a ByteReader and would wrap anything else itself
			}
			z := flate.NewReader(src)
			n, err := io.Copy(&body, io.LimitReader(z, maxAdvisory+1))
			if err != nil {
				return noEOF(err)
			}
			if n > maxAdvisory {
				return fmt.Errorf("%s unpacks to more than %d bytes", name, maxAdvisory)
			}
			if limited != nil {
				if _, err := io.Copy(io.Discard, limited); err != nil {
					return err
				}
			}
		default:
			return errZip
		}
		if later {
			if err := skipDescriptor(br); err != nil {
				return err
			}
		}
		if err := fn(string(name), body.Bytes()); err != nil {
			return err
		}
	}
}

// skipDescriptor passes the sizes behind an entry. Their signature is optional and their width is written nowhere near them, so what
// follows decides: the next part has to begin there.
func skipDescriptor(br *bufio.Reader) error {
	peek, _ := br.Peek(28)
	for _, n := range []int{16, 24, 12, 20} {
		if len(peek) < n+4 {
			continue
		}
		if signed := n == 16 || n == 24; signed != (binary.LittleEndian.Uint32(peek) == sigDescriptor) {
			continue
		}
		switch binary.LittleEndian.Uint32(peek[n:]) {
		case sigFile, sigDirectory, sigEnd:
			_, err := br.Discard(n)
			return err
		}
	}
	return errZip
}

func noEOF(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}
