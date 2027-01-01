package security

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// Public lists of bad addresses (docs/contracts/security.md §13, D-174). The lists come to openlog and are compared here, so no address of
// anybody is sent for this. Every installation downloads them itself; openlog ships none of them.

// Kinds of a list, the most telling first. They are what the rules test ({src_listed}, {Listed}).
const (
	// ListedC2 is a server that controls malware. A host that connects to one is most likely infected.
	ListedC2 = "c2"
	// ListedHijacked is a network that criminals run or took over. Nothing legitimate lives there, which is why it may count as a whole.
	ListedHijacked = "hijacked"
	// ListedTor is an exit of the Tor network. It hides who somebody is and says nothing about what they want.
	ListedTor = "tor"
)

var listedKinds = []string{ListedC2, ListedHijacked, ListedTor}

// AddressList is a public list and the terms it comes with.
type AddressList struct {
	ID      string
	Name    string
	Kind    string
	URL     string // "" = switched off
	Home    string
	Licence string
	// Every is how often it is downloaded; the publishers ask not to be asked more often.
	Every time.Duration
	// Min is the fewest entries a whole list has. Less is a cut download or another format, and the stored list stays.
	Min   int
	parse func([]byte) ([]netip.Prefix, error)
}

// Ids of the lists.
const (
	ListFeodo  = "feodo"
	ListDrop   = "spamhaus-drop"
	ListDropV6 = "spamhaus-drop-v6"
	ListTor    = "tor-exits"
)

// Default addresses of the lists (OPENLOG_SECURITY_LIST_*_URL).
const (
	DefaultFeodoURL  = "https://feodotracker.abuse.ch/downloads/ipblocklist.txt"
	DefaultDropURL   = "https://www.spamhaus.org/drop/drop_v4.json"
	DefaultDropV6URL = "https://www.spamhaus.org/drop/drop_v6.json"
	DefaultTorURL    = "https://check.torproject.org/torbulkexitlist"
)

// AddressListURLs are where the lists are downloaded from; "" switches one off.
type AddressListURLs struct{ Feodo, Drop, DropV6, Tor string }

// Lists returns what openlog knows about each list.
func (u AddressListURLs) Lists() []AddressList {
	const spamhaus = "© The Spamhaus Project. Free of charge for any use; the source has to be named"
	return []AddressList{
		// Empty is a state this list has: most of the networks it tracks were taken down.
		{ID: ListFeodo, Name: "abuse.ch Feodo Tracker", Kind: ListedC2, URL: u.Feodo, Home: "https://feodotracker.abuse.ch/", Licence: "CC0", Every: 6 * time.Hour, parse: parseFeodo},
		{ID: ListDrop, Name: "Spamhaus DROP", Kind: ListedHijacked, URL: u.Drop, Home: "https://www.spamhaus.org/blocklists/do-not-route-or-peer/", Licence: spamhaus,
			Every: 24 * time.Hour, Min: 100, parse: parseDrop},
		{ID: ListDropV6, Name: "Spamhaus DROPv6", Kind: ListedHijacked, URL: u.DropV6, Home: "https://www.spamhaus.org/blocklists/do-not-route-or-peer/", Licence: spamhaus,
			Every: 24 * time.Hour, Min: 10, parse: parseDrop},
		{ID: ListTor, Name: "Tor exits", Kind: ListedTor, URL: u.Tor, Home: "https://check.torproject.org/", Licence: "Published by the Tor Project for this purpose", Every: 6 * time.Hour,
			Min: 100, parse: parseAddressLines},
	}
}

const (
	maxListBytes   = 16 << 20
	maxListEntries = 200_000
	listTimeout    = time.Minute
	listRetry      = time.Hour
	listReload     = time.Minute
)

// listedPrefix accepts an entry of a list: public, and not so wide that a mistake in the list would make half the internet bad.
func listedPrefix(s string) (netip.Prefix, bool) {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return p, false
		}
		p = netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen())
	}
	p = p.Masked()
	if _, err := scantarget.CheckPublicAddr(p.Addr()); err != nil {
		return p, false
	}
	if p.Addr().Is4() {
		return p, p.Bits() >= 8
	}
	return p, p.Bits() >= 19
}

func parseAddressLines(b []byte) ([]netip.Prefix, error) {
	var out []netip.Prefix
	bad := 0
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		if p, ok := listedPrefix(line); ok {
			out = append(out, p)
		} else {
			bad++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if bad > len(out)/10+1 {
		return nil, fmt.Errorf("%d of %d lines are not public addresses", bad, bad+len(out))
	}
	return out, nil
}

// parseFeodo accepts an empty list only from a file that says what it is.
func parseFeodo(b []byte) ([]netip.Prefix, error) {
	if !bytes.Contains(b[:min(len(b), 2048)], []byte("abuse.ch")) {
		return nil, errors.New("the file does not say that it is from abuse.ch")
	}
	return parseAddressLines(b)
}

// parseDrop reads one JSON object per line; the last one describes the list.
func parseDrop(b []byte) ([]netip.Prefix, error) {
	var out []netip.Prefix
	dec := json.NewDecoder(bytes.NewReader(b))
	for {
		var x struct {
			CIDR string `json:"cidr"`
		}
		if err := dec.Decode(&x); errors.Is(err, io.EOF) {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		if p, ok := listedPrefix(x.CIDR); ok {
			out = append(out, p)
		}
	}
}

// listSyncer keeps the stored lists up to date.
type listSyncer struct {
	store  *Store
	lists  []AddressList
	client *http.Client
	agent  string
	log    *slog.Logger
}

// sync downloads the lists that are due. Of several processes one gets each.
func (l *listSyncer) sync(ctx context.Context) error {
	var errs []error
	for _, x := range l.lists {
		if x.URL == "" {
			// Switched off is off: an old copy must not go on raising findings.
			if _, err := l.store.pool.Exec(ctx, `DELETE FROM security_address_lists WHERE list = $1`, x.ID); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		now := l.store.clock()
		tag, err := l.store.pool.Exec(ctx, `INSERT INTO security_address_lists (list, attempted_at, next_at) VALUES ($1, $2, $3)
			ON CONFLICT (list) DO UPDATE SET attempted_at = $2, next_at = $3 WHERE security_address_lists.next_at <= $2`, x.ID, now, now.Add(listRetry))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		n, err := l.download(ctx, x, now)
		if err != nil {
			l.log.Warn("a list of bad addresses was not updated; the stored one stays in use", "list", x.ID, "err", err)
			if _, err := l.store.pool.Exec(ctx, `UPDATE security_address_lists SET error = $2 WHERE list = $1`, x.ID, oneLine(err.Error(), 500)); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		l.log.Info("list of bad addresses updated", "list", x.ID, "entries", n)
	}
	return errors.Join(errs...)
}

func (l *listSyncer) download(ctx context.Context, x AddressList, now time.Time) (int, error) {
	dctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	body, err := httpGet(dctx, l.client, x.URL, l.agent, nil, maxListBytes)
	if err != nil {
		return 0, err
	}
	entries, err := x.parse(body)
	if err != nil {
		return 0, err
	}
	if len(entries) < x.Min || len(entries) > maxListEntries {
		return 0, fmt.Errorf("%d usable entries: this is not the whole list", len(entries))
	}
	networks := make([]string, 0, len(entries))
	for _, p := range entries {
		networks = append(networks, p.String())
	}
	slices.Sort(networks)
	networks = slices.Compact(networks)
	return len(networks), l.store.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`DELETE FROM security_address_list_entries WHERE list = $1`, x.ID)
		b.Queue(`INSERT INTO security_address_list_entries (list, network) SELECT $1, n::cidr FROM unnest($2::text[]) n`, x.ID, networks)
		b.Queue(`UPDATE security_address_lists SET entries = $2, synced_at = $3, next_at = $4, error = '' WHERE list = $1`, x.ID, len(networks), now, now.Add(x.Every))
		return tx.SendBatch(ctx, b).Close()
	})
}

// httpGet reads an answer of at most limit bytes; a longer one is an error, because half a list must not pass for a whole one.
func httpGet(ctx context.Context, client *http.Client, url, agent string, headers map[string]string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", agent)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &httpStatusError{resp.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err == nil && int64(len(body)) > limit {
		err = errors.New("the answer is larger than openlog accepts")
	}
	return body, err
}

type httpStatusError struct{ code int }

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("HTTP %d %s", e.code, http.StatusText(e.code))
}

// ---- matching ----

// ListHit is a list an address is on.
type ListHit struct {
	List string
	Kind string
}

// addressLists are the stored lists, ready to be searched.
type addressLists struct {
	single map[netip.Addr][]string
	nets   []listedNet
}

type listedNet struct {
	prefix netip.Prefix
	list   string
}

var listKind = func() map[string]string {
	out := map[string]string{}
	for _, l := range (AddressListURLs{}).Lists() {
		out[l.ID] = l.Kind
	}
	return out
}()

// find returns the lists an address, or a network written with its prefix, is on.
func (l *addressLists) find(address string) []ListHit {
	if l == nil {
		return nil
	}
	a, err := netip.ParseAddr(address)
	if err != nil {
		p, err := netip.ParsePrefix(address)
		if err != nil {
			return nil
		}
		a = p.Addr()
	}
	a = a.Unmap().WithZone("")
	var out []ListHit
	add := func(list string) {
		h := ListHit{List: list, Kind: listKind[list]}
		if h.Kind != "" && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	for _, list := range l.single[a] {
		add(list)
	}
	for _, n := range l.nets {
		if n.prefix.Contains(a) {
			add(n.list)
		}
	}
	slices.SortFunc(out, func(a, b ListHit) int { return slices.Index(listedKinds, a.Kind) - slices.Index(listedKinds, b.Kind) })
	return out
}

func (l *addressLists) kind(address string) string {
	if hits := l.find(address); len(hits) > 0 {
		return hits[0].Kind
	}
	return ""
}

// listCache keeps the lists in memory; they are thousands of entries and every login is compared with them.
type listCache struct {
	mu      sync.Mutex
	checked time.Time
	version string
	lists   *addressLists
}

func (s *Store) addressLists(ctx context.Context) (*addressLists, error) {
	c := &s.lists
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lists != nil && time.Since(c.checked) < listReload {
		return c.lists, nil
	}
	var version string
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(string_agg(list || synced_at::text, ',' ORDER BY list), '') FROM security_address_lists`).Scan(&version); err != nil {
		return nil, err
	}
	if c.lists == nil || version != c.version {
		rows, err := s.pool.Query(ctx, `SELECT list, network FROM security_address_list_entries`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		l := &addressLists{single: map[netip.Addr][]string{}}
		for rows.Next() {
			var n listedNet
			if err := rows.Scan(&n.list, &n.prefix); err != nil {
				return nil, err
			}
			if n.prefix.IsSingleIP() {
				l.single[n.prefix.Addr()] = append(l.single[n.prefix.Addr()], n.list)
			} else {
				l.nets = append(l.nets, n)
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		c.lists, c.version = l, version
	}
	c.checked = time.Now()
	return c.lists, nil
}

// listedKind returns what tells the kind of list an address is on.
func (s *Store) listedKind(ctx context.Context) (func(string) string, error) {
	l, err := s.addressLists(ctx)
	if err != nil {
		return nil, err
	}
	return l.kind, nil
}

// ListState is a list as the settings page shows it.
type ListState struct {
	AddressList
	Entries  int
	SyncedAt *time.Time
	Error    string
}

func (s *Store) listStates(ctx context.Context, lists []AddressList) ([]ListState, error) {
	rows, err := s.pool.Query(ctx, `SELECT list, entries, synced_at, error FROM security_address_lists`)
	if err != nil {
		return nil, err
	}
	stored := map[string]ListState{}
	if _, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
		var (
			x  ListState
			id string
		)
		err := row.Scan(&id, &x.Entries, &x.SyncedAt, &x.Error)
		stored[id] = x
		return struct{}{}, err
	}); err != nil {
		return nil, err
	}
	out := make([]ListState, 0, len(lists))
	for _, l := range lists {
		x := stored[l.ID]
		x.AddressList = l
		out = append(out, x)
	}
	return out, nil
}
