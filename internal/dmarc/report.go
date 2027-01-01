// Package dmarc reads DMARC aggregate reports (RFC 7489): out of a file or an e-mail, and out of a mailbox over IMAP.
//
// A report is written by a stranger, and so is the e-mail it comes in. Everything has a limit before it is decompressed or parsed, and XML
// is read record by record. What a report says is not proven either: whoever can send mail to the mailbox can send a made-up report.
package dmarc

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/netip"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// Limits.
const (
	// MaxFile is the largest file or e-mail that is looked at.
	MaxFile = 16 << 20
	maxXML  = 32 << 20 // all reports of one file together, decompressed
	// maxRatio is checked above ratioFrom: real reports compress about 30 to 1, a bomb 1000 to 1.
	maxRatio   = 200
	ratioFrom  = 1 << 20
	maxRecords = 20_000
	maxReports = 10 // in one file or e-mail
	maxParts   = 50
	maxDepth   = 5
	maxCount   = 1_000_000_000
)

// ErrNoReport says that an e-mail or file holds no aggregate report.
var ErrNoReport = errors.New("there is no DMARC aggregate report in it")

var errTooLarge = errors.New("it is too large, or it unpacks to far more than a report would")

// Report is one aggregate report, reduced to what openlog uses.
type Report struct {
	Reporter, ID string
	Begin, End   time.Time
	Domain       string // whose policy was applied
	Policy       string // p=: none, quarantine or reject
	SubPolicy    string // sp=, "" when it is not stated
	Percent      int
	Sources      []Source
}

// Source is what one address sent with one result.
type Source struct {
	Address string
	Count   int64
	// SPF and DKIM: the check passed and the domain in it is the one in From (aligned).
	SPF, DKIM   bool
	Disposition string // none, quarantine or reject: what the receiver did
}

// Parse reads the reports of a file: XML, gzip or zip, told apart by their first bytes and not by a name.
func Parse(data []byte) ([]*Report, error) {
	if len(data) > MaxFile {
		return nil, errTooLarge
	}
	docs, err := unpack(data, maxXML)
	if err != nil {
		return nil, err
	}
	out := make([]*Report, 0, len(docs))
	for _, d := range docs {
		r, err := parseXML(d)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil, ErrNoReport
	}
	return out, nil
}

func unpack(data []byte, limit int) ([][]byte, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0x1f, 0x8b}):
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("gzip: %w", err)
		}
		b, err := inflate(zr, len(data), limit)
		if err != nil {
			return nil, err
		}
		return [][]byte{b}, nil
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("zip: %w", err)
		}
		var out [][]byte
		for _, f := range zr.File {
			if !strings.EqualFold(path.Ext(f.Name), ".xml") {
				continue
			}
			if len(out) == maxReports {
				return nil, fmt.Errorf("zip: more than %d reports", maxReports)
			}
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("zip: %w", err)
			}
			// Entries can overlap, so each is measured against the whole file and all share one limit.
			b, err := inflate(rc, len(data), limit)
			rc.Close()
			if err != nil {
				return nil, err
			}
			limit -= len(b)
			out = append(out, b)
		}
		return out, nil
	}
	if b := bytes.TrimLeft(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), " \t\r\n"); bytes.HasPrefix(b, []byte("<")) {
		return [][]byte{b}, nil
	}
	return nil, ErrNoReport
}

// inflate reads at most limit bytes, and stops early when they are far more than what they came from.
func inflate(r io.Reader, packed, limit int) ([]byte, error) {
	if most := max(ratioFrom, packed*maxRatio); most < limit {
		limit = most
	}
	b, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("unpacking: %w", err)
	}
	if len(b) > limit {
		return nil, errTooLarge
	}
	return b, nil
}

type xmlMeta struct {
	Org   string `xml:"org_name"`
	ID    string `xml:"report_id"`
	Range struct {
		Begin string `xml:"begin"`
		End   string `xml:"end"`
	} `xml:"date_range"`
}

type xmlPolicy struct {
	Domain string `xml:"domain"`
	P      string `xml:"p"`
	SP     string `xml:"sp"`
	Pct    string `xml:"pct"`
}

type xmlRecord struct {
	Row struct {
		IP    string `xml:"source_ip"`
		Count string `xml:"count"`
		Eval  struct {
			Disposition string `xml:"disposition"`
			DKIM        string `xml:"dkim"`
			SPF         string `xml:"spf"`
		} `xml:"policy_evaluated"`
	} `xml:"row"`
}

func parseXML(b []byte) (*Report, error) {
	dec := xml.NewDecoder(bytes.NewReader(b))
	// What is read are addresses, numbers and ASCII words; a name in another encoding is cleaned before it is stored.
	dec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	var (
		meta    xmlMeta
		policy  xmlPolicy
		root    bool
		records int
		merged  = map[Source]int64{} // by everything but the count
		order   []Source
	)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("not valid XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			return nil, errors.New("not a report: it has a document type declaration") // entities are declared there
		case xml.StartElement:
			if !root {
				if t.Name.Local != "feedback" {
					return nil, ErrNoReport
				}
				root = true
				continue
			}
			switch t.Name.Local {
			case "report_metadata":
				err = dec.DecodeElement(&meta, &t)
			case "policy_published":
				err = dec.DecodeElement(&policy, &t)
			case "record":
				if records++; records > maxRecords {
					return nil, errTooLarge
				}
				var rec xmlRecord
				if err = dec.DecodeElement(&rec, &t); err != nil {
					break
				}
				a, aerr := netip.ParseAddr(strings.TrimSpace(rec.Row.IP))
				n, nerr := strconv.ParseInt(strings.TrimSpace(rec.Row.Count), 10, 64)
				if aerr != nil || nerr != nil || n <= 0 {
					continue
				}
				key := Source{Address: a.Unmap().WithZone("").String(), SPF: word(rec.Row.Eval.SPF) == "pass", DKIM: word(rec.Row.Eval.DKIM) == "pass",
					Disposition: oneOf(rec.Row.Eval.Disposition, "none", "quarantine", "reject")}
				if _, ok := merged[key]; !ok {
					order = append(order, key)
				}
				merged[key] = min(merged[key]+min(n, maxCount), maxCount)
			default:
				err = dec.Skip()
			}
			if err != nil {
				return nil, fmt.Errorf("not valid XML: %w", err)
			}
		}
	}
	if !root {
		return nil, ErrNoReport
	}
	domain, err := scantarget.Domain(policy.Domain)
	if err != nil {
		return nil, errors.New("the report names no valid domain")
	}
	begin, err1 := strconv.ParseInt(strings.TrimSpace(meta.Range.Begin), 10, 64)
	end, err2 := strconv.ParseInt(strings.TrimSpace(meta.Range.End), 10, 64)
	// A report covers a day. One that covers months would count old mail as if it were new.
	if err1 != nil || err2 != nil || begin <= 0 || end < begin || end-begin > 8*24*3600 {
		return nil, errors.New("the report has no valid time range")
	}
	r := &Report{Reporter: strings.TrimSpace(meta.Org), ID: strings.TrimSpace(meta.ID), Begin: time.Unix(begin, 0).UTC(), End: time.Unix(end, 0).UTC(), Domain: domain,
		Policy: oneOf(policy.P, "none", "quarantine", "reject"), SubPolicy: oneOf(policy.SP, "none", "quarantine", "reject"), Percent: 100}
	if r.Reporter == "" || r.ID == "" {
		return nil, errors.New("the report has no reporter or no id")
	}
	if n, err := strconv.Atoi(strings.TrimSpace(policy.Pct)); err == nil && n >= 0 && n <= 100 {
		r.Percent = n
	}
	for _, s := range order {
		s.Count = merged[s]
		r.Sources = append(r.Sources, s)
	}
	return r, nil
}

func word(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func oneOf(s string, allowed ...string) string {
	s = word(s)
	for _, a := range allowed {
		if s == a {
			return a
		}
	}
	return ""
}

// ParseMail reads the reports an e-mail carries: as attachments, or as its whole body. ErrNoReport when it is some other e-mail.
func ParseMail(raw []byte) ([]*Report, error) {
	if len(raw) > MaxFile {
		return nil, errTooLarge
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, ErrNoReport
	}
	w := &mailWalk{limit: maxXML}
	w.part(map[string][]string(msg.Header), msg.Body, 0)
	if len(w.out) == 0 {
		if w.err != nil {
			return nil, w.err
		}
		return nil, ErrNoReport
	}
	return w.out, nil
}

type mailWalk struct {
	out   []*Report
	err   error // why an attachment that looked like a report was not one
	parts int
	limit int
}

func header(h map[string][]string, k string) string {
	if v := h[k]; len(v) > 0 {
		return v[0]
	}
	return ""
}

func (w *mailWalk) part(h map[string][]string, body io.Reader, depth int) {
	if w.parts++; w.parts > maxParts || len(w.out) >= maxReports {
		return
	}
	ct, params, _ := mime.ParseMediaType(header(h, "Content-Type"))
	if strings.HasPrefix(ct, "multipart/") {
		if depth >= maxDepth || params["boundary"] == "" {
			return
		}
		mr := multipart.NewReader(body, params["boundary"])
		for w.parts <= maxParts {
			p, err := mr.NextRawPart() // raw: the encoding is undone below, for every part alike
			if err != nil {
				return
			}
			w.part(map[string][]string(p.Header), p, depth+1)
		}
		return
	}
	if strings.HasPrefix(ct, "text/") && ct != "text/xml" { // what the e-mail says to people
		return
	}
	switch strings.ToLower(strings.TrimSpace(header(h, "Content-Transfer-Encoding"))) {
	case "base64":
		body = base64.NewDecoder(base64.StdEncoding, &noSpace{r: body})
	case "quoted-printable":
		body = quotedprintable.NewReader(body)
	}
	data, err := io.ReadAll(body) // smaller than the e-mail, which has a limit
	if err != nil {
		w.err = fmt.Errorf("an attachment cannot be read: %w", err)
		return
	}
	docs, err := unpack(data, w.limit)
	if err != nil {
		if !errors.Is(err, ErrNoReport) {
			w.err = err
		}
		return
	}
	for _, d := range docs {
		w.limit -= len(d)
		r, err := parseXML(d)
		if err != nil {
			if !errors.Is(err, ErrNoReport) {
				w.err = err
			}
			continue
		}
		if len(w.out) < maxReports {
			w.out = append(w.out, r)
		}
	}
}

// noSpace leaves out the white space of a base64 body: some senders indent it, which encoding/base64 refuses.
type noSpace struct{ r io.Reader }

func (s *noSpace) Read(p []byte) (int, error) {
	for {
		n, err := s.r.Read(p)
		j := 0
		for _, c := range p[:n] {
			if c != '\r' && c != '\n' && c != ' ' && c != '\t' {
				p[j] = c
				j++
			}
		}
		if j > 0 || err != nil || len(p) == 0 {
			return j, err
		}
	}
}
