package security

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
)

// New listening ports (docs/contracts/security-operations.md §7, D-185). The infra agent sends its inventory as soon as the set of listening ports changes, so a new one is here
// within a minute or two. What a host has in its first week is its normal state; a host that openlog has known for longer starts with what it has now.

const (
	portEvery = 30 * time.Second
	// portFresh: an inventory is complete every hour. An older one says nothing about now.
	portFresh    = 2 * time.Hour
	portLearning = 7 * 24 * time.Hour
	portKeep     = 180 * 24 * time.Hour
	maxPortRows  = 200_000
	// highPort: above it programs take whatever is free.
	highPort = 32768
)

// States of a known port.
const (
	PortLearned  = "learned"
	PortReported = "reported"
	PortExpected = "expected"
	// PortRemoved was taken back by a person: the next time it is seen it is new, also while its host still learns.
	PortRemoved = "removed"
)

const imagePrefix = "image:"

// OpenPort is a port that other machines can reach.
type OpenPort struct {
	Protocol string
	Port     int
	// Program is the executable, or "image:<repository>" when a container publishes the port; "" = not known.
	Program   string
	Addresses []string
}

// HostPorts are the ports of one inventory.
type HostPorts struct {
	HostID string
	At     time.Time
	Ports  []OpenPort
}

// PortReader reads the listening ports of the hosts.
type PortReader interface {
	// HostPorts returns the ports of every host whose newest inventory is later than what after says (zero = any since).
	HostPorts(ctx context.Context, tenantID string, since time.Time, after map[string]time.Time) ([]HostPorts, error)
}

// ClickHousePorts reads the inventory through the tenant-scoped query layer.
type ClickHousePorts struct{ DB *query.DB }

// HostPorts implements PortReader.
func (c ClickHousePorts) HostPorts(ctx context.Context, tenantID string, since time.Time, after map[string]time.Time) ([]HostPorts, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := sc.Query(ctx, sc.From(query.InventorySnapshots).Columns("host_id AS hid", "argMax(snapshot_id, snapshot_time) AS sid", "toUnixTimestamp64Nano(max(snapshot_time)) AS at").
		Where("snapshot_time >= fromUnixTimestamp64Nano({since:Int64})").Param("since", since.UnixNano()).GroupBy("hid").OrderBy("hid").Limit(maxOSHosts))
	if err != nil {
		return nil, err
	}
	var (
		out   []HostPorts
		ids   []string
		index = map[string]int{}
	)
	for rows.Next() {
		var (
			host, snapshot string
			at             int64
		)
		if err := rows.Scan(&host, &snapshot, &at); err != nil {
			rows.Close()
			return nil, err
		}
		t := time.Unix(0, at).UTC()
		if !t.Truncate(time.Microsecond).After(after[host]) {
			continue
		}
		index[host] = len(out)
		out, ids = append(out, HostPorts{HostID: host, At: t}), append(ids, snapshot)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(out) == 0 {
		return nil, err
	}
	rows, err = sc.Query(ctx, sc.From(query.InventoryItems).Columns("host_id AS hid", "category AS cat", "item_key AS k", "any(data) AS d").
		Where("category IN ('listening_port', 'container') AND snapshot_time >= fromUnixTimestamp64Nano({since:Int64})").Param("since", since.UnixNano()).
		Where("snapshot_id IN {ids:Array(String)}").Param("ids", ids).GroupBy("hid", "cat", "k").OrderBy("hid", "cat", "k").Limit(maxPortRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	raw := make([]portItems, len(out))
	n := 0
	for rows.Next() {
		var host, category, key, data string
		if err := rows.Scan(&host, &category, &key, &data); err != nil {
			return nil, err
		}
		n++
		if i, ok := index[host]; ok {
			raw[i].add(category, data)
		}
	}
	if n == maxPortRows {
		return nil, fmt.Errorf("more than %d listening ports and containers in one organization", maxPortRows)
	}
	for i := range out {
		out[i].Ports = raw[i].open()
	}
	return out, rows.Err()
}

type listeningItem struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Name     string `json:"process_name"`
	Exe      string `json:"process_exe"`
}

type containerItem struct {
	Image string `json:"image"`
	State string `json:"state"`
	Ports []struct {
		IP       string `json:"ip"`
		Public   int    `json:"public_port"`
		Protocol string `json:"protocol"`
	} `json:"ports"`
}

// portItems are the items of one snapshot.
type portItems struct {
	sockets    []listeningItem
	containers []containerItem
}

func (p *portItems) add(category, data string) {
	switch category {
	case "listening_port":
		var x listeningItem
		if json.Unmarshal([]byte(data), &x) == nil {
			p.sockets = append(p.sockets, x)
		}
	case "container":
		var x containerItem
		if json.Unmarshal([]byte(data), &x) == nil && x.State == "running" {
			p.containers = append(p.containers, x)
		}
	}
}

// imageRepository is the image without its tag and digest: a new version of it is the same service.
func imageRepository(image string) string {
	image, _, _ = strings.Cut(image, "@")
	if i := strings.LastIndexByte(image, ':'); i > strings.LastIndexByte(image, '/') {
		image = image[:i]
	}
	return image
}

// reachable reports an address that other machines can connect to.
func reachable(address string) bool {
	if address == "" || address == "*" {
		return true
	}
	a, err := netip.ParseAddr(strings.Trim(address, "[]"))
	return err == nil && !a.Unmap().WithZone("").IsLoopback()
}

// clientPorts are UDP ports that a client of DHCP or mDNS holds, and nobody serves on.
var clientPorts = []int{68, 546, 5353}

// open folds the sockets and the published ports of a host into what other machines can reach. Docker's proxy has the socket of a published port; without the proxy there is
// no socket at all, and only the container says so.
func (p *portItems) open() []OpenPort {
	type key struct {
		protocol string
		port     int
		program  string
	}
	found := map[key]*OpenPort{}
	add := func(protocol string, port int, program, address string) {
		if protocol != "tcp" && protocol != "udp" || port < 1 || port > 65535 || !reachable(address) || protocol == "udp" && (port >= highPort || slices.Contains(clientPorts, port)) {
			return
		}
		k := key{protocol, port, program}
		if found[k] == nil {
			found[k] = &OpenPort{Protocol: protocol, Port: port, Program: program}
		}
		if address = orDefault(strings.Trim(address, "[]"), "0.0.0.0"); !slices.Contains(found[k].Addresses, address) {
			found[k].Addresses = append(found[k].Addresses, address)
		}
	}
	published := map[string]bool{}
	for _, c := range p.containers {
		for _, x := range c.Ports {
			if x.Public == 0 {
				continue
			}
			protocol := orDefault(x.Protocol, "tcp")
			published[protocol+strconv.Itoa(x.Public)] = true
			add(protocol, x.Public, imagePrefix+imageRepository(c.Image), x.IP)
		}
	}
	for _, s := range p.sockets {
		program := orDefault(s.Exe, s.Name)
		if strings.HasSuffix(program, "/docker-proxy") || program == "docker-proxy" {
			if published[s.Protocol+strconv.Itoa(s.Port)] {
				continue
			}
		}
		add(s.Protocol, s.Port, program, s.Address)
	}
	out := make([]OpenPort, 0, len(found))
	for _, x := range found {
		slices.Sort(x.Addresses)
		out = append(out, *x)
	}
	slices.SortFunc(out, func(a, b OpenPort) int {
		return strings.Compare(fmt.Sprintf("%s %05d %s", a.Protocol, a.Port, a.Program), fmt.Sprintf("%s %05d %s", b.Protocol, b.Port, b.Program))
	})
	return out
}

var digits = regexp.MustCompile(`\d+(?:\.\d+)*`)

// stableProgram is a path without the numbers in it: /usr/lib/postgresql/17/bin/postgres stays the same program after an upgrade, as does a release in a directory with its
// date. Where anybody can write, a name is no more than itself.
func stableProgram(program string) string {
	for _, dir := range []string{"/tmp/", "/var/tmp/", "/dev/shm/", "/run/user/"} {
		if strings.HasPrefix(program, dir) {
			return program
		}
	}
	return digits.ReplaceAllString(program, "#")
}

// knownPort is a row of security_ports.
type knownPort struct {
	host, protocol string
	port           int
	program        string
}

func (x *OpenPort) known(host string) knownPort {
	k := knownPort{host, x.Protocol, x.Port, Clean(stableProgram(x.Program), 600)}
	if k.port >= highPort {
		k.port = 0
	}
	return k
}

// label is the item of the finding.
func (k knownPort) label(program string) string {
	port := strconv.Itoa(k.port)
	if k.port == 0 {
		port = "above " + strconv.Itoa(highPort-1)
	}
	who := "an unknown program"
	if image, ok := strings.CutPrefix(program, imagePrefix); ok {
		who = "a container of " + image
	} else if program != "" {
		who = program
	}
	return k.protocol + " " + port + " by " + who
}

// newPorts keeps one finding per port that is new and open. Only hosts with a new inventory are looked at.
func (s *sensorRun) newPorts(ctx context.Context) error {
	e := s.e
	if e.o.Ports == nil {
		return nil
	}
	e.mu.Lock()
	due := s.now.Sub(e.portsAt[s.st.OrgID]) >= portEvery
	e.mu.Unlock()
	if !due {
		return nil
	}
	org := s.st.OrgID
	after, since, err := e.store.portHosts(ctx, org)
	if err != nil {
		return err
	}
	ends, err := e.store.learningEnds(ctx, org)
	if err != nil {
		return err
	}
	list, err := e.o.Ports.HostPorts(ctx, s.st.TenantID, s.now.Add(-portFresh), after)
	if err != nil {
		return err
	}
	names, err := e.store.hostNames(ctx, org)
	if err != nil {
		return err
	}
	for _, h := range list {
		if err := s.hostPorts(ctx, h, names[h.HostID], since, ends); err != nil {
			return fmt.Errorf("ports of %s: %w", h.HostID, err)
		}
	}
	e.mu.Lock()
	e.portsAt[org] = s.now
	e.mu.Unlock()
	return nil
}

func (s *sensorRun) hostPorts(ctx context.Context, h HostPorts, name string, known map[string]time.Time, ends learningEnds) error {
	store, org := s.e.store, s.st.OrgID
	since, ok := known[h.HostID]
	if !ok {
		var err error
		if since, err = store.hostKnownSince(ctx, org, h.HostID); err != nil {
			return err
		}
		if since.IsZero() {
			since = s.now
		}
	}
	// What a host has when it is looked at for the first time is normal, however long openlog has known it.
	until, _ := ends.until(RuleNewPort, h.HostID, since, portLearning)
	learns := !ok || !h.At.After(until)
	ports, err := store.knownPorts(ctx, org, h.HostID)
	if err != nil {
		return err
	}
	// A program whose owner could not be read this time, or the time before, is the one that was there.
	state := func(k knownPort) string {
		if st, ok := ports[k]; ok {
			return st
		}
		for x, st := range ports {
			if x.protocol == k.protocol && x.port == k.port && k.port != 0 && (x.program == "" || k.program == "") {
				return st
			}
		}
		return ""
	}
	save := map[knownPort]string{}
	var obs []Observation
	for i := range h.Ports {
		p := &h.Ports[i]
		k := p.known("")
		st := state(k)
		first := st == ""
		if first {
			st = PortReported
			if learns {
				st = PortLearned
			}
		} else if st == PortRemoved {
			st, first = PortReported, true
		}
		save[k] = st
		if st != PortReported {
			continue
		}
		reason := "program"
		if strings.HasPrefix(p.Program, imagePrefix) {
			reason = "container"
		}
		x := hostState{host: h.HostID, name: name, reason: reason, detail: k.label(p.Program), at: s.now,
			text: fmt.Sprintf("%s port %d is open on %s, by %s", p.Protocol, p.Port, strings.Join(p.Addresses, ", "), orDefault(strings.TrimPrefix(p.Program, imagePrefix), "a program that could not be read"))}
		ev := x.event(StateNewPort)
		for _, o := range s.match(&ev, x.text) {
			o.Kind, o.Scope, o.HostVerified = KindState, "host-state:"+StateNewPort, nil
			// A service that is restarted closes its port and opens it again; people are told once.
			o.Urgent = first
			obs = append(obs, o)
		}
	}
	res, err := store.syncHostStates(ctx, org, "host-state:"+StateNewPort, []string{h.HostID}, false, obs)
	if err != nil {
		return err
	}
	s.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
	s.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	// After the findings: a crash in between tells people twice, which is better than not at all.
	return store.savePorts(ctx, org, h, since, save, s.now)
}

func (s *Store) portHosts(ctx context.Context, orgID string) (after, since map[string]time.Time, err error) {
	rows, err := s.pool.Query(ctx, `SELECT host_id, snapshot_at, learning_since FROM security_port_hosts WHERE org_id = $1`, orgID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	after, since = map[string]time.Time{}, map[string]time.Time{}
	for rows.Next() {
		var (
			id       string
			at, from time.Time
		)
		if err := rows.Scan(&id, &at, &from); err != nil {
			return nil, nil, err
		}
		after[id], since[id] = at.UTC(), from.UTC()
	}
	return after, since, rows.Err()
}

// hostKnownSince is when the agent of a host was first heard of; zero = not known.
func (s *Store) hostKnownSince(ctx context.Context, orgID, host string) (time.Time, error) {
	var at *time.Time
	err := s.pool.QueryRow(ctx, `SELECT (SELECT first_seen_at FROM agent_hosts WHERE org_id = $1 AND host_id = $2)`, orgID, host).Scan(&at)
	if err != nil || at == nil {
		return time.Time{}, err
	}
	return at.UTC(), nil
}

// knownPorts are those of a host and those expected on every host. The host is left out of the keys.
func (s *Store) knownPorts(ctx context.Context, orgID, host string) (map[knownPort]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT protocol, port, program, state FROM security_ports WHERE org_id = $1 AND host_id IN ($2, '') ORDER BY state = 'expected'`, orgID, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[knownPort]string{}
	for rows.Next() {
		var (
			k  knownPort
			st string
		)
		if err := rows.Scan(&k.protocol, &k.port, &k.program, &st); err != nil {
			return nil, err
		}
		out[k] = st // expected comes last and wins
	}
	return out, rows.Err()
}

func (s *Store) savePorts(ctx context.Context, orgID string, h HostPorts, since time.Time, save map[knownPort]string, now time.Time) error {
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO security_port_hosts (org_id, host_id, learning_since, snapshot_at) VALUES ($1, $2, $3, $4) ON CONFLICT (org_id, host_id) DO UPDATE SET snapshot_at = EXCLUDED.snapshot_at`,
		orgID, h.HostID, since, h.At)
	for k, st := range save {
		if st == PortExpected { // written by a person, for this host or for all
			b.Queue(`UPDATE security_ports SET last_seen = $6 WHERE org_id = $1 AND host_id IN ($2, '') AND protocol = $3 AND port = $4 AND program = $5`, orgID, h.HostID, k.protocol, k.port, k.program, now)
			continue
		}
		b.Queue(`INSERT INTO security_ports AS x (org_id, host_id, protocol, port, program, state, first_seen, last_seen) VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
			ON CONFLICT (org_id, host_id, protocol, port, program) DO UPDATE SET last_seen = EXCLUDED.last_seen,
				state = CASE WHEN x.state = 'removed' AND EXCLUDED.state = 'reported' THEN 'reported' ELSE x.state END`, orgID, h.HostID, k.protocol, k.port, k.program, st, now)
	}
	return s.pool.SendBatch(ctx, b).Close()
}
