package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/scantarget"
)

// What the internet reaches (docs/contracts/security.md §16, D-187). A host knows what it listens on, and not what the firewalls in front of it let through.
// Shodan looks at every address of the internet and publishes what it found as InternetDB (https://internetdb.shodan.io), free and without a key. openlog
// asks it about the organization's own public addresses, each once a day, and sends nothing but the address.

// CategoryExposure is what the internet reaches of the organization's own addresses. Built-in rules only.
const CategoryExposure = "exposure"

// DefaultExposureURL is the index that is asked.
const DefaultExposureURL = "https://internetdb.shodan.io"

// States of a port or an address.
const (
	ExposedSensitive = "sensitive" // a database, an API of the host, a remote desktop
	ExposedOther     = "other"
	ExposedFlaw      = "vulnerable"
)

const (
	// exposureAsk is how long an answer, or a failure, is enough: one request per address and day.
	exposureAsk   = 24 * time.Hour
	exposureJudge = 10 * time.Minute
	// exposureList is how often the addresses of the hosts are read.
	exposureList = time.Hour
	// exposurePause keeps requests apart, and exposureBreak is how long the index is left alone after it failed three times in a row.
	exposurePause = time.Second
	exposureBreak = time.Hour
	exposureBatch = 30
	// exposureStale: what was answered longer ago is not judged any more.
	exposureStale = 7 * 24 * time.Hour
	// exposureKeep is how long an address is kept that no host reports any more. Until then its findings stay.
	exposureKeep      = 30 * 24 * time.Hour
	maxExposed        = 200 // addresses of one organization
	maxExposedEntered = 50
)

// sensitivePorts are services that give access to data or to the machine, and have no reason to be open to everybody.
var sensitivePorts = map[int]string{
	21: "FTP", 23: "Telnet", 111: "RPC", 135: "Windows RPC", 139: "NetBIOS", 389: "LDAP", 445: "SMB", 873: "rsync", 1433: "SQL Server", 1521: "Oracle", 2049: "NFS", 2181: "ZooKeeper",
	2375: "Docker", 2376: "Docker", 2379: "etcd", 2380: "etcd", 3306: "MySQL", 3389: "Remote Desktop", 4369: "Erlang", 5432: "PostgreSQL", 5601: "Kibana", 5672: "RabbitMQ", 5900: "VNC",
	5984: "CouchDB", 5985: "WinRM", 5986: "WinRM", 6379: "Redis", 6443: "Kubernetes", 7001: "WebLogic", 8086: "InfluxDB", 8123: "ClickHouse", 8500: "Consul", 9000: "ClickHouse or an admin page",
	9042: "Cassandra", 9090: "Prometheus", 9092: "Kafka", 9200: "Elasticsearch", 9300: "Elasticsearch", 10250: "Kubernetes node", 11211: "Memcached", 15672: "RabbitMQ", 27017: "MongoDB", 27018: "MongoDB",
}

// ExposureSettings are what an organization chose.
type ExposureSettings struct {
	Enabled      bool
	Addresses    []string // entered by a person
	AllowedPorts []int
}

// ExposedAddress is one public address with the last answer about it.
type ExposedAddress struct {
	Address    netip.Addr
	HostID     string
	Name       string
	Source     string // host or manual
	ListedAt   time.Time
	AskedAt    *time.Time
	AnsweredAt *time.Time
	// Known is false when the index has nothing about the address: nothing was open when it looked.
	Known bool
	Ports []int
	CVEs  []string
	Tags  []string
	Error string
}

// ExposureReader reads the public addresses of the hosts.
type ExposureReader interface {
	// PublicAddresses returns every host with an inventory since the given time, also those without a public address.
	PublicAddresses(ctx context.Context, tenantID string, since time.Time) (map[string][]netip.Addr, error)
}

// PublicAddresses implements ExposureReader over the network interfaces in the inventory.
func (c ClickHouseOS) PublicAddresses(ctx context.Context, tenantID string, since time.Time) (map[string][]netip.Addr, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	latest := sc.From(query.InventorySnapshots).Columns("host_id", "argMax(snapshot_id, snapshot_time)").GroupBy("host_id").
		Where("snapshot_time >= fromUnixTimestamp64Milli({since:Int64})").Param("since", since.UnixMilli())
	rows, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("host_id", "item_key", "any(data) AS d").Where("category = 'network_interface'").
		WhereIn("(host_id, snapshot_id)", latest).GroupBy("host_id", "item_key").OrderBy("host_id", "item_key").Limit(maxOSHosts*5))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]netip.Addr{}
	for rows.Next() {
		var (
			host, key, data string
			x               struct {
				Addresses []string `json:"addresses"`
			}
		)
		if err := rows.Scan(&host, &key, &data); err != nil {
			return nil, err
		}
		if _, ok := out[host]; !ok {
			out[host] = nil
		}
		if json.Unmarshal([]byte(data), &x) != nil {
			continue
		}
		for _, v := range x.Addresses {
			if p, err := netip.ParsePrefix(v); err == nil {
				v = p.Addr().String()
			}
			if a, err := netip.ParseAddr(v); err == nil {
				if a, err = scantarget.CheckPublicAddr(a); err == nil && !slices.Contains(out[host], a) {
					out[host] = append(out[host], a)
				}
			}
		}
	}
	return out, rows.Err()
}

// ---- settings ----

// ExposureSettings returns the settings; on, with the ports of SSH and of web servers allowed, until somebody changes them.
func (s *Store) ExposureSettings(ctx context.Context, orgID string) (*ExposureSettings, error) {
	x := &ExposureSettings{Enabled: true, Addresses: []string{}, AllowedPorts: []int{22, 80, 443}}
	err := s.pool.QueryRow(ctx, `SELECT enabled, addresses, allowed_ports FROM security_exposure_settings WHERE org_id = $1`, orgID).Scan(&x.Enabled, &x.Addresses, &x.AllowedPorts)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return x, err
}

// UpdateExposureSettings replaces the settings.
func (s *Store) UpdateExposureSettings(ctx context.Context, orgID string, in ExposureSettings, a Actor) (*ExposureSettings, error) {
	addresses, ports := []string{}, slices.Clone(in.AllowedPorts)
	for _, v := range in.Addresses {
		addr, err := netip.ParseAddr(strings.TrimSpace(v))
		if err == nil {
			addr, err = scantarget.CheckPublicAddr(addr)
		}
		if err != nil {
			return nil, invalid("addresses", "%q is not one public IP address", oneLine(v, 100))
		}
		if !slices.Contains(addresses, addr.String()) {
			addresses = append(addresses, addr.String())
		}
	}
	if len(addresses) > maxExposedEntered {
		return nil, invalid("addresses", "at most %d", maxExposedEntered)
	}
	slices.Sort(ports)
	if ports = slices.Compact(ports); len(ports) > 100 || slices.ContainsFunc(ports, func(p int) bool { return p < 1 || p > 65535 }) {
		return nil, invalid("allowed_ports", "at most 100 ports between 1 and 65535")
	}
	if ports == nil {
		ports = []int{}
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_exposure_settings (org_id, enabled, addresses, allowed_ports, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (org_id) DO UPDATE SET enabled = EXCLUDED.enabled, addresses = EXCLUDED.addresses, allowed_ports = EXCLUDED.allowed_ports, updated_by = EXCLUDED.updated_by,
			updated_at = EXCLUDED.updated_at`, orgID, in.Enabled, addresses, ports, nullID(a.UserID), now)
		b.Queue(`DELETE FROM security_exposure WHERE org_id = $1 AND source = 'manual' AND NOT (host(address) = ANY($2))`, orgID, addresses)
		audit(b, orgID, a, "security.exposure.settings.update", "organization", orgID, map[string]any{"enabled": in.Enabled, "addresses": addresses, "allowed_ports": ports})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.ExposureSettings(ctx, orgID)
}

// ExposedAddresses lists the addresses with the last answers.
func (s *Store) ExposedAddresses(ctx context.Context, orgID string) ([]ExposedAddress, error) {
	rows, err := s.pool.Query(ctx, `SELECT x.address, x.host_id, CASE WHEN x.host_id = '' THEN x.name ELSE coalesce(h.host_name, x.host_id) END, x.source, x.listed_at, x.asked_at, x.answered_at,
		x.known, x.ports, x.cves, x.tags, x.error FROM security_exposure x`+hostNameJoin+`WHERE x.org_id = $1 ORDER BY x.address`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ExposedAddress, error) {
		var x ExposedAddress
		err := row.Scan(&x.Address, &x.HostID, &x.Name, &x.Source, &x.ListedAt, &x.AskedAt, &x.AnsweredAt, &x.Known, &x.Ports, &x.CVEs, &x.Tags, &x.Error)
		return x, err
	})
}

// listExposed brings the list up to date with the hosts that reported. An address of a host that is silent stays.
func (s *Store) listExposed(ctx context.Context, orgID string, hosts map[string][]netip.Addr, entered []string) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		n := 0
		put := func(a netip.Addr, host, source string) {
			if n++; n <= maxExposed {
				b.Queue(`INSERT INTO security_exposure (org_id, address, host_id, source, listed_at) VALUES ($1, $2, $3, $4, $5)
					ON CONFLICT (org_id, address) DO UPDATE SET host_id = EXCLUDED.host_id, source = EXCLUDED.source, listed_at = EXCLUDED.listed_at`, orgID, a, host, source, now)
			}
		}
		for _, v := range entered {
			if a, err := netip.ParseAddr(v); err == nil {
				put(a, "", "manual")
			}
		}
		reported := []string{}
		for host := range hosts {
			reported = append(reported, host)
		}
		slices.Sort(reported)
		for _, host := range reported {
			for _, a := range hosts[host] {
				if !slices.Contains(entered, a.String()) {
					put(a, host, "host")
				}
			}
		}
		b.Queue(`DELETE FROM security_exposure WHERE org_id = $1 AND source = 'host' AND listed_at < $2 AND (host_id = ANY($3) OR listed_at < $4)`, orgID, now, reported, now.Add(-exposureKeep))
		return tx.SendBatch(ctx, b).Close()
	})
}

// ---- asking ----

// ExposureIndex asks InternetDB.
type ExposureIndex struct {
	URL       string // "" = DefaultExposureURL
	Client    *http.Client
	UserAgent string
	Log       *slog.Logger

	pause     time.Duration // between two requests
	waitUntil time.Time
}

// exposureAnswer is what InternetDB says; 404 means that it knows nothing about the address.
type exposureAnswer struct {
	Ports []int    `json:"ports"`
	Tags  []string `json:"tags"`
	Vulns []string `json:"vulns"`
	known bool
}

func (x *ExposureIndex) ask(ctx context.Context, a netip.Addr) (*exposureAnswer, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(orDefault(x.URL, DefaultExposureURL), "/")+"/"+a.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", orDefault(x.UserAgent, "openlog"))
	client := x.Client
	if client == nil {
		client = &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	switch {
	case err != nil:
		return nil, err
	case res.StatusCode == http.StatusNotFound:
		return &exposureAnswer{}, nil
	case res.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("the index answered %d", res.StatusCode)
	}
	out := &exposureAnswer{known: true}
	if err := json.Unmarshal(body, out); err != nil {
		return nil, errors.New("the answer is not the index's")
	}
	out.Ports = slices.DeleteFunc(out.Ports, func(p int) bool { return p < 1 || p > 65535 })
	slices.Sort(out.Ports)
	out.Ports = slices.Compact(out.Ports)
	out.Vulns = slices.DeleteFunc(out.Vulns, func(v string) bool { return anyCVE.FindString(v) != v })
	slices.Sort(out.Vulns)
	out.Ports, out.Vulns, out.Tags = out.Ports[:min(len(out.Ports), 200)], out.Vulns[:min(len(out.Vulns), 500)], out.Tags[:min(len(out.Tags), 20)]
	return out, nil
}

// round asks about the addresses that are due: each once a day, whoever they belong to and whatever came of it.
func (x *ExposureIndex) round(ctx context.Context, s *Store) error {
	now := s.clock()
	if now.Before(x.waitUntil) {
		return nil
	}
	failed := 0
	for range exposureBatch {
		// Taken before it is asked: of several processes one asks, and a crash does not ask twice.
		var a netip.Addr
		err := s.pool.QueryRow(ctx, `WITH due AS (SELECT x.address FROM security_exposure x LEFT JOIN security_exposure_settings o ON o.org_id = x.org_id WHERE coalesce(o.enabled, true)
				GROUP BY x.address HAVING coalesce(max(x.asked_at), 'epoch') <= $1 ORDER BY max(x.asked_at) NULLS FIRST, x.address LIMIT 1)
			UPDATE security_exposure x SET asked_at = $2 FROM due WHERE x.address = due.address AND coalesce(x.asked_at, 'epoch') <= $1 RETURNING x.address`, now.Add(-exposureAsk), now).Scan(&a)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if a, err = scantarget.CheckPublicAddr(a); err != nil {
			continue
		}
		in, err := x.ask(ctx, a)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if _, err := s.pool.Exec(ctx, `UPDATE security_exposure SET error = $2 WHERE address = $1`, a, oneLine(err.Error(), 290)); err != nil {
				return err
			}
			if failed++; failed == 3 {
				x.waitUntil = now.Add(exposureBreak)
				return fmt.Errorf("the index of open ports does not answer: %w", err)
			}
		} else {
			failed = 0
			if _, err := s.pool.Exec(ctx, `UPDATE security_exposure SET answered_at = $2, known = $3, ports = $4, cves = $5, tags = $6, error = '' WHERE address = $1`, a, now, in.known,
				append([]int{}, in.Ports...), list(in.Vulns), list(in.Tags)); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(orDefaultDuration(x.pause, exposurePause)):
		}
	}
	return nil
}

func orDefaultDuration(d, def time.Duration) time.Duration {
	if d == 0 {
		return def
	}
	return d
}

// runExposure asks until ctx is done; nothing else waits for the answers.
func (e *Engine) runExposure(ctx context.Context) {
	for ctx.Err() == nil {
		if err := e.o.Exposure.round(ctx, e.store); err != nil && ctx.Err() == nil {
			e.o.Log.Warn("cannot ask which ports the internet reaches", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Minute):
		}
	}
}

// ---- judging ----

// exposure lists the addresses of an organization and keeps the findings about them.
func (s *sensorRun) exposure(ctx context.Context) error {
	e := s.e
	if e.o.Exposure == nil || e.o.PublicAddresses == nil {
		return nil
	}
	err := s.every(ctx, "public addresses", exposureList, func(ctx context.Context) error {
		set, err := e.store.ExposureSettings(ctx, s.st.OrgID)
		if err != nil || !set.Enabled {
			return err
		}
		hosts, err := e.o.PublicAddresses.PublicAddresses(ctx, s.st.TenantID, s.now.Add(-osRecent))
		if err != nil {
			return err
		}
		return e.store.listExposed(ctx, s.st.OrgID, hosts, set.Addresses)
	})
	return errors.Join(err, s.every(ctx, "open ports", exposureJudge, func(ctx context.Context) error {
		set, err := e.store.ExposureSettings(ctx, s.st.OrgID)
		if err != nil || !set.Enabled {
			return err // nobody looks any more, which closes nothing
		}
		rows, err := e.store.ExposedAddresses(ctx, s.st.OrgID)
		if err != nil {
			return err
		}
		var (
			obs     []Observation
			unknown = map[string]bool{} // subjects with an address that nothing is known about now
		)
		for i := range rows {
			x := &rows[i]
			if x.AnsweredAt == nil || s.now.Sub(*x.AnsweredAt) > exposureStale {
				unknown[x.subject().ID] = true
				continue
			}
			obs = append(obs, s.exposed(x, set)...)
		}
		if err := e.store.markExploited(ctx, obs); err != nil {
			return err
		}
		for i := range obs {
			obs[i].Urgent = false // the index guesses flaws from versions
		}
		res, err := e.store.syncStatesKeeping(ctx, s.st.OrgID, SourceRules, "exposure:address", obs, func(subject string) bool { return unknown[subject] })
		if err == nil {
			e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
			e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
		}
		return err
	}))
}

func (x *ExposedAddress) subject() Subject {
	if x.HostID != "" {
		return Subject{Type: SubjectHost, ID: x.HostID, Name: x.Name}
	}
	return Subject{Type: "address", ID: x.Address.String(), Name: orDefault(x.Name, x.Address.String())}
}

// exposed makes the observations about one address. Behind a CDN the open ports are the CDN's.
func (s *sensorRun) exposed(x *ExposedAddress, set *ExposureSettings) []Observation {
	if !x.Known || slices.Contains(x.Tags, "cdn") {
		return nil
	}
	var out []Observation
	say := func(state, service, port, text string, cves []string) {
		sub := x.subject()
		e := Event{At: *x.AnsweredAt, HostID: sub.ID, HostName: sub.Name, Category: CategoryExposure,
			Fields: map[string]string{"State": state, "Service": service, "Port": port, "Address": x.Address.String()}}
		for _, o := range s.match(&e, text) {
			o.Kind, o.Scope, o.HostVerified, o.Subject = KindState, "exposure:address", nil, sub
			if len(cves) > 0 {
				o.Evidence[0].Attributes["cve"] = strings.Join(cves, " ")
			}
			out = append(out, o)
		}
	}
	day := x.AnsweredAt.UTC().Format(time.DateOnly)
	for _, p := range x.Ports {
		if slices.Contains(set.AllowedPorts, p) {
			continue
		}
		state, service := ExposedOther, "a service"
		if name := sensitivePorts[p]; name != "" {
			state, service = ExposedSensitive, name
		}
		port := strconv.Itoa(p)
		say(state, service, port, fmt.Sprintf("Shodan saw port %d of %s open from the internet (its index as of %s, which is updated about once a week)", p, x.Address, day), nil)
	}
	if len(x.CVEs) > 0 {
		shown, more := x.CVEs, ""
		if len(shown) > 10 {
			shown, more = shown[:10], fmt.Sprintf(" and %d more", len(x.CVEs)-10)
		}
		say(ExposedFlaw, "", "", fmt.Sprintf("by the versions that Shodan saw at %s on %s: %s%s", x.Address, day, strings.Join(shown, ", "), more), x.CVEs)
	}
	return out
}
