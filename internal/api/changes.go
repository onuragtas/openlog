package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/inventory"
)

// Inventory changes of a host (docs/contracts/api.md "Inventory changes", D-159): what differs between its consecutive
// inventory snapshots, recorded by internal/inventory. Everything in a row was written on the monitored host, so it is
// text and nothing else to whoever renders it.

const (
	defaultChangeRange = 7 * 24 * time.Hour
	maxChangeRows      = 1000
)

var changesList = listSpec{
	columns: map[string]string{
		"time":     "at",
		"category": "cat",
		"key":      "ikey",
		"kind":     "knd",
		// Neither the package manager nor a deployment is a usual reason, then only one of them, then both.
		"relevance": "(exby != '') + during",
	},
	sort: "time",
	asc:  map[string]bool{"category": true, "key": true, "kind": true, "relevance": true},
	// Within one snapshot, what a deployment is a usual reason for comes last.
	tiebreak: []string{"at DESC", "during", "cat", "ikey", "knd"},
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
	// DuringDeployment: one of Deployments is a usual reason for a change of this category, so it is sorted after the others. It is
	// still listed and still alerts: whoever can send spans can make a deployment appear.
	DuringDeployment bool `json:"during_deployment"`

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
		"kind AS knd", "old_data", "new_data", "explained_by AS exby", "related").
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
	found, err := hostdeploy.Find(r.Context(), sc, hostID, from.Add(-hostdeploy.Before), to.Add(hostdeploy.After))
	if err != nil {
		// The markers are a hint beside the changes, and the changes are what was asked for. Without them nothing is ranked lower.
		s.log.Warn("cannot read the deployments near inventory changes", "host_id", hostID, "err", err)
		found = nil
	}
	changeRank(q, found)
	rows, err := sc.Query(r.Context(), q)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []changeJSON{}
	for rows.Next() {
		c := changeJSON{Deployments: []changeDeployJSON{}, Related: json.RawMessage("[]")}
		var before, after, related string
		var during uint8
		if err := rows.Scan(&c.at, &c.prev, &c.Category, &c.Key, &c.Kind, &before, &after, &c.ExplainedBy, &related, &during); err != nil {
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
	nameDeployments(found, out)
	writeJSON(w, http.StatusOK, map[string]any{"host_id": hostID, "changes": out, "has_more": more})
	return nil
}

// nameDeployments puts the deployments of the host's services next to each change that happened in the window of one.
func nameDeployments(found []hostdeploy.Deployment, changes []changeJSON) {
	for i := range changes {
		c := &changes[i]
		near := hostdeploy.Near(found, c.prev, c.at)
		for _, d := range near {
			c.Deployments = append(c.Deployments, changeDeployJSON{d.Service, hostDeploymentJSON(d)})
		}
		c.DuringDeployment = hostdeploy.ExpectedAt(c.Category, near, c.prev, c.at)
	}
}

func hostDeploymentJSON(d hostdeploy.Deployment) deploymentJSON {
	return deploymentJSON{Timestamp: formatTime(d.Time), T: d.Time.UnixMilli(), ServiceNamespace: d.Namespace, Environment: d.Environment,
		Version: d.Version, PreviousVersion: d.PreviousVersion, Initial: d.Initial, Rollback: d.Rollback}
}

// changeRank is 1 for a change that a deployment is a usual reason for and that happened in the window of one, else 0. It is computed
// where the list is sorted, so that such a change is behind the others on every page and not only on the one it is on.
func changeRank(q *query.Select, found []hostdeploy.Deployment) {
	at := make([]string, 0, len(found))
	for _, d := range found {
		at = append(at, strconv.FormatInt(d.Time.UnixNano(), 10))
	}
	q.Columns("(category IN {rel_cats:Array(String)} AND arrayExists(x -> toInt64(x) >= toUnixTimestamp64Nano(previous_time) - {rel_before:Int64} "+
		"AND toInt64(x) <= toUnixTimestamp64Nano(time) + {rel_after:Int64}, {rel_at:Array(String)}) "+
		"AND toUnixTimestamp64Nano(time) - toUnixTimestamp64Nano(previous_time) <= {rel_gap:Int64}) AS during").
		Param("rel_cats", hostdeploy.ExpectedCategories()).Param("rel_at", at).
		Param("rel_before", int64(hostdeploy.Before)).Param("rel_after", int64(hostdeploy.After)).
		Param("rel_gap", int64(hostdeploy.MaxInterval))
}
