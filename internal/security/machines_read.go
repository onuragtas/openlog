package security

import (
	"cmp"
	"context"
	"encoding/json"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
)

// Limits of one look at an organization's inventories.
const (
	// inventoryKept is how long snapshots are kept (schema 0005). A host that sent none for that long is not known to have an agent.
	inventoryKept     = 7 * 24 * time.Hour
	maxInterfacesRead = 100_000
	maxNeighborsRead  = 200_000
)

// MachineReader reads what the hosts of a tenant say about their networks.
type MachineReader interface {
	// HostNetworks returns the latest inventory of every host. truncated: there are more neighbours than are read.
	HostNetworks(ctx context.Context, tenantID string, now time.Time) (hosts []HostNetwork, truncated bool, err error)
	// LinuxHosts returns the Linux hosts that reported since then, with their names.
	LinuxHosts(ctx context.Context, tenantID string, since time.Time) ([]HostNetwork, error)
}

// ClickHouseMachines reads the inventory through the tenant-scoped query layer.
type ClickHouseMachines struct{ DB *query.DB }

// HostNetworks implements MachineReader.
func (c ClickHouseMachines) HostNetworks(ctx context.Context, tenantID string, now time.Time) ([]HostNetwork, bool, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, false, err
	}
	var out []HostNetwork
	index := map[string]int{}
	host := func(id string, at time.Time) *HostNetwork {
		i, ok := index[id]
		if !ok {
			i = len(out)
			index[id] = i
			out = append(out, HostNetwork{HostID: id, ReportedAt: at.UTC()})
		}
		return &out[i]
	}
	read := func(category string, since time.Time, limit int, each func(h *HostNetwork, data string)) (bool, error) {
		latest := sc.From(query.InventorySnapshots).Columns("host_id", "argMax(snapshot_id, snapshot_time)").GroupBy("host_id").
			Where("snapshot_time >= fromUnixTimestamp64Nano({since:Int64})").Param("since", since.UnixNano())
		rows, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("host_id", "item_key", "max(snapshot_time)", "any(data)").
			Where("category = {category:String}").Param("category", category).WhereIn("(host_id, snapshot_id)", latest).
			GroupBy("host_id", "item_key").OrderBy("host_id", "item_key").Limit(limit+1))
		if err != nil {
			return false, err
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			var (
				id, key, data string
				at            time.Time
			)
			if err := rows.Scan(&id, &key, &at, &data); err != nil {
				return false, err
			}
			if n++; n > limit {
				return true, nil
			}
			each(host(id, at), data)
		}
		return false, rows.Err()
	}
	cut, err := read("network_interface", now.Add(-inventoryKept), maxInterfacesRead, func(h *HostNetwork, data string) {
		var i HostInterface
		if json.Unmarshal([]byte(data), &i) == nil {
			h.Interfaces = append(h.Interfaces, i)
		}
	})
	if err != nil {
		return nil, false, err
	}
	if cut {
		// Not every host with an agent is known, so nothing can be said about who has none.
		return nil, false, ErrLimit
	}
	cut, err = read("network_neighbor", now.Add(-hostAddressFresh), maxNeighborsRead, func(h *HostNetwork, data string) {
		var n HostNeighbor
		if json.Unmarshal([]byte(data), &n) == nil {
			h.Neighbors = append(h.Neighbors, n)
		}
	})
	if err != nil {
		return nil, false, err
	}
	names, err := c.names(ctx, sc, "", now.Add(-inventoryKept))
	if err != nil {
		return nil, false, err
	}
	for _, h := range names {
		if i, ok := index[h.HostID]; ok {
			out[i].HostName = h.HostName
		}
	}
	return out, cut, nil
}

// LinuxHosts implements MachineReader.
func (c ClickHouseMachines) LinuxHosts(ctx context.Context, tenantID string, since time.Time) ([]HostNetwork, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	return c.names(ctx, sc, "linux", since)
}

func (c ClickHouseMachines) names(ctx context.Context, sc *query.Scope, osType string, since time.Time) ([]HostNetwork, error) {
	q := sc.From(query.Hosts).Columns("host_id", "argMax(host_name, last_seen) AS name", "max(last_seen) AS seen").GroupBy("host_id").
		Having("seen >= fromUnixTimestamp64Nano({since:Int64})").Param("since", since.UnixNano()).OrderBy("name", "host_id")
	if osType != "" {
		q = q.Where("os_type = {os:String}").Param("os", osType)
	}
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HostNetwork
	for rows.Next() {
		var h HostNetwork
		if err := rows.Scan(&h.HostID, &h.HostName, &h.ReportedAt); err != nil {
			return nil, err
		}
		h.HostName = cmp.Or(h.HostName, h.HostID)
		out = append(out, h)
	}
	return out, rows.Err()
}
