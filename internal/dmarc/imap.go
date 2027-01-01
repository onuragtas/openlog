package dmarc

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// IMAPPort is the only port that is used: IMAP inside TLS from the first byte. There is no STARTTLS and nothing unencrypted.
const IMAPPort = "993"

const (
	maxLine = 4 << 20 // the answer to a search in a folder with hundreds of thousands of e-mails is one line
	// maxFetched bounds the e-mails of one run together.
	maxFetched  = 64 << 20
	imapTimeout = 80 * time.Second
)

// Errors a person can do something about. None of them repeats what the server wrote where that could hold the password.
var (
	ErrLogin  = errors.New("the mail server refused the user name or the password")
	ErrFolder = errors.New("the folder does not exist or may not be read")
)

// Mailbox is a folder of an IMAP account. It is opened with EXAMINE, and e-mails are read with BODY.PEEK: nothing is marked, moved or deleted.
type Mailbox struct {
	Host, User, Password, Folder string
	// Dial connects to host:993 and applies the rules about which addresses may be reached.
	Dial func(ctx context.Context, network, address string) (net.Conn, error)
	TLS  *tls.Config // nil = the system's certificate authorities
}

// Position is how far a folder was read. UIDs only grow while the validity stays the same.
type Position struct{ Validity, UID uint32 }

// Read calls fn for up to limit e-mails after the position, oldest first, and returns the new position, which is right also when an error
// ends the run. more: there are others. raw is nil for an e-mail that is too large to be a report. An error of fn ends the run before the
// e-mail counts as read.
func (m Mailbox) Read(ctx context.Context, from Position, limit int, fn func(raw []byte) error) (pos Position, more bool, err error) {
	pos = from
	if strings.ContainsAny(m.User+m.Password+m.Folder, "\r\n\x00") {
		return pos, false, errors.New("the user name, password or folder has a line break")
	}
	ctx, cancel := context.WithTimeout(ctx, imapTimeout)
	defer cancel()
	raw, err := m.Dial(ctx, "tcp", net.JoinHostPort(m.Host, IMAPPort))
	if err != nil {
		return pos, false, fmt.Errorf("cannot connect to %s: %w", m.Host, err)
	}
	defer raw.Close()
	// Closing is what ends a read that waits when ctx is done.
	defer context.AfterFunc(ctx, func() { raw.Close() })()
	cfg := &tls.Config{}
	if m.TLS != nil {
		cfg = m.TLS.Clone()
	}
	cfg.ServerName, cfg.MinVersion = m.Host, tls.VersionTLS12
	tc := tls.Client(raw, cfg)
	if err := tc.HandshakeContext(ctx); err != nil {
		return pos, false, fmt.Errorf("no secure connection to %s: %w", m.Host, err)
	}
	c := &imapConn{w: tc, r: bufio.NewReaderSize(tc, 64<<10)}
	greet, err := c.read()
	if err != nil {
		return pos, false, err
	}
	if !strings.HasPrefix(strings.ToUpper(greet.text), "* OK") {
		return pos, false, fmt.Errorf("%s did not answer like a mail server", m.Host)
	}
	if _, err := c.cmd("LOGIN", m.User, m.Password); err != nil {
		if errors.Is(err, errRefused) {
			return pos, false, ErrLogin
		}
		return pos, false, err
	}
	defer func() { _, _ = c.cmd("LOGOUT") }()
	resp, err := c.cmd("EXAMINE", m.Folder)
	if err != nil {
		if errors.Is(err, errRefused) {
			return pos, false, ErrFolder
		}
		return pos, false, err
	}
	validity := uint32(0)
	for _, r := range resp {
		if s := uidValidity.FindStringSubmatch(r.text); s != nil {
			n, _ := strconv.ParseUint(s[1], 10, 32)
			validity = uint32(n)
		}
	}
	if validity == 0 {
		return pos, false, errors.New("the mail server gives its e-mails no lasting numbers (UIDVALIDITY)")
	}
	if validity != pos.Validity { // the folder was made anew: its numbers start again
		pos = Position{Validity: validity}
	}
	uids, err := c.search(pos.UID)
	if err != nil {
		return pos, false, err
	}
	total := 0
	for i, uid := range uids {
		if i == limit || total >= maxFetched {
			return pos, true, nil
		}
		body, err := c.fetch(uid)
		if err != nil {
			return pos, true, err
		}
		total += len(body)
		if err := fn(body); err != nil {
			return pos, true, err
		}
		pos.UID = uid
	}
	return pos, false, nil
}

var (
	uidValidity = regexp.MustCompile(`(?i)\[UIDVALIDITY (\d+)\]`)
	fetchUID    = regexp.MustCompile(`(?i)\bUID (\d+)`)
	fetchSize   = regexp.MustCompile(`(?i)\bRFC822\.SIZE (\d+)`)
	literalEnd  = regexp.MustCompile(`\{(\d+)\+?\}$`)
)

var errRefused = errors.New("the mail server refused the request")

type imapConn struct {
	w   io.Writer
	r   *bufio.Reader
	tag int
}

// search returns the UIDs after the given one, in order.
func (c *imapConn) search(after uint32) ([]uint32, error) {
	if after == 1<<32-1 {
		return nil, nil
	}
	resp, err := c.cmd(fmt.Sprintf("UID SEARCH UID %d:*", after+1))
	if err != nil {
		return nil, err
	}
	var out []uint32
	for _, r := range resp {
		f := strings.Fields(r.text)
		if len(f) < 2 || !strings.EqualFold(f[1], "SEARCH") {
			continue
		}
		for _, s := range f[2:] {
			// "n:*" also names the last e-mail when n is beyond it.
			if n, err := strconv.ParseUint(s, 10, 32); err == nil && uint32(n) > after {
				out = append(out, uint32(n))
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// fetch returns an e-mail, or nil when it is too large or gone.
func (c *imapConn) fetch(uid uint32) ([]byte, error) {
	resp, err := c.cmd(fmt.Sprintf("UID FETCH %d (UID RFC822.SIZE)", uid))
	if err != nil {
		return nil, err
	}
	size := -1
	for _, r := range resp {
		if s := fetchSize.FindStringSubmatch(r.text); s != nil {
			size, _ = strconv.Atoi(s[1])
		}
	}
	if size < 0 || size > MaxFile {
		return nil, nil
	}
	if resp, err = c.cmd(fmt.Sprintf("UID FETCH %d (UID BODY.PEEK[])", uid)); err != nil {
		return nil, err
	}
	for _, r := range resp {
		if s := fetchUID.FindStringSubmatch(r.text); s != nil && s[1] == strconv.FormatUint(uint64(uid), 10) && r.literal != nil {
			return r.literal, nil
		}
	}
	return nil, nil
}

// response is one answer, with {n} where a literal stood and the last literal beside it.
type response struct {
	text    string
	literal []byte
}

// cmd sends one command and returns the untagged answers.
func (c *imapConn) cmd(name string, args ...string) ([]response, error) {
	c.tag++
	tag := "a" + strconv.Itoa(c.tag)
	line := tag + " " + name
	for _, a := range args {
		if strings.IndexFunc(a, func(r rune) bool { return r < 0x20 || r > 0x7e }) < 0 {
			line += ` "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(a) + `"`
			continue
		}
		// Quotes hold ASCII only. Anything else is sent as a literal, which the server has to agree to first.
		if _, err := fmt.Fprintf(c.w, "%s {%d}\r\n", line, len(a)); err != nil {
			return nil, err
		}
		r, err := c.read()
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(r.text, "+") {
			return nil, errRefused
		}
		line = a
	}
	if _, err := io.WriteString(c.w, line+"\r\n"); err != nil {
		return nil, err
	}
	var out []response
	size := 0
	for {
		r, err := c.read()
		if err != nil {
			return nil, err
		}
		if rest, ok := strings.CutPrefix(r.text, tag+" "); ok {
			if status, _, _ := strings.Cut(rest, " "); !strings.EqualFold(status, "OK") {
				return nil, errRefused
			}
			return out, nil
		}
		if size += len(r.text) + len(r.literal); size > 2*MaxFile {
			return nil, errors.New("the mail server sent more than was asked for")
		}
		out = append(out, r)
	}
}

func (c *imapConn) read() (response, error) {
	var (
		out  response
		text strings.Builder
	)
	for {
		start := text.Len()
		for {
			part, err := c.r.ReadSlice('\n')
			if text.Len()+len(part) > maxLine {
				return out, errors.New("the mail server sent a line that is too long")
			}
			text.Write(part)
			if err == nil {
				break
			}
			if !errors.Is(err, bufio.ErrBufferFull) {
				return out, fmt.Errorf("the connection to the mail server ended: %w", err)
			}
		}
		line := strings.TrimRight(text.String(), "\r\n")
		s := literalEnd.FindStringSubmatch(line[min(start, len(line)):])
		if s == nil {
			out.text = line
			return out, nil
		}
		n, err := strconv.Atoi(s[1])
		if err != nil || n > MaxFile {
			return out, errors.New("the mail server sent more than was asked for")
		}
		out.literal = make([]byte, n)
		if _, err := io.ReadFull(c.r, out.literal); err != nil {
			return out, fmt.Errorf("the connection to the mail server ended: %w", err)
		}
	}
}
