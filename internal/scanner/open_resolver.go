package scanner

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"sync"
	"syscall"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

const ruleOpenResolver = "domain.open-resolver"

// openResolver asks each address of the domain for a name that is not its own (D-194). All of them are public: a DNS server on a private address that
// answers everybody there does its job, so hosts and networks are not asked.
func (s *domainScan) openResolver(ctx context.Context) {
	addrs, err := s.d.addrs(ctx, s.name)
	if err != nil {
		s.notJudged = append(s.notJudged, ruleOpenResolver)
		return
	}
	question := "example.com"
	if inside(s.name, question) {
		question = "iana.org"
	}
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		asked  = len(addrs) == 0
		answer = make([]string, len(addrs))
	)
	for i, a := range addrs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.d.recurse(ctx, a, question)
			mu.Lock()
			defer mu.Unlock()
			answer[i] = got
			asked = asked || !cannotSend(err)
		}()
	}
	wg.Wait()
	if !asked || ctx.Err() != nil {
		s.notJudged = append(s.notJudged, ruleOpenResolver)
	}
	f := security.ResultsFinding{RuleID: ruleOpenResolver, Severity: security.SeverityHigh, Item: "53/udp", Title: "The DNS server at " + s.name + " answers everybody's questions",
		Description: "It looks up names of other domains for anybody on the internet. Attackers use such servers to flood others: a small question with a forged sender brings a large answer to the victim. They can also fill its cache with wrong answers.",
		Remediation: "Answer recursive questions from your own networks only (allow-recursion in BIND, access-control in Unbound), or close port 53 to the internet. A server that is responsible for your own domains needs no recursion. When every domain has this finding, something between the scanner and the internet answers DNS questions in their place."}
	for i, got := range answer {
		if got != "" && len(f.Evidence) < security.MaxEvidence {
			f.Evidence = append(f.Evidence, security.ResultsEvidence{Text: addrs[i].String() + " answered a question for " + question + " with " + got})
		}
	}
	if len(f.Evidence) > 0 {
		s.list = append(s.list, f)
	}
}

// cannotSend reports an error that says something about the scanner's own machine, such as one without IPv6, and nothing about the other.
func cannotSend(err error) bool {
	for _, e := range []error{syscall.ENETUNREACH, syscall.EADDRNOTAVAIL, syscall.EACCES, syscall.EPERM, syscall.EMFILE, syscall.ENFILE, syscall.EAFNOSUPPORT} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// recurse asks one address and returns the public address it gave for the name, "" when it gave none. Silence is the usual answer and is asked about twice.
func (d *Domain) recurse(ctx context.Context, a netip.Addr, name string) (string, error) {
	in, err := askDNS(ctx, netip.AddrPortFrom(a, d.dnsPort).String(), name, dnsmessage.TypeA)
	if errors.Is(err, os.ErrDeadlineExceeded) && ctx.Err() == nil {
		in, err = askDNS(ctx, netip.AddrPortFrom(a, d.dnsPort).String(), name, dnsmessage.TypeA)
	}
	if err != nil || !in.RecursionAvailable || in.RCode != dnsmessage.RCodeSuccess {
		return "", err
	}
	for _, r := range in.Answers {
		if x, ok := r.Body.(*dnsmessage.AResource); ok {
			if got, err := scantarget.CheckPublicAddr(netip.AddrFrom4(x.A)); err == nil {
				return got.String(), nil
			}
		}
	}
	return "", nil
}
