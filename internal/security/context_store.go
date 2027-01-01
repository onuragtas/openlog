package security

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// ClickHouseContext finds what the telemetry of a host says about an event of it. Nothing is asked of the host.
type ClickHouseContext struct{ DB *query.DB }

const (
	// contextProcessBack is how long before an event its process can have been started and still be found.
	contextProcessBack = 24 * time.Hour
	// contextLoginBack is how far back the login of a session is looked for.
	contextLoginBack  = 12 * time.Hour
	contextLoginLines = 2000
	maxProcessChain   = 6
	// contextInventory is how old the inventory may be that says which unit or container a program belongs to.
	contextInventory = 3 * time.Hour
)

// EventContext implements ContextReader. The parts do not depend on each other: what one found is returned even when another failed.
func (c ClickHouseContext) EventContext(ctx context.Context, r ContextRequest) (map[string]string, error) {
	sc, err := c.DB.Scope(r.TenantID)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	known := func(k string) string { return cmp.Or(out[k], r.Known[k]) }
	errs := []error{c.processes(ctx, sc, r, out, known), c.runsIn(ctx, sc, r, out, known), c.login(ctx, sc, r, out, known)}
	return out, errors.Join(errs...)
}

func (c ClickHouseContext) started(ctx context.Context, sc *query.Scope, host string, pid string, at time.Time) (*sensorevent.Process, error) {
	n, err := strconv.ParseUint(pid, 10, 32)
	if err != nil || n == 0 {
		return nil, nil
	}
	rows, err := sc.Query(ctx, sc.From(query.SecurityEvents).Columns("detail").
		Where("host_id = {host_id:String} AND kind = {kind:String}").Param("host_id", host).Param("kind", sensorevent.KindProcess).
		Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64}) AND timestamp <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", at.Add(-contextProcessBack).UnixNano()).Param("t_to", at.Add(time.Second).UnixNano()).
		Where("JSONExtractUInt(detail, 'pid') = {pid:UInt64}").Param("pid", n).OrderBy("timestamp DESC").Limit(1))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			detail string
			p      sensorevent.Process
		)
		if err := rows.Scan(&detail); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(detail), &p) == nil {
			return &p, nil
		}
	}
	return nil, rows.Err()
}

// processes finds how the program was started and by what.
func (c ClickHouseContext) processes(ctx context.Context, sc *query.Scope, r ContextRequest, out map[string]string, known func(string) string) error {
	if known(CtxPID) == "" || known(CtxProcess) == "" {
		return nil
	}
	parentPID, parent := known(CtxParentPID), known(CtxParent)
	if parentPID == "" { // a connection names the process that made it and nothing about it
		p, err := c.started(ctx, sc, r.HostID, known(CtxPID), r.At)
		if err != nil {
			return err
		}
		if p == nil || p.Program != known(CtxProcess) { // the number was used again
			return nil
		}
		for k, v := range processContext(p) {
			if r.Known[k] == "" {
				out[k] = v
			}
		}
		parentPID, parent = number(p.PPID), p.Parent
	}
	chain := []string{path.Base(known(CtxProcess))}
	for parent != "" && len(chain) < maxProcessChain {
		chain = append(chain, path.Base(parent))
		p, err := c.started(ctx, sc, r.HostID, parentPID, r.At)
		if err != nil {
			return err
		}
		if p == nil || p.Program != parent {
			break
		}
		parentPID, parent = number(p.PPID), p.Parent
	}
	if len(chain) > 2 { // two are the program and its parent, which are there already
		out[CtxProcessChain] = strings.Join(chain, " < ")
	}
	return nil
}

// runsIn finds the systemd unit or the container, from the last inventory of the host.
func (c ClickHouseContext) runsIn(ctx context.Context, sc *query.Scope, r ContextRequest, out map[string]string, known func(string) string) error {
	program := known(CtxProcess)
	if program == "" || known(CtxUnit) != "" {
		return nil
	}
	rows, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("snapshot_id AS snap", "data").
		Where("host_id = {host_id:String} AND category = 'process'").Param("host_id", r.HostID).
		Where("snapshot_time >= fromUnixTimestamp64Nano({t_from:Int64}) AND snapshot_time <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", r.At.Add(-contextInventory).UnixNano()).Param("t_to", r.At.Add(contextInventory).UnixNano()).
		Where("JSONExtractString(data, 'exe') = {exe:String}").Param("exe", program).OrderBy("snapshot_time DESC").Limit(200))
	if err != nil {
		return err
	}
	type item struct {
		PIDs      []uint32 `json:"pids"`
		Unit      string   `json:"systemd_unit"`
		Container string   `json:"container_id"`
	}
	var items []item
	first := ""
	for rows.Next() {
		var (
			snap, data string
			it         item
		)
		if err := rows.Scan(&snap, &data); err != nil {
			rows.Close()
			return err
		}
		if first = cmp.Or(first, snap); snap == first && json.Unmarshal([]byte(data), &it) == nil {
			items = append(items, it)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// The very process, or the only place the program runs in. With several of them it is not known which.
	pid, _ := strconv.ParseUint(known(CtxPID), 10, 32)
	i := slices.IndexFunc(items, func(x item) bool { return pid != 0 && slices.Contains(x.PIDs, uint32(pid)) })
	if i < 0 && len(items) == 1 {
		i = 0
	}
	if i < 0 {
		return nil
	}
	if items[i].Container == "" {
		if known(CtxContainer) == "" {
			out[CtxUnit] = items[i].Unit
		}
		return nil
	}
	out[CtxContainer] = items[i].Container[:min(12, len(items[i].Container))]
	return c.container(ctx, sc, r, items[i].Container, out)
}

func (c ClickHouseContext) container(ctx context.Context, sc *query.Scope, r ContextRequest, id string, out map[string]string) error {
	rows, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("data").Where("host_id = {host_id:String} AND category = 'container'").Param("host_id", r.HostID).
		Where("snapshot_time >= fromUnixTimestamp64Nano({t_from:Int64}) AND snapshot_time <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", r.At.Add(-contextInventory).UnixNano()).Param("t_to", r.At.Add(contextInventory).UnixNano()).
		Where("position(data, {id:String}) > 0").Param("id", id).OrderBy("snapshot_time DESC").Limit(1))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			data string
			x    struct {
				Name  string `json:"name"`
				Image string `json:"image"`
			}
		)
		if err := rows.Scan(&data); err != nil {
			return err
		}
		if json.Unmarshal([]byte(data), &x) == nil && x.Name != "" {
			out[CtxContainer], out[CtxImage] = strings.TrimPrefix(x.Name, "/"), x.Image
		}
	}
	return rows.Err()
}

// login finds how the user of the session got in: the last SSH login of that account before the event. With logins from several addresses
// it is not certain which session it was, so the others are named.
func (c ClickHouseContext) login(ctx context.Context, sc *query.Scope, r ContextRequest, out map[string]string, known func(string) string) error {
	user := known(CtxLoginUser)
	if user == "" && known(CtxCommandLine) != "" && known(CtxTargetUser) != "" { // sudo names who called it
		user = known(CtxUser)
	}
	if user == "" || known(CtxLoginMethod) != "" {
		return nil
	}
	logins, _, err := Logins(ctx, sc, r.HostID, r.At.Add(-contextLoginBack), r.At.Add(time.Second), contextLoginLines)
	if err != nil {
		return err
	}
	var others []string
	for _, l := range logins { // newest first
		if l.Kind != LoginAccepted || l.User != user || l.Address == "" {
			continue
		}
		if out[CtxLoginAddress] == "" {
			out[CtxLoginAddress], out[CtxLoginMethod], out[CtxLoginAt] = l.Address, acceptedMethod(l.Text), l.At.UTC().Format(time.RFC3339)
		} else if l.Address != out[CtxLoginAddress] && !slices.Contains(others, l.Address) && len(others) < 5 {
			others = append(others, l.Address)
		}
	}
	out[CtxLoginOthers] = strings.Join(others, ", ")
	return nil
}

var acceptedLine = regexp.MustCompile(`^Accepted (\S+) `)

func acceptedMethod(text string) string {
	if m := acceptedLine.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// HostsWithAddresses implements AddressOwner: the hosts whose last inventory has the address on one of their interfaces.
func (c ClickHouseContext) HostsWithAddresses(ctx context.Context, tenantID string, addresses []string) (map[string]Subject, error) {
	if len(addresses) == 0 {
		return nil, nil
	}
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	needles := make([]string, len(addresses))
	for i, a := range addresses {
		needles[i] = `"` + a + `/`
	}
	rows, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("host_id AS hid", "argMax(data, snapshot_time) AS d").
		Where("category = 'network_interface' AND snapshot_time >= fromUnixTimestamp64Nano({since:Int64})").Param("since", time.Now().Add(-24*time.Hour).UnixNano()).
		Where("multiSearchAny(data, {needles:Array(String)})").Param("needles", needles).GroupBy("hid", "item_key").OrderBy("hid").Limit(200))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, several := map[string]Subject{}, map[string]bool{}
	for rows.Next() {
		var (
			id, data string
			ifc      struct {
				Addresses []string `json:"addresses"`
			}
		)
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(data), &ifc) != nil {
			continue
		}
		for _, v := range ifc.Addresses {
			p, err := netip.ParsePrefix(v)
			if err != nil || !slices.Contains(addresses, p.Addr().String()) {
				continue
			}
			a := p.Addr().String()
			if old, ok := out[a]; ok && old.ID != id {
				several[a] = true // the bridge of a container engine has the same address on every host
			}
			out[a] = Subject{Type: SubjectHost, ID: id}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var ids []string
	for a, h := range out {
		if several[a] {
			delete(out, a)
		} else if !slices.Contains(ids, h.ID) {
			ids = append(ids, h.ID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	names, err := sc.Query(ctx, sc.From(query.Hosts).Columns("host_id AS hid", "argMax(host_name, last_seen) AS hname").Where("host_id IN {hosts:Array(String)}").Param("hosts", ids).GroupBy("hid"))
	if err != nil {
		return nil, err
	}
	defer names.Close()
	for names.Next() {
		var id, name string
		if err := names.Scan(&id, &name); err != nil {
			return nil, err
		}
		for a, h := range out {
			if h.ID == id {
				h.Name = name
				out[a] = h
			}
		}
	}
	return out, names.Err()
}
