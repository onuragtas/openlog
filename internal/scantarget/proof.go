package scantarget

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// Where the proof of a domain is looked for. The prefix is not the one of single sign-on: a record that says "these are our people's
// addresses" must not also say "scan us".
const (
	ProofRecordPrefix = "_openlog-scan."
	ProofValuePrefix  = "openlog-scan="
	ProofPath         = "/.well-known/openlog-scan.txt"
)

// Methods of proof.
const (
	ProofDNS  = "dns"
	ProofHTTP = "http"
)

// ErrNoProof means that the places were looked at and the token was in none of them. Any other error of Prove means that they could not
// be looked at, which says nothing.
var ErrNoProof = errors.New("the token was found neither in DNS nor at the web address")

// Resolver is what this package needs of net.Resolver.
type Resolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// Prover checks that whoever adds a domain controls it, and what it resolves to.
type Prover struct {
	resolver Resolver
	client   *http.Client
}

// NewProver creates a prover; resolver nil = the system's.
func NewProver(resolver Resolver) *Prover {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	return &Prover{resolver: resolver, client: &http.Client{Timeout: 10 * time.Second, Transport: PublicTransport(resolver),
		// A redirect would let one page answer for another.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// PublicTransport connects to public addresses only.
func PublicTransport(resolver Resolver) *http.Transport {
	return &http.Transport{Proxy: nil, DialContext: DialChecked(resolver, CheckPublicAddr), TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 5 * time.Second,
		DisableKeepAlives: true, MaxResponseHeaderBytes: 64 << 10, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
}

// DialChecked connects to addresses that check accepts. The name is resolved here and the connection goes to the address that was
// checked, so a name cannot answer differently to the check and to the connection.
func DialChecked(resolver Resolver, check func(netip.Addr) (netip.Addr, error)) func(ctx context.Context, network, address string) (net.Conn, error) {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	d := &net.Dialer{Timeout: 5 * time.Second}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		var addrs []netip.Addr
		if a, err := netip.ParseAddr(host); err == nil {
			addrs = []netip.Addr{a}
		} else if addrs, err = resolver.LookupNetIP(ctx, "ip", strings.TrimSuffix(host, ".")+"."); err != nil {
			return nil, err
		}
		if addrs, err = CheckAll(addrs, check); err != nil {
			return nil, err
		}
		for _, a := range addrs {
			var c net.Conn
			if c, err = d.DialContext(ctx, network, net.JoinHostPort(a.String(), port)); err == nil {
				return c, nil
			}
		}
		return nil, err
	}
}

func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// Prove looks for the token and returns where it was found.
func (p *Prover) Prove(ctx context.Context, domain, token string) (string, error) {
	if len(token) < 32 {
		return "", errors.New("the target has no token")
	}
	want := ProofValuePrefix + token
	records, derr := p.resolver.LookupTXT(ctx, ProofRecordPrefix+domain+".")
	for _, r := range records {
		if equal(strings.TrimSpace(r), want) {
			return ProofDNS, nil
		}
	}
	var dnsErr *net.DNSError
	if errors.As(derr, &dnsErr) && dnsErr.IsNotFound {
		derr = nil
	}
	for _, scheme := range []string{"https", "http"} {
		if p.page(ctx, scheme+"://"+domain+ProofPath, want) {
			return ProofHTTP, nil
		}
	}
	if derr != nil {
		return "", fmt.Errorf("cannot look up %s%s: %w", ProofRecordPrefix, domain, derr)
	}
	return "", ErrNoProof
}

func (p *Prover) page(ctx context.Context, url, want string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "openlog-scanner")
	res, err := p.client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1024))
	return err == nil && res.StatusCode == http.StatusOK && equal(strings.TrimSpace(string(body)), want)
}

// Resolve returns the addresses of a domain, all of them public.
func (p *Prover) Resolve(ctx context.Context, domain string) ([]netip.Addr, error) {
	return ResolvePublic(ctx, p.resolver, domain)
}

// ResolvePublic resolves a name and refuses it unless every address is public.
func ResolvePublic(ctx context.Context, r Resolver, domain string) ([]netip.Addr, error) {
	addrs, err := r.LookupNetIP(ctx, "ip", domain+".")
	if err != nil {
		return nil, fmt.Errorf("cannot resolve %s: %w", domain, err)
	}
	return CheckAll(addrs, CheckPublicAddr)
}
