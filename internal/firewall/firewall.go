// Package firewall changes one address list at a firewall or provider (docs/contracts/blocking.md, D-178). It decides nothing: which addresses,
// for how long and who approved them is internal/security/blocks.go. What it guarantees is where it writes: one list that an administrator
// created, and in it only the entries that carry openlog's own mark.
package firewall

import (
	"context"
	"net/netip"
	"slices"
	"strings"
)

// Kinds of targets.
const (
	KindFeed       = "feed" // the firewall fetches a list; openlog connects to nothing
	KindPfSense    = "pfsense"
	KindCloudflare = "cloudflare"
)

// Kinds lists them.
var Kinds = []string{KindFeed, KindPfSense, KindCloudflare}

// Entry is an address in the list and the note that stands next to it there.
type Entry struct {
	Addr netip.Addr
	Note string
}

// Plan is what the list has to hold.
type Plan struct {
	// Owner is the mark of this target's entries: the first word of their note. Entries without it belong to somebody else.
	Owner string
	// Add are entries that may not be there yet.
	Add []Entry
	// Keep are entries that were there. One that is missing was taken out at the firewall, and that decision stands.
	Keep []Entry
	// Unsettled: an earlier change may have been written and not become active.
	Unsettled bool
}

// Result is what was found.
type Result struct {
	// Foreign are wanted addresses that somebody else has in the list. They stay after the block has ended.
	Foreign []netip.Addr
	// Gone are the entries of Keep that are no longer there.
	Gone []netip.Addr
}

// Firewall is all openlog needs of a target.
type Firewall interface {
	// Apply makes the marked entries of the list equal to the plan and returns when that is active. Calling it again changes nothing.
	Apply(ctx context.Context, p Plan) (Result, error)
	// Check reads the list without changing anything, to say whether address, key and list are right.
	Check(ctx context.Context) error
}

// item is an entry of a list as it is there.
type item struct {
	addr string // as the firewall writes it; may be a name or a range
	note string
	id   string
}

func (p *Plan) owns(note string) bool { return note == p.Owner || strings.HasPrefix(note, p.Owner+" ") }

// Canonical is the address an entry stands for; ok is false for a range or a name.
func Canonical(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if x, err := netip.ParsePrefix(s); err == nil {
		if !x.IsSingleIP() {
			return netip.Addr{}, false
		}
		return x.Addr().Unmap(), true
	}
	a, err := netip.ParseAddr(s)
	return a.Unmap(), err == nil
}

// compare returns the entries to write and the ones to take out. An entry whose note is out of date is in both.
func (p *Plan) compare(have []item) (add []Entry, remove []item, res Result) {
	want := map[netip.Addr]Entry{}
	keep := map[netip.Addr]bool{}
	var order []netip.Addr
	for _, e := range p.Keep {
		want[e.Addr], keep[e.Addr] = e, true
		order = append(order, e.Addr)
	}
	for _, e := range p.Add {
		if _, ok := want[e.Addr]; !ok {
			order = append(order, e.Addr)
		}
		want[e.Addr], keep[e.Addr] = e, false
	}
	there, foreign := map[netip.Addr]bool{}, map[netip.Addr]bool{}
	for _, x := range have {
		a, ok := Canonical(x.addr)
		if !p.owns(x.note) {
			if _, wanted := want[a]; ok && wanted {
				foreign[a] = true
			}
			continue
		}
		e, wanted := want[a]
		switch {
		case !ok || !wanted || there[a]:
			remove = append(remove, x)
		case e.Note != x.note:
			there[a] = true
			remove, add = append(remove, x), append(add, e)
		default:
			there[a] = true
		}
	}
	for _, a := range order {
		switch {
		case there[a]:
		case foreign[a]:
			res.Foreign = append(res.Foreign, a)
		case keep[a]:
			res.Gone = append(res.Gone, a)
		default:
			add = append(add, want[a])
		}
	}
	// Somebody has the address in the list next to openlog's entry: theirs is enough, and there is nothing to add twice.
	add = slices.DeleteFunc(add, func(e Entry) bool { return foreign[e.Addr] })
	return add, remove, res
}
