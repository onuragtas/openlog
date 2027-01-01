package scanner

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// Proxy is the way out for programs that resolve names and follow redirects themselves. It listens on the loopback interface for the
// time of one scan and connects only where its rule allows, to an address it resolved or was given, whatever the program asks for.
type Proxy struct {
	dial     func(ctx context.Context, address string) (net.Conn, error)
	srv      *http.Server
	url      string
	ok, fail atomic.Int64
	refused  atomic.Int64

	mu    sync.Mutex
	conns map[net.Conn]struct{}
}

var errRefused = errors.New("not a target of this scan")

// PinnedDial connects to one name only, and to the addresses that were checked for it, on any port.
func PinnedDial(name string, addrs []netip.Addr) func(ctx context.Context, address string) (net.Conn, error) {
	d := &net.Dialer{Timeout: 10 * time.Second}
	return func(ctx context.Context, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || !strings.EqualFold(strings.TrimSuffix(host, "."), name) {
			return nil, errRefused
		}
		err = errRefused // no address at all
		for _, a := range addrs {
			var c net.Conn
			if c, err = d.DialContext(ctx, "tcp", net.JoinHostPort(a.String(), port)); err == nil {
				return c, nil
			}
		}
		return nil, err
	}
}

// RegistryDial connects to an image registry and to whatever public server the registry sends the client to for a token or a layer. Only
// the registry itself may have a private address.
func RegistryDial(registry string, resolver scantarget.Resolver) func(ctx context.Context, address string) (net.Conn, error) {
	own := scantarget.DialChecked(resolver, scantarget.CheckRegistryAddr)
	other := scantarget.DialChecked(resolver, scantarget.CheckPublicAddr)
	name, _, _ := strings.Cut(registry, ":")
	return func(ctx context.Context, address string) (net.Conn, error) {
		if host, _, err := net.SplitHostPort(address); err == nil && strings.EqualFold(host, name) {
			return own(ctx, "tcp", address)
		}
		return other(ctx, "tcp", address)
	}
}

// StartProxy listens until Close.
func StartProxy(dial func(ctx context.Context, address string) (net.Conn, error)) (*Proxy, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	p := &Proxy{dial: dial, url: "http://" + ln.Addr().String(), conns: map[net.Conn]struct{}{}}
	forward := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) { r.Out.URL, r.Out.Host = r.In.URL, r.In.Host },
		Transport: &http.Transport{DisableKeepAlives: true, DisableCompression: true, ResponseHeaderTimeout: 30 * time.Second, MaxResponseHeaderBytes: 1 << 20,
			DialContext: func(ctx context.Context, _, address string) (net.Conn, error) { return p.connect(ctx, address) }},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) { w.WriteHeader(refusal(err)) },
		ErrorLog:     quietHTTP,
	}
	p.srv = &http.Server{ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, ErrorLog: quietHTTP, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodConnect:
			p.tunnel(w, r)
		case r.URL.IsAbs() && r.URL.Scheme == "http":
			forward.ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	})}
	go func() { _ = p.srv.Serve(ln) }()
	return p, nil
}

func refusal(err error) int {
	if errors.Is(err, errRefused) || errors.Is(err, scantarget.ErrAddress) {
		return http.StatusForbidden
	}
	return http.StatusBadGateway
}

// URL is the proxy's address.
func (p *Proxy) URL() string { return p.url }

// Client is an HTTP client under the same rule, without the detour. It does not check certificates: whether a target has a good one is a
// finding and no reason not to look at it, and nothing secret is sent.
func (p *Proxy) Client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // see above
		DialContext: func(ctx context.Context, _, address string) (net.Conn, error) { return p.connect(ctx, address) }},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (p *Proxy) connect(ctx context.Context, address string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	c, err := p.dial(ctx, address)
	switch {
	case err == nil:
		p.ok.Add(1)
	case refusal(err) == http.StatusForbidden:
		p.refused.Add(1)
	case ctx.Err() == nil || errors.Is(ctx.Err(), context.DeadlineExceeded):
		p.fail.Add(1)
	}
	return c, err
}

func (p *Proxy) tunnel(w http.ResponseWriter, r *http.Request) {
	out, err := p.connect(r.Context(), r.Host)
	if err != nil {
		w.WriteHeader(refusal(err))
		return
	}
	in, buf, err := http.NewResponseController(w).Hijack()
	if err != nil {
		out.Close()
		return
	}
	defer p.track(in, out)()
	// The length has no place in this answer. Without it, Nuclei's client for raw requests waits for a body until the target gives up, and
	// reports that it found nothing.
	if _, err := io.WriteString(in, "HTTP/1.1 200 Connection established\r\nContent-Length: 0\r\n\r\n"); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	pipe := func(dst net.Conn, src io.Reader) {
		_, _ = io.Copy(dst, src)
		if t, ok := dst.(*net.TCPConn); ok {
			_ = t.CloseWrite()
		}
		done <- struct{}{}
	}
	go pipe(out, buf)
	go pipe(in, out)
	<-done
	select { // the other direction may still have something to say, not for ever
	case <-done:
	case <-time.After(30 * time.Second):
	}
}

// track remembers connections that the server no longer knows about, so that Close ends them.
func (p *Proxy) track(conns ...net.Conn) func() {
	p.mu.Lock()
	defer p.mu.Unlock()
	closed := p.conns == nil
	for _, c := range conns {
		if closed {
			c.Close()
		} else {
			p.conns[c] = struct{}{}
		}
	}
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		for _, c := range conns {
			c.Close()
			delete(p.conns, c)
		}
	}
}

// Unreachable describes a target that stopped answering during a scan, "" when it did not: a scan against a machine that is down finds
// nothing, which is not the same as nothing being wrong.
func (p *Proxy) Unreachable() string {
	ok, fail := p.ok.Load(), p.fail.Load()
	if ok == 0 || fail > ok/10+20 {
		return fmt.Sprintf("the target stopped answering: %d of %d connections failed", fail, ok+fail)
	}
	return ""
}

// Close ends the proxy and every connection through it.
func (p *Proxy) Close() {
	_ = p.srv.Close()
	p.mu.Lock()
	defer p.mu.Unlock()
	for c := range p.conns {
		c.Close()
	}
	p.conns = nil
}
