package scanner

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/idna"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Names that people take for a domain, as phishing uses them (docs/contracts/scanner.md §4.3, D-187). They are made up here and looked up in the DNS, and
// nothing connects to them. openlog compares the answers with those of the day before.

const (
	maxSimilar = 400
	// similarPause keeps all lookups together at about 20 a second, which a resolver does not notice.
	similarPause   = 50 * time.Millisecond
	similarWorkers = 8
)

// Where such names are registered most, and what is added to them.
var (
	similarSuffixes = []string{"com", "net", "org", "co", "io", "app", "info", "biz", "xyz", "online", "site", "shop", "store", "top", "live", "me", "dev", "eu", "us", "com.tr"}
	similarWords    = []string{"login", "secure", "support", "account", "verify", "pay", "payment", "online", "mail", "help", "portal", "my", "app", "giris", "destek", "odeme", "hesap"}
)

// Letters that look like others: on a screen, in many fonts, or in another alphabet.
var (
	similarText    = [][2]string{{"o", "0"}, {"l", "1"}, {"i", "1"}, {"i", "l"}, {"l", "i"}, {"m", "rn"}, {"rn", "m"}, {"w", "vv"}, {"e", "3"}, {"a", "4"}, {"s", "5"}, {"g", "q"}, {"d", "cl"}, {"0", "o"}, {"1", "l"}}
	similarLetters = map[rune]string{'a': "аáä", 'c': "сç", 'e': "еé", 'g': "ğ", 'i': "іı", 'o': "оö", 'p': "р", 's': "ѕş", 'u': "ü", 'x': "х", 'y': "у", 'n': "ñ"}
	keyRows        = []string{"1234567890", "qwertyuiop", "asdfghjkl", "zxcvbnm"}
)

type similarName struct{ name, shown string }

// similarNames makes up at most maxSimilar names, those that deceive best first.
func similarNames(domain string) []similarName {
	label, suffix, ok := strings.Cut(domain, ".")
	if !ok || len(label) < 3 { // of a name with two letters, half the alphabet is similar
		return nil
	}
	var out []similarName
	seen := map[string]bool{domain: true}
	add := func(l, sfx, shown string) {
		name := l + "." + sfx
		if seen[name] || l == "" || l[0] == '-' || l[len(l)-1] == '-' || len(l) > 63 {
			return
		}
		seen[name] = true
		out = append(out, similarName{name, firstNonEmpty(shown, name)})
	}
	for _, x := range similarText {
		for i := 0; i+len(x[0]) <= len(label); i++ {
			if strings.HasPrefix(label[i:], x[0]) {
				add(label[:i]+x[1]+label[i+len(x[0]):], suffix, "")
			}
		}
	}
	for i, r := range label {
		for _, twin := range similarLetters[r] {
			shown := label[:i] + string(twin) + label[i+1:]
			if ascii, err := idna.ToASCII(shown); err == nil {
				add(ascii, suffix, shown+"."+suffix+" ("+ascii+"."+suffix+")")
			}
		}
	}
	for _, sfx := range similarSuffixes {
		add(label, sfx, "")
	}
	for _, w := range similarWords {
		add(label+"-"+w, suffix, "")
		add(w+"-"+label, suffix, "")
		add(label+w, suffix, "")
	}
	for i := range label { // a letter too few, twice, or in the wrong place
		add(label[:i]+label[i+1:], suffix, "")
		add(label[:i+1]+label[i:], suffix, "")
		if i+1 < len(label) {
			add(label[:i]+label[i+1:i+2]+label[i:i+1]+label[i+2:], suffix, "")
		}
	}
	for i := range label {
		for _, row := range keyRows {
			at := strings.IndexByte(row, label[i])
			for _, n := range []int{at - 1, at + 1} {
				if at >= 0 && n >= 0 && n < len(row) {
					add(label[:i]+row[n:n+1]+label[i+1:], suffix, "")
				}
			}
		}
	}
	for i := 1; i < len(label); i++ {
		add(label[:i]+"-"+label[i:], suffix, "")
	}
	return out[:min(len(out), maxSimilar)]
}

// sellers are name servers and mail servers of companies that hold names to sell them, and of registrars that give every new name a page and a mailbox.
var sellers = []string{"sedoparking.com", "parkingcrew.net", "bodis.com", "above.com", "dan.com", "afternic.com", "parklogic.com", "hugedomains.com", "cashparking.com",
	"namebrightdns.com", "registrar-servers.com", "uniregistrymarket.link", "parkdns.com", "domainparking.ru", "undeveloped.com"}

func sold(hosts []string) bool {
	return slices.ContainsFunc(hosts, func(h string) bool { return slices.ContainsFunc(sellers, func(s string) bool { return inside(h, s) }) })
}

// similar looks the made-up names up. One that could not be looked up is left out, so that it is not taken for free.
func (s *domainScan) similar(ctx context.Context) error {
	names := similarNames(s.name)
	if scantarget.OrganizationalDomain(s.name) != s.name || len(names) == 0 {
		return nil // what is below a domain is not for sale
	}
	pause := time.NewTicker(s.d.pause)
	defer pause.Stop()
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		facts []security.ScanFact
		work  = make(chan similarName)
	)
	for range similarWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range work {
				if f, ok := s.lookSimilar(ctx, n, pause.C); ok {
					mu.Lock()
					facts = append(facts, f)
					mu.Unlock()
				}
			}
		}()
	}
	for _, n := range names {
		if ctx.Err() != nil {
			break
		}
		work <- n
	}
	close(work)
	wg.Wait()
	if len(facts) < len(names)/2 {
		return fmt.Errorf("only %d of %d similar names could be looked up", len(facts), len(names))
	}
	s.fact(security.FactLookalike, false, facts...)
	return nil
}

func (s *domainScan) lookSimilar(ctx context.Context, n similarName, turn <-chan time.Time) (security.ScanFact, bool) {
	f := security.ScanFact{Key: n.name, Name: n.shown, Value: security.LookalikeFree}
	ask := func(what func(ctx context.Context) error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-turn:
		}
		qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return what(qctx)
	}
	var ns, mx, addrs []string
	err := ask(func(ctx context.Context) error {
		list, err := s.d.watch.LookupNS(ctx, n.name+".")
		for _, x := range list {
			ns = append(ns, hostOf(x.Host))
		}
		return err
	})
	if dnsNotFound(err) || err == nil && len(ns) == 0 {
		return f, true
	}
	if err != nil {
		return f, false
	}
	f.Value = security.LookalikeRegistered
	err = ask(func(ctx context.Context) error {
		list, err := s.d.watch.LookupMX(ctx, n.name+".")
		for _, x := range list {
			if h := hostOf(x.Host); h != "" { // "." says that it takes none
				mx = append(mx, h)
			}
		}
		return err
	})
	if err != nil && !dnsNotFound(err) {
		return f, false // else it would seem to begin to take mail the next time
	}
	_ = ask(func(ctx context.Context) error { addrs, _ = s.d.watch.LookupHost(ctx, n.name+"."); return nil })
	slices.Sort(ns)
	slices.Sort(mx)
	slices.Sort(addrs)
	if len(mx) > 0 && !sold(ns) && !sold(mx) {
		f.Value = security.LookalikeActive
	}
	f.Attributes = map[string]string{"name_servers": strings.Join(ns[:min(len(ns), 4)], ", "), "mail_servers": strings.Join(mx[:min(len(mx), 4)], ", "), "addresses": strings.Join(addrs[:min(len(addrs), 4)], ", ")}
	return f, true
}
