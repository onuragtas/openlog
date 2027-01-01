package firewall

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

// Guard says whether openlog may connect to an address. It is asked after the name was resolved, for every connection.
type Guard func(addr netip.Addr, port uint16) error

// ErrCA says that a certificate cannot be used.
var ErrCA = errors.New("the CA certificate is not a PEM certificate")

// CertPool reads a CA certificate; "" = the system's.
func CertPool(pem string) (*x509.CertPool, error) {
	if strings.TrimSpace(pem) == "" {
		return nil, nil
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(pem)) {
		return nil, ErrCA
	}
	return pool, nil
}

// newHTTPClient has no proxy, which would connect in our place, and follows no redirect: the key is for the address an administrator entered.
func newHTTPClient(roots *x509.CertPool, guard Guard) *http.Client {
	d := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if guard == nil {
			return errors.New("no outbound guard")
		}
		return guard(ap.Addr().Unmap(), ap.Port())
	}}
	return &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 10 * time.Second, DisableKeepAlives: true, MaxResponseHeaderBytes: 64 << 10,
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots}}}
}

const maxAnswer = 8 << 20

// roundTrip sends one JSON request and returns status and body. secret never stands in an error.
func roundTrip(ctx context.Context, c *http.Client, method, url string, header http.Header, body any, secret string) (int, []byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return 0, nil, err
	}
	for k, v := range header {
		req.Header[k] = v
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "openlog")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.Do(req)
	if err != nil {
		return 0, nil, scrub(err, secret)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	if err == nil && len(b) > maxAnswer {
		err = errors.New("the answer is too large")
	}
	return res.StatusCode, b, err
}

func scrub(err error, secret string) error {
	if secret == "" || !strings.Contains(err.Error(), secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), secret, "***"))
}

// statusError explains a refused call; what the other side wrote is cut, because it is shown to people.
func statusError(who string, status int, msg, secret string) error {
	hint := ""
	switch status {
	case http.StatusUnauthorized:
		hint = " (the key is not accepted)"
	case http.StatusForbidden:
		hint = " (the key may not do this)"
	case http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		hint = " (a redirect is not followed: enter the final address)"
	}
	if msg = strings.TrimSpace(msg); len(msg) > 200 {
		msg = strings.ToValidUTF8(msg[:200], "")
	}
	if msg != "" {
		msg = ": " + msg
	}
	return scrub(fmt.Errorf("%s answered HTTP %d%s%s", who, status, hint, msg), secret)
}

// wait sleeps unless the context ends first.
func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
