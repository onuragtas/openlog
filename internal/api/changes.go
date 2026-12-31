package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/inventory"
)

// Inventory changes of a host (docs/contracts/api.md "Inventory changes", D-159): what differs between its consecutive
// inventory snapshots, recorded by internal/inventory. Everything in a row was written on the monitored host, so it is
// text and nothing else to whoever renders it.

const (
	defaultChangeRange = 7 * 24 * time.Hour
	maxChangeRows      = 1000
	// maxChangeServices bounds the services whose deployments are looked up for a page.
	maxChangeServices = 10
	// maxChangeDeployments bounds the deployments named next to one change.
	maxChangeDeployments = 3
	// deploymentLag is how long after the snapshot a deployment's first request may come and still belong to the change.
	deploymentLag = 15 * time.Minute
)

var changesList = listSpec{
	columns: map[string]string{
		"time":     "at",
		"category": "cat",
		"key":      "ikey",
		"kind":     "knd",
	},
	sort:     "time",
	asc:      map[string]bool{"category": true, "key": true, "kind": true},
	tiebreak: []string{"at DESC", "cat", "ikey", "knd"},
	limit:    100,
	maxLimit: maxChangeRows,
}

type changeJSON struct {
	Time         string             `json:"time"`
	PreviousTime string             `json:"previous_time"`
	Category     string             `json:"category"`
	Key          string             `json:"key"`
	Kind         string             `json:"kind"`
	Old          json.RawMessage    `json:"old"`
	New          json.RawMessage    `json:"new"`
	ExplainedBy  string             `json:"explained_by"`
	Related      json.RawMessage    `json:"related"`
	Deployments  []changeDeployJSON `json:"deployments"`

	at, prev time.Time
}

type changeDeployJSON struct {
	Service string `json:"service"`
	deploymentJSON
}

func (s *Server) hostChanges(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	hostID := r.PathValue("host_id")
	if err := requireHost(r, sc, hostID); err != nil {
		return err
	}
	l, err := changesList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	params := r.URL.Query()
	from, to, err := s.timeRange(r)
	if err != nil {
		return err
	}
	if params.Get("from") == "" { // the hour other endpoints default to holds one snapshot
		from = to.Add(-defaultChangeRange)
	}
	q := sc.From(query.InventoryChanges).Final().Columns("time AS at", "previous_time AS prev", "category AS cat", "item_key AS ikey",
		"kind AS knd", "old_data", "new_data", "explained_by", "related").
		Where("host_id = {host_id:String}").Param("host_id", hostID).
		Where("time >= fromUnixTimestamp64Nano({t_from:Int64}) AND time <= fromUnixTimestamp64Nano({t_to:Int64})").
		Param("t_from", from.UnixNano()).Param("t_to", to.UnixNano()).
		OrderBy(changesList.order(l)...).Limit(l.fetch()).Offset(l.offset)
	if v := params.Get("category"); v != "" {
		if !slices.Contains(inventory.Categories, v) {
			return badRequest("category must be one of %s", strings.Join(inventory.Categories, ", "))
		}
		q.Where("category = {category:String}").Param("category", v)
	}
	if v := params.Get("kind"); v != "" {
		if !slices.Contains(inventory.Kinds, v) {
			return badRequest("kind must be one of %s", strings.Join(inventory.Kinds, ", "))
		}
		q.Where("kind = {kind:String}").Param("kind", v)
	}
	switch params.Get("explained") {
	case "":
	case "true":
		q.Where("explained_by != ''")
	case "false":
		q.Where("explained_by = ''")
	default:
		return badRequest("explained must be true or false")
	}
	if v := params.Get("q"); v != "" {
		// Also what an upgrade folded into its package, or a search for the unit would say that it never changed.
		q.Where("(positionCaseInsensitiveUTF8(item_key, {q:String}) > 0 OR positionCaseInsensitiveUTF8(related, {q:String}) > 0)").Param("q", v)
	}
	rows, err := sc.Query(r.Context(), q)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []changeJSON{}
	for rows.Next() {
		c := changeJSON{Deployments: []changeDeployJSON{}, Related: json.RawMessage("[]")}
		var before, after, related string
		if err := rows.Scan(&c.at, &c.prev, &c.Category, &c.Key, &c.Kind, &before, &after, &c.ExplainedBy, &related); err != nil {
			return err
		}
		c.Time, c.PreviousTime = formatTime(c.at), formatTime(c.prev)
		if before != "" {
			c.Old = jsonData(before)
		}
		if after != "" {
			c.New = jsonData(after)
		}
		if related != "" {
			c.Related = jsonData(related)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	out, more := page(out, l)
	if err := addDeployments(r.Context(), sc, hostID, out); err != nil {
		// The markers are a hint beside the changes, and the changes are what was asked for.
		s.log.Warn("cannot read the deployments near inventory changes", "host_id", hostID, "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"host_id": hostID, "changes": out, "has_more": more})
	return nil
}

// addDeployments names the deployments of the host's services near each change: between the snapshot before it and shortly
// after the one that shows it. They are detected from service.version (apm.md §12), so a host without APM has none.
func addDeployments(ctx context.Context, sc *query.Scope, hostID string, changes []changeJSON) error {
	if len(changes) == 0 {
		return nil
	}
	from, to := changes[0].prev, changes[0].at
	for _, c := range changes {
		if c.prev.Before(from) {
			from = c.prev
		}
		if c.at.After(to) {
			to = c.at
		}
	}
	to = to.Add(deploymentLag)
	q := sc.From(query.ApmServiceHosts).Columns("service_name", "service_namespace", "deployment_environment", "max(last_seen) AS m_last").
		Where("host_id = {host_id:String}").Param("host_id", hostID).
		GroupBy("service_name", "service_namespace", "deployment_environment").
		Having("m_last >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", from.UnixNano()).
		OrderBy("m_last DESC", "service_name", "service_namespace", "deployment_environment").Limit(maxChangeServices)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return err
	}
	var services []svcFilter
	for rows.Next() {
		var name, ns, env string
		var last time.Time
		if err := rows.Scan(&name, &ns, &env, &last); err != nil {
			rows.Close()
			return err
		}
		services = append(services, svcFilter{name: name, ns: &ns, env: &env})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, svc := range services {
		found, err := serviceDeployments(ctx, sc, svc, from, to, apm.DeploymentGap)
		if err != nil {
			return err
		}
		for _, d := range found {
			if d.Initial { // the service's first version ever seen, which is when APM was installed
				continue
			}
			for i := range changes {
				c := &changes[i]
				if at := time.UnixMilli(d.T); !at.Before(c.prev) && !at.After(c.at.Add(deploymentLag)) && len(c.Deployments) < maxChangeDeployments {
					c.Deployments = append(c.Deployments, changeDeployJSON{svc.name, d})
				}
			}
		}
	}
	return nil
}
