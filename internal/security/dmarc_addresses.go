package security

import (
	"context"
	"net/netip"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// describeWait bounds what a page waits for names that are not known yet.
const describeWait = 2 * time.Second

// Describe says whose addresses are, for a long list such as the senders of a domain. It reads what was found out before, and looks up only the
// first few that are missing: the next time the page is opened, the next few. Errors are not reported; a name is not worth one.
func (b *AddressBook) Describe(ctx context.Context, orgID string, addresses []string) map[string]AddressDetails {
	out := map[string]AddressDetails{}
	rows, err := b.store.pool.Query(ctx, `SELECT host(address), hostname, network_name FROM security_address_info WHERE address = ANY($1::text[]::inet[])`, addresses)
	if err != nil {
		return out
	}
	var (
		address string
		d       AddressDetails
	)
	if _, err := pgx.ForEachRow(rows, []any{&address, &d.Name, &d.Owner}, func() error { out[address] = d; return nil }); err != nil {
		return out
	}
	set, err := b.store.AddressSettings(ctx, orgID)
	if err != nil || !b.o.Lookups || !set.Lookups { // this organization, or this installation, asks nobody
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, describeWait)
	defer cancel()
	// Name and network only: reports of AbuseIPDB are counted, and are for the addresses in findings.
	var found []*AddressInfo
	var wg sync.WaitGroup
	for _, v := range addresses {
		a, err := netip.ParseAddr(v)
		if err != nil || len(found) == MaxTimelineAddresses {
			continue
		}
		if _, known := out[v]; known {
			continue
		}
		if _, err := scantarget.CheckPublicAddr(a); err != nil {
			continue
		}
		x := &AddressInfo{Address: v, Public: true}
		found = append(found, x)
		wg.Go(func() { _ = b.network(ctx, x, true) })
	}
	wg.Wait()
	for _, x := range found {
		out[x.Address] = AddressDetails{Name: x.Hostname, Owner: x.NetworkName}
	}
	return out
}
