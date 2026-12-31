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
	"syscall"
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
	return &Prover{resolver: resolver, client: &http.Client{Timeout: 10 * time.Second, Transport: PublicTransport(),
		// A redirect would let one page answer for another.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// PublicTransport connects to public addresses only. The address is checked after the name was resolved, right before the connection,
// so a name cannot answer differently to the check and to the connection.
func PublicTransport() *http.Transport {
	d := &net.Dialer{Timeout: 5 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		_, err = CheckPublicAddr(ap.Addr())
		return err
	}}
	return &http.Transport{Proxy: nil, DialContext: d.DialContext, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 5 * time.Second, DisableKeepAlives: true,
		MaxResponseHeaderBytes: 64 << 10, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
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
