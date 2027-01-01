package dmarc_test

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/dmarc"
	"github.com/onuragtas/openlog/internal/dmarc/dmarctest"
)

func box(s *dmarctest.Server) dmarc.Mailbox {
	return dmarc.Mailbox{Host: s.Host, User: s.User, Password: s.Password, Folder: "INBOX", Dial: s.Dial, TLS: s.TLS()}
}

func read(t *testing.T, m dmarc.Mailbox, from dmarc.Position, limit int) ([]string, dmarc.Position, bool) {
	t.Helper()
	var got []string
	pos, more, err := m.Read(t.Context(), from, limit, func(raw []byte) error { got = append(got, string(raw)); return nil })
	if err != nil {
		t.Fatal(err)
	}
	return got, pos, more
}

func TestMailboxIsReadOnceAndNotChanged(t *testing.T) {
	s := dmarctest.New(t)
	m := box(s)
	got, pos, more := read(t, m, dmarc.Position{}, 10)
	if len(got) != 0 || pos.Validity != 7 || more {
		t.Fatal(got, pos, more)
	}
	s.Add("one {3}\r\nthree", "two", "three")
	got, pos, more = read(t, m, pos, 2)
	if !slices.Equal(got, []string{"one {3}\r\nthree", "two"}) || pos.UID != 2 || !more {
		t.Fatal(got, pos, more)
	}
	if got, pos, more = read(t, m, pos, 2); !slices.Equal(got, []string{"three"}) || pos.UID != 3 || more {
		t.Fatal(got, pos, more)
	}
	if got, pos, _ = read(t, m, pos, 2); len(got) != 0 || pos.UID != 3 { // the server names the last one again
		t.Fatal(got, pos)
	}
	// The folder is made anew, and its numbers mean other e-mails now.
	s.Recreate()
	if got, pos, _ = read(t, m, pos, 10); len(got) != 3 || pos != (dmarc.Position{Validity: 8, UID: 3}) {
		t.Fatal(got, pos)
	}
	for _, c := range s.Commands() {
		if !slices.Contains([]string{"LOGIN", "EXAMINE", "UID SEARCH", "UID FETCH", "LOGOUT"}, c) {
			t.Errorf("%s was sent", c)
		}
	}
	// What could not be handled is read again.
	s.Add("four", "five")
	broken := errors.New("database is down")
	pos, _, err := m.Read(t.Context(), pos, 10, func(raw []byte) error {
		if string(raw) == "five" {
			return broken
		}
		return nil
	})
	if !errors.Is(err, broken) || pos.UID != 4 {
		t.Fatal(pos, err)
	}
}

func TestMailboxErrorsDoNotTellThePassword(t *testing.T) {
	s := dmarctest.New(t)
	fail := func(m dmarc.Mailbox) error {
		t.Helper()
		_, _, err := m.Read(t.Context(), dmarc.Position{}, 1, func([]byte) error { return nil })
		if err == nil {
			t.Fatal("no error")
		}
		if strings.Contains(err.Error(), "secret-pw") {
			t.Errorf("the password is in %q", err)
		}
		return err
	}
	m := box(s)
	m.Password = "secret-pw"
	if err := fail(m); !errors.Is(err, dmarc.ErrLogin) {
		t.Error(err)
	}
	m = box(s)
	m.Folder = "Reports"
	if err := fail(m); !errors.Is(err, dmarc.ErrFolder) {
		t.Error(err)
	}
	m = box(s)
	m.Password = "x\r\na1 DELETE INBOX"
	s.Commands()
	fail(m)
	if c := s.Commands(); len(c) != 0 {
		t.Errorf("%q was sent", c)
	}
	// A certificate that nobody trusts, or of another name, gets no password.
	m = box(s)
	m.TLS = nil
	fail(m)
	m = box(s)
	m.Host = "mail.example.org"
	fail(m)
	if c := s.Commands(); slices.Contains(c, "LOGIN") {
		t.Error("the password was sent to a server that is not the right one")
	}
}

func TestMailboxOnlyPort993(t *testing.T) {
	var to string
	m := dmarc.Mailbox{Host: "mail.example.com", User: "u", Password: "p", Folder: "INBOX", Dial: func(_ context.Context, _, a string) (net.Conn, error) { to = a; return nil, errors.New("no") }}
	if _, _, err := m.Read(t.Context(), dmarc.Position{}, 1, nil); err == nil || to != "mail.example.com:993" {
		t.Fatal(to, err)
	}
}

func TestMailboxServerThatHangs(t *testing.T) {
	s := dmarctest.New(t)
	s.Hang()
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, _, err := box(s).Read(ctx, dmarc.Position{}, 1, func([]byte) error { return nil }); err == nil || time.Since(start) > 5*time.Second {
		t.Fatal(err, time.Since(start))
	}
}

// Against a real server: OPENLOG_TEST_IMAP=host:port,user,password, with a certificate that nobody has to trust here.
func TestRealServer(t *testing.T) {
	v := strings.Split(os.Getenv("OPENLOG_TEST_IMAP"), ",")
	if len(v) != 3 {
		t.Skip("OPENLOG_TEST_IMAP is not set")
	}
	m := dmarc.Mailbox{Host: "mail.example.com", User: v[1], Password: v[2], Folder: "INBOX", TLS: &tls.Config{InsecureSkipVerify: true},
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, v[0])
		}}
	n := 0
	pos, more, err := m.Read(t.Context(), dmarc.Position{}, 100, func(raw []byte) error {
		r, err := dmarc.ParseMail(raw)
		if err == nil {
			n += len(r)
		}
		return nil
	})
	fmt.Println("position", pos, "more", more, "reports", n)
	if err != nil || n == 0 {
		t.Fatal(err)
	}
	m.Password = "wrong"
	if _, _, err := m.Read(t.Context(), dmarc.Position{}, 1, func([]byte) error { return nil }); !errors.Is(err, dmarc.ErrLogin) {
		t.Fatal(err)
	}
}
