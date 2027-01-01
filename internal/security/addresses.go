package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// What is known about an address in a finding (docs/contracts/security.md §13, D-174): whose it is, and whether it is on a public list.
// Only the address itself is ever sent anywhere, and only a public one: scantarget.CheckPublicAddr refuses private, documentation and
// reserved ranges.

const (
	addressTTL        = 7 * 24 * time.Hour
	addressFailTTL    = time.Hour
	reportTTL         = 24 * time.Hour
	lookupTimeout     = 5 * time.Second
	lookupsPerMinute  = 60
	lookupsAtOnce     = 4
	maxLookupAddress  = MaxTimelineAddresses
	maxReportsPerDay  = 800 // of the 1000 that AbuseIPDB gives a free account
	reportPause       = time.Hour
	abuseIPDBEndpoint = "https://api.abuseipdb.com"
)

// AddressResolver is the part of net.Resolver that is used.
type AddressResolver interface {
	LookupAddr(ctx context.Context, addr string) ([]string, error)
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

// AddressOwner finds the hosts of an organization that have one of the addresses.
type AddressOwner interface {
	HostsWithAddresses(ctx context.Context, tenantID string, addresses []string) (map[string]Subject, error)
}

// AddressBookOptions configure an AddressBook.
type AddressBookOptions struct {
	// Lookups: false = this installation asks nobody about addresses, whatever its organizations choose.
	Lookups   bool
	Lists     AddressListURLs
	Owner     AddressOwner // nil = own hosts are not recognised
	Resolver  AddressResolver
	Client    *http.Client
	UserAgent string
	// ReportURL overrides the address of AbuseIPDB (tests).
	ReportURL string
	Log       *slog.Logger
}

// AddressBook answers what is known about addresses.
type AddressBook struct {
	store *Store
	o     AddressBookOptions
	lists *listSyncer
	slots chan struct{}
	// reports does not follow redirects, which would take the key to wherever one points.
	reports *http.Client

	mu     sync.Mutex
	window time.Time
	used   int
}

// NewAddressBook creates an address book on the store.
func NewAddressBook(store *Store, o AddressBookOptions) *AddressBook {
	if o.Resolver == nil {
		o.Resolver = net.DefaultResolver
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: listTimeout}
	}
	if o.UserAgent == "" {
		o.UserAgent = "openlog"
	}
	if o.ReportURL == "" {
		o.ReportURL = abuseIPDBEndpoint
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	reports := *o.Client
	reports.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &AddressBook{store: store, o: o, reports: &reports, slots: make(chan struct{}, lookupsAtOnce),
		lists: &listSyncer{store: store, lists: o.Lists.Lists(), client: o.Client, agent: o.UserAgent, log: o.Log}}
}

// SyncLists downloads the public lists that are due.
func (b *AddressBook) SyncLists(ctx context.Context) error { return b.lists.sync(ctx) }

// AddressReport is what AbuseIPDB says: reports of its users, so a shared address can have some through no fault of its present user.
type AddressReport struct {
	Score        int // 0-100
	Reports      int // within 90 days
	LastReported *time.Time
	UsageType    string
}

// AddressInfo is what is known about one address.
type AddressInfo struct {
	Address string
	Public  bool
	// Hostname is what the owner of the address calls it. Anybody can write any name there.
	Hostname    string
	ASN         uint32
	Network     string
	NetworkName string
	Country     string // where the network is registered
	Lists       []ListHit
	// Host is set for an address of one of the organization's own hosts, Scanner for that of openlog-scanner.
	Host      *Subject
	Scanner   bool
	Report    *AddressReport
	CheckedAt *time.Time // of hostname and network; nil = not looked up
}

// Lookup answers for at most MaxTimelineAddresses addresses. It never fails: what cannot be found out before ctx ends is missing.
func (b *AddressBook) Lookup(ctx context.Context, orgID, tenantID string, addresses []string) []AddressInfo {
	var out []AddressInfo
	for _, s := range addresses {
		a, err := netip.ParseAddr(s)
		if err != nil || len(out) == maxLookupAddress {
			continue
		}
		a = a.Unmap().WithZone("")
		_, err = scantarget.CheckPublicAddr(a)
		out = append(out, AddressInfo{Address: a.String(), Public: err == nil})
	}
	if len(out) == 0 {
		return nil
	}
	note := func(what string, err error) {
		if err != nil && ctx.Err() == nil {
			b.o.Log.Warn("cannot read what is known about addresses", "what", what, "err", err)
		}
	}
	lists, err := b.store.addressLists(ctx)
	note("lists", err)
	set, err := b.store.AddressSettings(ctx, orgID)
	note("settings", err)
	scanners, err := b.store.scannerAddresses(ctx, orgID)
	note("scanner", err)
	asked := b.o.Lookups && set != nil && set.Lookups
	var key string
	if asked && set.KeySet {
		if key, err = b.store.openAbuseKey(orgID, set); err != nil {
			note("AbuseIPDB key", err)
		}
	}

	var wg sync.WaitGroup
	var hosts map[string]Subject
	if b.o.Owner != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			list := make([]string, len(out))
			for i := range out {
				list[i] = out[i].Address
			}
			var err error
			hosts, err = b.o.Owner.HostsWithAddresses(ctx, tenantID, list)
			note("hosts", err)
		}()
	}
	for i := range out {
		x := &out[i]
		x.Lists, x.Scanner = lists.find(x.Address), slices.Contains(scanners, x.Address)
		if !x.Public {
			continue
		}
		wg.Add(2)
		go func() { defer wg.Done(); note("network", b.network(ctx, x, asked)) }()
		go func() { defer wg.Done(); note("AbuseIPDB", b.report(ctx, orgID, key, x)) }()
	}
	wg.Wait()
	for i := range out {
		if h, ok := hosts[out[i].Address]; ok {
			out[i].Host = &h
		}
	}
	return out
}

// admit takes one of the lookups of this minute.
func (b *AddressBook) admit() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if now := time.Now(); now.Sub(b.window) >= time.Minute {
		b.window, b.used = now, 0
	}
	b.used++
	return b.used <= lookupsPerMinute
}

// network fills in reverse DNS and the network, from what is stored or by asking.
func (b *AddressBook) network(ctx context.Context, x *AddressInfo, ask bool) error {
	var (
		at     time.Time
		failed bool
		asn    int64
	)
	err := b.store.pool.QueryRow(ctx, `SELECT hostname, asn, network, network_name, country, looked_up_at, failed FROM security_address_info WHERE address = $1::text::inet`, x.Address).
		Scan(&x.Hostname, &asn, &x.Network, &x.NetworkName, &x.Country, &at, &failed)
	known := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	now := b.store.clock()
	if known && !failed {
		x.ASN, x.CheckedAt = uint32(asn), &at
	}
	if known && now.Sub(at) < map[bool]time.Duration{false: addressTTL, true: addressFailTTL}[failed] || !ask || !b.admit() {
		return nil
	}
	select {
	case b.slots <- struct{}{}:
		defer func() { <-b.slots }()
	case <-ctx.Done():
		return nil
	}
	lctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	fresh, ok := b.ask(lctx, netip.MustParseAddr(x.Address))
	if ctx.Err() != nil {
		return nil // the caller could not wait; that is not an answer
	}
	// A failure keeps what was known, and is not repeated for an hour.
	if _, err := b.store.pool.Exec(ctx, `INSERT INTO security_address_info (address, hostname, asn, network, network_name, country, looked_up_at, failed)
		VALUES ($1::text::inet, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (address) DO UPDATE SET looked_up_at = EXCLUDED.looked_up_at, failed = EXCLUDED.failed,
		hostname = CASE WHEN EXCLUDED.failed THEN security_address_info.hostname ELSE EXCLUDED.hostname END,
		asn = CASE WHEN EXCLUDED.failed THEN security_address_info.asn ELSE EXCLUDED.asn END,
		network = CASE WHEN EXCLUDED.failed THEN security_address_info.network ELSE EXCLUDED.network END,
		network_name = CASE WHEN EXCLUDED.failed THEN security_address_info.network_name ELSE EXCLUDED.network_name END,
		country = CASE WHEN EXCLUDED.failed THEN security_address_info.country ELSE EXCLUDED.country END`,
		x.Address, fresh.Hostname, int64(fresh.ASN), fresh.Network, fresh.NetworkName, fresh.Country, now, !ok); err != nil {
		return err
	}
	if ok {
		x.Hostname, x.ASN, x.Network, x.NetworkName, x.Country, x.CheckedAt = fresh.Hostname, fresh.ASN, fresh.Network, fresh.NetworkName, fresh.Country, &now
	}
	return nil
}

var (
	hostnamePattern = regexp.MustCompile(`^[A-Za-z0-9_]([A-Za-z0-9_.-]{0,251}[A-Za-z0-9])?$`)
	countryPattern  = regexp.MustCompile(`^[A-Z]{2}$`)
)

// ask looks an address up in the DNS: its own name, and the network by Team Cymru's public mapping, which any resolver passes on.
func (b *AddressBook) ask(ctx context.Context, a netip.Addr) (AddressInfo, bool) {
	var (
		out            AddressInfo
		wg             sync.WaitGroup
		nameErr, asErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		var names []string
		names, nameErr = b.o.Resolver.LookupAddr(ctx, a.String())
		for _, n := range names {
			if n = strings.TrimSuffix(n, "."); hostnamePattern.MatchString(n) {
				out.Hostname = n
				break
			}
		}
	}()
	go func() {
		defer wg.Done()
		var txt []string
		if txt, asErr = b.o.Resolver.LookupTXT(ctx, originName(a)); asErr != nil || len(txt) == 0 {
			return
		}
		// "15169 | 8.8.8.0/24 | US | arin | 2023-12-28"; several origins are separated by spaces.
		f := cymruFields(txt[0], 3)
		first, _, _ := strings.Cut(f[0], " ")
		asn, err := strconv.ParseUint(first, 10, 32)
		if err != nil {
			return
		}
		out.ASN = uint32(asn)
		if p, err := netip.ParsePrefix(f[1]); err == nil {
			out.Network = p.String()
		}
		if countryPattern.MatchString(f[2]) {
			out.Country = f[2]
		}
		// "15169 | US | arin | 2000-03-30 | GOOGLE - Google LLC, US"
		if txt, err := b.o.Resolver.LookupTXT(ctx, "AS"+first+".asn.cymru.com"); err == nil && len(txt) > 0 {
			name := cymruFields(txt[0], 5)[4]
			if i := strings.LastIndex(name, ", "); i > 0 && countryPattern.MatchString(name[i+2:]) {
				name = name[:i]
			}
			out.NetworkName = oneLine(name, 200)
		}
	}()
	wg.Wait()
	// No name and no network is an answer too; a resolver that does not answer is not.
	return out, answered(nameErr) || answered(asErr)
}

func answered(err error) bool {
	var de *net.DNSError
	return err == nil || (errors.As(err, &de) && de.IsNotFound)
}

func cymruFields(s string, n int) []string {
	f := strings.Split(s, "|")
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	for len(f) < n {
		f = append(f, "")
	}
	return f
}

// originName is the name under which the network of an address is published.
func originName(a netip.Addr) string {
	var b strings.Builder
	if a.Is4() {
		v := a.As4()
		fmt.Fprintf(&b, "%d.%d.%d.%d.origin.asn.cymru.com", v[3], v[2], v[1], v[0])
		return b.String()
	}
	v := a.As16()
	for i := len(v) - 1; i >= 0; i-- {
		fmt.Fprintf(&b, "%x.%x.", v[i]&15, v[i]>>4)
	}
	b.WriteString("origin6.asn.cymru.com")
	return b.String()
}

// report fills in what AbuseIPDB says, when the organization has a key for it.
func (b *AddressBook) report(ctx context.Context, orgID, key string, x *AddressInfo) error {
	if key == "" {
		return nil
	}
	var (
		r      AddressReport
		at     time.Time
		failed bool
	)
	err := b.store.pool.QueryRow(ctx, `SELECT score, reports, last_reported, usage_type, looked_up_at, failed FROM security_address_reports
		WHERE org_id = $1 AND address = $2::text::inet`, orgID, x.Address).Scan(&r.Score, &r.Reports, &r.LastReported, &r.UsageType, &at, &failed)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	now := b.store.clock()
	if err == nil {
		if !failed {
			x.Report = &r
		}
		if now.Sub(at) < map[bool]time.Duration{false: reportTTL, true: addressFailTTL}[failed] {
			return nil
		}
	}
	// Counted before it is asked, in the database: every process counts together.
	tag, err := b.store.pool.Exec(ctx, `UPDATE security_address_settings SET quota_used = CASE WHEN quota_day = $2::date THEN quota_used + 1 ELSE 1 END, quota_day = $2::date
		WHERE org_id = $1 AND (quota_day IS DISTINCT FROM $2::date OR quota_used < $3) AND (paused_until IS NULL OR paused_until < $4)`, orgID, now.Format(time.DateOnly), maxReportsPerDay, now)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	lctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	body, err := httpGet(lctx, b.reports, b.o.ReportURL+"/api/v2/check?maxAgeInDays=90&ipAddress="+url.QueryEscape(x.Address), b.o.UserAgent,
		map[string]string{"Key": key, "Accept": "application/json"}, 1<<20)
	if ctx.Err() != nil {
		return nil
	}
	var doc struct {
		Data *struct {
			Score     int     `json:"abuseConfidenceScore"`
			Reports   int     `json:"totalReports"`
			Last      *string `json:"lastReportedAt"`
			UsageType *string `json:"usageType"`
		} `json:"data"`
	}
	if err == nil {
		if err = json.Unmarshal(body, &doc); err == nil && doc.Data == nil {
			err = errors.New("the answer has no data")
		}
	}
	if err != nil {
		pause := any(nil)
		msg := "AbuseIPDB did not answer: " + err.Error()
		var he *httpStatusError
		if errors.As(err, &he) {
			switch he.code {
			case http.StatusUnauthorized, http.StatusForbidden:
				pause, msg = now.Add(reportPause), "AbuseIPDB refused the key ("+he.Error()+"). Enter a valid one"
			case http.StatusTooManyRequests:
				pause, msg = now.Add(reportPause), "AbuseIPDB's daily limit for this key is used up"
			}
		}
		batch := &pgx.Batch{}
		batch.Queue(`UPDATE security_address_settings SET last_error = $2, paused_until = coalesce($3, paused_until) WHERE org_id = $1`, orgID, oneLine(msg, 500), pause)
		batch.Queue(`INSERT INTO security_address_reports (org_id, address, looked_up_at, failed) VALUES ($1, $2::text::inet, $3, true)
			ON CONFLICT (org_id, address) DO UPDATE SET looked_up_at = EXCLUDED.looked_up_at, failed = true`, orgID, x.Address, now)
		return b.store.pool.SendBatch(ctx, batch).Close()
	}
	r = AddressReport{Score: min(max(doc.Data.Score, 0), 100), Reports: max(doc.Data.Reports, 0)}
	if doc.Data.UsageType != nil {
		r.UsageType = oneLine(*doc.Data.UsageType, 200)
	}
	if doc.Data.Last != nil {
		if t, err := time.Parse(time.RFC3339, *doc.Data.Last); err == nil {
			t = t.UTC()
			r.LastReported = &t
		}
	}
	x.Report = &r
	batch := &pgx.Batch{}
	batch.Queue(`INSERT INTO security_address_reports (org_id, address, score, reports, last_reported, usage_type, looked_up_at, failed) VALUES ($1, $2::text::inet, $3, $4, $5, $6, $7, false)
		ON CONFLICT (org_id, address) DO UPDATE SET score = EXCLUDED.score, reports = EXCLUDED.reports, last_reported = EXCLUDED.last_reported, usage_type = EXCLUDED.usage_type,
		looked_up_at = EXCLUDED.looked_up_at, failed = false`, orgID, x.Address, r.Score, r.Reports, r.LastReported, r.UsageType, now)
	batch.Queue(`UPDATE security_address_settings SET last_error = '', paused_until = NULL WHERE org_id = $1 AND last_error <> ''`, orgID)
	return b.store.pool.SendBatch(ctx, batch).Close()
}

// scannerAddresses are what an administrator entered as the addresses of openlog-scanner.
func (s *Store) scannerAddresses(ctx context.Context, orgID string) ([]string, error) {
	var out []string
	err := s.pool.QueryRow(ctx, `SELECT coalesce(source_addresses, '{}')::text[] FROM security_scan_settings WHERE org_id = $1`, orgID).Scan(&out)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return out, err
}

// ---- settings ----

// AddressSettings are what an organization chose about looking addresses up.
type AddressSettings struct {
	Lookups       bool
	KeySet        bool
	KeySetAt      *time.Time
	KeyEmail      string
	KeyUnreadable bool // encrypted with a key that openlog no longer has
	UsedToday     int
	LastError     string

	sealed string
}

func abuseKeyAAD(orgID string) string { return orgID + "/security_address_settings.abuseipdb_key" }

func (s *Store) openAbuseKey(orgID string, x *AddressSettings) (string, error) {
	b, err := s.keys.Decrypt(x.sealed, abuseKeyAAD(orgID))
	return string(b), err
}

// AddressSettings returns the settings, without the key.
func (s *Store) AddressSettings(ctx context.Context, orgID string) (*AddressSettings, error) {
	x := &AddressSettings{Lookups: true}
	err := s.pool.QueryRow(ctx, `SELECT lookups, abuseipdb_key, abuseipdb_key_set_at, abuseipdb_key_email, CASE WHEN quota_day = $2::date THEN quota_used ELSE 0 END, last_error
		FROM security_address_settings WHERE org_id = $1`, orgID, s.clock().Format(time.DateOnly)).Scan(&x.Lookups, &x.sealed, &x.KeySetAt, &x.KeyEmail, &x.UsedToday, &x.LastError)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if x.KeySet = x.sealed != ""; x.KeySet {
		_, err := s.openAbuseKey(orgID, x)
		x.KeyUnreadable = err != nil
	}
	return x, nil
}

// ErrNoKeyForSecrets says that the AbuseIPDB key cannot be stored.
var ErrNoKeyForSecrets = errors.New("the key can only be stored encrypted: set OPENLOG_SECRETS_KEY first (openssl rand -base64 32)")

var abuseKey = regexp.MustCompile(`^[A-Za-z0-9]{40,128}$`)

// UpdateAddressSettings changes the settings. key: nil keeps the stored one, "" removes it.
func (s *Store) UpdateAddressSettings(ctx context.Context, orgID string, lookups bool, key *string, a Actor) (*AddressSettings, error) {
	now, change := s.clock(), "unchanged"
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_address_settings (org_id, lookups, updated_by, updated_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (org_id) DO UPDATE SET lookups = EXCLUDED.lookups, updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`, orgID, lookups, nullID(a.UserID), now)
		if key != nil {
			sealed, setAt, email := "", any(nil), ""
			change = "removed"
			if k := strings.TrimSpace(*key); k != "" {
				if !abuseKey.MatchString(k) {
					return invalid("abuseipdb_key", "this is not an AbuseIPDB key")
				}
				if !s.keys.Configured() {
					return ErrNoKeyForSecrets
				}
				var err error
				if sealed, _, err = s.keys.Encrypt([]byte(k), abuseKeyAAD(orgID)); err != nil {
					return err
				}
				setAt, email, change = now, a.Email, "set"
			}
			b.Queue(`UPDATE security_address_settings SET abuseipdb_key = $2, abuseipdb_key_set_at = $3, abuseipdb_key_email = $4, last_error = '', paused_until = NULL WHERE org_id = $1`,
				orgID, sealed, setAt, email)
			b.Queue(`DELETE FROM security_address_reports WHERE org_id = $1`, orgID)
		}
		audit(b, orgID, a, "security.addresses.update", "organization", orgID, map[string]any{"lookups": lookups, "abuseipdb_key": change})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.AddressSettings(ctx, orgID)
}

// RotateAddressSecrets encrypts the stored AbuseIPDB keys with the current OPENLOG_SECRETS_KEY.
func (s *Store) RotateAddressSecrets(ctx context.Context, check bool) (rotated, failed, pending int, err error) {
	rows, err := s.pool.Query(ctx, `SELECT org_id::text, abuseipdb_key FROM security_address_settings WHERE abuseipdb_key <> ''`)
	if err != nil {
		return
	}
	type row struct{ org, sealed string }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.org, &x.sealed)
	})
	if err != nil {
		return
	}
	for _, x := range list {
		switch {
		case !s.keys.NeedsRotation(x.sealed):
			continue
		case check:
			pending++
			continue
		}
		plain, derr := s.keys.Decrypt(x.sealed, abuseKeyAAD(x.org))
		if derr != nil {
			failed++
			continue
		}
		sealed, _, derr := s.keys.Encrypt(plain, abuseKeyAAD(x.org))
		if derr != nil {
			failed++
			continue
		}
		if _, err = s.pool.Exec(ctx, `UPDATE security_address_settings SET abuseipdb_key = $3 WHERE org_id = $1 AND abuseipdb_key = $2`, x.org, x.sealed, sealed); err != nil {
			return
		}
		rotated++
	}
	return
}

// AddressLists says how the public lists are doing. Nil book: this process does not know where they come from.
func (b *AddressBook) AddressLists(ctx context.Context) ([]ListState, error) {
	return b.store.listStates(ctx, b.lists.lists)
}

// LookupsAllowed reports whether this installation may ask about addresses at all.
func (b *AddressBook) LookupsAllowed() bool { return b.o.Lookups }
