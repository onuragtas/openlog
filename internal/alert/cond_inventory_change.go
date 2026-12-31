package alert

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/inventory"
)

// TypeInventoryChange fires when the inventory of a host changes (§2.13, D-159).
const TypeInventoryChange = "inventory_change"

type inventoryChangeType struct{}

func (inventoryChangeType) Name() string              { return TypeInventoryChange }
func (inventoryChangeType) Available() bool           { return true }
func (inventoryChangeType) UnavailableReason() string { return "" }
func (inventoryChangeType) DefaultInterval() int      { return 60 }

// InventoryChangeCondition is an inventory change condition (§2.13). The differences are already recorded in
// inventory_changes, so unlike a discovery condition it has no earlier period to compare with.
type InventoryChangeCondition struct {
	Category string `json:"category"`
	// KeyPattern matches the item key: "*" is any text, and without one the pattern may be anywhere in the key.
	KeyPattern string   `json:"key_pattern"`
	Kinds      []string `json:"kinds"`
	// UnexplainedOnly leaves out what a package installation, upgrade or removal explains.
	UnexplainedOnly bool     `json:"unexplained_only"`
	Filters         []Filter `json:"filters"`
	WindowSeconds   int      `json:"window_seconds"`
}

func (inventoryChangeType) Parse(raw json.RawMessage) (Condition, error) {
	var c InventoryChangeCondition
	if err := decodeStrict(raw, &c); err != nil {
		return nil, err
	}
	if !slices.Contains(inventory.Categories, c.Category) {
		return nil, invalid("category", "must be one of %s", strings.Join(inventory.Categories, ", "))
	}
	if len(c.KeyPattern) > maxValueBytes {
		return nil, invalid("key_pattern", "at most %d bytes", maxValueBytes)
	}
	if len(c.Kinds) == 0 {
		c.Kinds = slices.Clone(inventory.Kinds)
	}
	kinds := []string{}
	for _, k := range inventory.Kinds { // in one order and once each, so that equal conditions are equal
		if slices.Contains(c.Kinds, k) {
			kinds = append(kinds, k)
		}
	}
	for i, k := range c.Kinds {
		if !slices.Contains(inventory.Kinds, k) {
			return nil, invalid(fmt.Sprintf("kinds[%d]", i), "must be one of %s", strings.Join(inventory.Kinds, ", "))
		}
	}
	c.Kinds = kinds
	if err := validateWindow("window_seconds", &c.WindowSeconds, 900, 300, 86400); err != nil {
		return nil, err
	}
	var err error
	if c.Filters, err = validateFilters(c.Filters, hostTableCols); err != nil {
		return nil, err
	}
	return c, nil
}

func (c InventoryChangeCondition) Judge() Judge {
	return Judge{Operator: "gte", Threshold: 1, Recovery: 1}
}
func (c InventoryChangeCondition) Window() time.Duration {
	return time.Duration(c.WindowSeconds) * time.Second
}
func (c InventoryChangeCondition) IgnoresFor() bool { return true }

// Missing: a change is over when it leaves the window; nothing recovers.
func (c InventoryChangeCondition) Missing() string { return "expire" }

func (c InventoryChangeCondition) Summary(s Sample, _ string) string {
	host := s.Labels["host.name"]
	if host == "" {
		host = s.Labels["host.id"]
	}
	what := strings.ReplaceAll(c.Category, "_", " ")
	if s.Labels["item"] == "" { // too many to name, see grouped
		return fmt.Sprintf("%s %s changes on %s", formatValue(s.Value), what, host)
	}
	return fmt.Sprintf("%s %s %s on %s", what, s.Labels["item"], s.Labels["change"], host)
}

// like turns the pattern into a LIKE expression. "_" and "%" are ordinary characters of unit and package names.
func (c InventoryChangeCondition) like() string {
	p := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(c.KeyPattern)
	if !strings.Contains(p, "*") {
		return "%" + p + "%"
	}
	return strings.ReplaceAll(p, "*", "%")
}

type changeKey struct{ host, item, kind string }

// fetch counts the changes recorded in [origin, origin + n*step) per change and bucket. It goes by when a change was
// recorded and not by the time of its snapshot: one found late, after an outage or from an agent that was offline, would
// otherwise be older than every window by the time a rule could see it.
func (c InventoryChangeCondition) fetch(ctx context.Context, sc *query.Scope, origin time.Time, step time.Duration, n int, lim Limits) (map[changeKey][]float64, error) {
	// One row per change. Comparing two snapshots again writes it again, a little later: the last one is what stays.
	inner := sc.From(query.InventoryChanges).
		Columns("host_id", "item_key", "kind", "time", "toDateTime64(max(recorded_at), 9, 'UTC') AS at").
		Where("category = {category:String}").Param("category", c.Category).
		Where("has({kinds:Array(String)}, kind)").Param("kinds", c.Kinds).
		GroupBy("host_id", "item_key", "kind", "time")
	tsRange(inner, "recorded_at", origin, origin.Add(time.Duration(n)*step))
	if c.KeyPattern != "" {
		inner.Where("item_key ILIKE {key_pattern:String}").Param("key_pattern", c.like())
	}
	if c.UnexplainedOnly {
		inner.Where("explained_by = ''")
	}
	DiscoveryCondition{Filters: c.Filters}.hostFilter(sc, inner)
	q := sc.FromSub(inner)
	b := bucketExpr(q, "at", origin, step)
	q.Columns("host_id", "item_key", "kind", b+" AS bk", "toFloat64(count()) AS n").
		GroupBy("host_id", "item_key", "kind", "bk").OrderBy("host_id", "item_key", "kind", "bk").Limit(lim.MaxRows + 1)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[changeKey][]float64{}
	for count := 1; rows.Next(); count++ {
		if count > lim.MaxRows {
			return nil, &LimitError{Msg: fmt.Sprintf("the condition matches more than %d inventory changes; add filters or a key pattern", lim.MaxRows)}
		}
		var k changeKey
		var bk int64
		var v float64
		if err := rows.Scan(&k.host, &k.item, &k.kind, &bk, &v); err != nil {
			return nil, err
		}
		if out[k] == nil {
			out[k] = make([]float64, n)
		}
		if bk >= 0 && bk < int64(n) {
			out[k][bk] += v
		}
	}
	return out, rows.Err()
}

// grouped sums the changes per host when there are more than an evaluation may have series. A distribution upgrade of a
// whole fleet is exactly when this rule must say something, and an error says nothing.
func grouped(changes map[changeKey][]float64, maxSeries int) map[changeKey][]float64 {
	if len(changes) <= maxSeries {
		return changes
	}
	out := map[changeKey][]float64{}
	for k, vs := range changes {
		host := changeKey{host: k.host}
		if out[host] == nil {
			out[host] = make([]float64, len(vs))
		}
		for i, v := range vs {
			out[host][i] += v
		}
	}
	return out
}

func (c InventoryChangeCondition) names(ctx context.Context, sc *query.Scope, changes map[changeKey][]float64) (map[string]string, error) {
	var ids []string
	seen := map[string]bool{}
	for k := range changes {
		if !seen[k.host] {
			seen[k.host] = true
			ids = append(ids, k.host)
		}
	}
	slices.Sort(ids)
	return DiscoveryCondition{}.hostNames(ctx, sc, ids)
}

func (c InventoryChangeCondition) labels(k changeKey, names map[string]string) (string, map[string]string) {
	labels := map[string]string{"host.id": k.host, "host.name": names[k.host], "category": c.Category}
	if k.item == "" {
		return seriesKey([]dim{{label: "host.id"}}, []string{k.host}), labels
	}
	labels["item"], labels["change"] = k.item, k.kind
	return seriesKey([]dim{{label: "host.id"}, {label: "item"}, {label: "change"}}, []string{k.host, k.item, k.kind}), labels
}

func (c InventoryChangeCondition) Evaluate(ctx context.Context, sc *query.Scope, end time.Time, lim Limits) (*EvalResult, error) {
	lim = lim.withDefaults()
	changes, err := c.fetch(ctx, sc, end.Add(-c.Window()), c.Window(), 1, lim)
	if err != nil {
		return nil, err
	}
	changes = grouped(changes, lim.MaxSeries)
	names, err := c.names(ctx, sc, changes)
	if err != nil {
		return nil, err
	}
	res := &EvalResult{}
	for k, vs := range changes {
		key, labels := c.labels(k, names)
		res.Samples = append(res.Samples, Sample{Key: key, Labels: labels, Value: vs[0]})
	}
	slices.SortFunc(res.Samples, func(a, b Sample) int { return strings.Compare(a.Key, b.Key) })
	return res, nil
}

func (c InventoryChangeCondition) Range(ctx context.Context, sc *query.Scope, from, to time.Time, step time.Duration, lim Limits) (*RangeResult, error) {
	lim = lim.withDefaults()
	ends := rangeEnds(from, to, step)
	w := int(ceilDiv(int64(c.Window()), int64(step)))
	changes, err := c.fetch(ctx, sc, from.Add(-time.Duration(w)*step), step, w+len(ends), lim)
	if err != nil {
		return nil, err
	}
	names, err := c.names(ctx, sc, changes)
	if err != nil {
		return nil, err
	}
	res := &RangeResult{Ends: ends, Approximate: true}
	for k, buckets := range changes {
		key, labels := c.labels(k, names)
		rs := RangeSeries{Key: key, Labels: labels, Values: nanSlice(len(ends))}
		for i := range ends {
			sum := 0.0
			for _, v := range buckets[i+1 : i+1+w] {
				sum += v
			}
			if sum > 0 {
				rs.Values[i] = sum
			}
		}
		res.Series = append(res.Series, rs)
	}
	sortSeries(res.Series)
	if len(res.Series) > lim.MaxSeries {
		res.Series, res.Truncated = res.Series[:lim.MaxSeries], true
	}
	return res, nil
}
