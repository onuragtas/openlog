// Package dmarctest is a small IMAP server for tests. It refuses every command that could change a mailbox.
package dmarctest

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Server serves one folder.
type Server struct {
	Host, User, Password string

	mu       sync.Mutex
	validity uint32
	mails    map[uint32]string
	next     uint32
	commands []string
	hang     bool
	addr     string
	cert     tls.Certificate
	roots    *x509.CertPool
}

// New starts a server with an empty folder INBOX.
func New(t testing.TB) *Server {
	// httptest has a certificate for example.com and its own authority.
	ts := httptest.NewTLSServer(nil)
	roots := x509.NewCertPool()
	roots.AddCert(ts.Certificate())
	s := &Server{Host: "example.com", User: "dmarc@example.com", Password: "p\"ä\\1", validity: 7, mails: map[uint32]string{}, next: 1, cert: ts.TLS.Certificates[0], roots: roots}
	ts.Close()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.addr = l.Addr().String()
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

// Dial goes to this server whatever the address is.
func (s *Server) Dial(ctx context.Context, network, _ string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, network, s.addr)
}

// TLS trusts the server.
func (s *Server) TLS() *tls.Config { return &tls.Config{RootCAs: s.roots} }

// Add puts an e-mail into the folder.
func (s *Server) Add(mails ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range mails {
		s.mails[s.next] = m
		s.next++
	}
}

// Recreate makes the folder anew: same e-mails, numbers from 1, another validity.
func (s *Server) Recreate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, n := s.mails, s.next
	s.mails, s.next, s.validity = map[uint32]string{}, 1, s.validity+1
	for i := uint32(1); i < n; i++ {
		s.mails[s.next] = old[i]
		s.next++
	}
}

// Hang makes the server stop answering after the sign-in.
func (s *Server) Hang() { s.mu.Lock(); s.hang = true; s.mu.Unlock() }

// Commands returns the commands that came, without their arguments, and forgets them.
func (s *Server) Commands() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.commands
	s.commands = nil
	return out
}

var (
	literal = regexp.MustCompile(`\{(\d+)\}$`)
	quoted  = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"|\x00([^\x00]*)\x00`)
)

func (s *Server) serve(raw net.Conn) {
	defer raw.Close()
	c := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{s.cert}})
	r := bufio.NewReader(c)
	fmt.Fprint(c, "* OK ready\r\n")
	for {
		line := ""
		for {
			l, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line += strings.TrimRight(l, "\r\n")
			m := literal.FindStringSubmatch(line)
			if m == nil {
				break
			}
			n, _ := strconv.Atoi(m[1])
			fmt.Fprint(c, "+ go on\r\n")
			b := make([]byte, n)
			if _, err := io.ReadFull(r, b); err != nil {
				return
			}
			line = strings.TrimSuffix(line, m[0]) + "\x00" + string(b) + "\x00"
		}
		tag, rest, _ := strings.Cut(line, " ")
		verb, arg, _ := strings.Cut(rest, " ")
		if verb == "UID" {
			v, a, _ := strings.Cut(arg, " ")
			verb, arg = "UID "+v, a
		}
		s.mu.Lock()
		s.commands = append(s.commands, verb)
		hang := s.hang && verb != "LOGIN"
		s.mu.Unlock()
		if hang {
			_, _ = r.ReadByte()
			return
		}
		var args []string
		for _, m := range quoted.FindAllStringSubmatch(arg, -1) {
			args = append(args, strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(m[1])+m[2])
		}
		s.mu.Lock()
		out := s.answer(tag, verb, arg, args)
		s.mu.Unlock()
		if _, err := io.WriteString(c, out); err != nil || verb == "LOGOUT" {
			return
		}
	}
}

func (s *Server) answer(tag, verb, arg string, args []string) string {
	switch verb {
	case "LOGIN":
		if len(args) != 2 || args[0] != s.User || args[1] != s.Password {
			return tag + " NO wrong: " + arg + "\r\n" // some servers repeat what they got
		}
		return tag + " OK\r\n"
	case "EXAMINE":
		if len(args) != 1 || args[0] != "INBOX" {
			return tag + " NO no such folder\r\n"
		}
		return fmt.Sprintf("* %d EXISTS\r\n* OK [UIDVALIDITY %d] valid\r\n%s OK [READ-ONLY]\r\n", len(s.mails), s.validity, tag)
	case "UID SEARCH":
		var from uint32
		_, _ = fmt.Sscanf(arg, "UID %d:*", &from)
		out := "* SEARCH"
		for uid := uint32(1); uid < s.next; uid++ {
			if s.mails[uid] != "" && (uid >= from || uid == s.next-1) { // "n:*" always names the last one
				out += fmt.Sprintf(" %d", uid)
			}
		}
		return out + "\r\n" + tag + " OK\r\n"
	case "UID FETCH":
		var uid uint32
		_, _ = fmt.Sscanf(arg, "%d ", &uid)
		m := s.mails[uid]
		if strings.Contains(arg, "BODY.PEEK[]") {
			return fmt.Sprintf("* 1 FETCH (UID %d BODY[] {%d}\r\n%s)\r\n%s OK\r\n", uid, len(m), m, tag)
		}
		return fmt.Sprintf("* 1 FETCH (UID %d RFC822.SIZE %d)\r\n%s OK\r\n", uid, len(m), tag)
	case "LOGOUT":
		return "* BYE\r\n" + tag + " OK\r\n"
	}
	return tag + " BAD not allowed here\r\n"
}
