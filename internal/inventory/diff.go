// Package inventory records what changed on a host by comparing its consecutive inventory snapshots (D-159).
//
// Layout: normalize.go (which fields of an item count), packages.go (which package something belongs to), diff.go (two
// snapshots to a list of changes), differ.go (the leader task that finds the snapshots to compare), writer.go.
package inventory

import (
	"encoding/json"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"
)

// Kinds of change.
const (
	KindAdded   = "added"
	KindRemoved = "removed"
	KindChanged = "changed"
)

// Kinds lists them in the order they are shown.
var Kinds = []string{KindAdded, KindRemoved, KindChanged}

// RawItem is an item in either or both of two snapshots, as stored.
type RawItem struct {
	Category, Key string
	Old, New      string
	InOld, InNew  bool
}

// Change is one row of inventory_changes.
type Change struct {
	TenantID, HostID   string
	Time, PreviousTime time.Time
	Category, Key      string
	Kind               string
	Old, New           string // JSON, "" where the item does not exist
	// ExplainedBy is the key of the package item behind the change, "" when none is.
	ExplainedBy string
	// Related are the changes folded into a package upgrade.
	Related    []Related
	RecordedAt time.Time
}

// Related is a change that is part of a package upgrade.
type Related struct {
	Category string          `json:"category"`
	Key      string          `json:"key"`
	Kind     string          `json:"kind"`
	Old      json.RawMessage `json:"old,omitempty"`
	New      json.RawMessage `json:"new,omitempty"`
}

// Diff turns the items of two snapshots into changes. It is a pure function of its input and orders its output, so that
// comparing the same snapshots twice gives the same rows. For the categories in WholeCategories it must be given every
// item, for the others those that differ are enough.
func Diff(items []RawItem) []Change {
	type side struct{ old, new []item }
	byCategory := map[string]map[string]*side{}
	groups := map[string]*[2]bool{} // category + group: present in old, in new
	for _, r := range items {
		add := func(data string, isNew bool) {
			it, ok := normalize(r.Category, r.Key, data)
			if !ok {
				return
			}
			m := byCategory[r.Category]
			if m == nil {
				m = map[string]*side{}
				byCategory[r.Category] = m
			}
			s := m[it.key]
			if s == nil {
				s = &side{}
				m[it.key] = s
			}
			i := 0
			if isNew {
				i, s.new = 1, append(s.new, it)
			} else {
				s.old = append(s.old, it)
			}
			if it.group != "" {
				g := groups[r.Category+"\x00"+it.group]
				if g == nil {
					g = &[2]bool{}
					groups[r.Category+"\x00"+it.group] = g
				}
				g[i] = true
			}
		}
		if r.InOld {
			add(r.Old, false)
		}
		if r.InNew {
			add(r.New, true)
		}
	}

	var out []Change
	for category, keys := range byCategory {
		var added, removed []item
		for key, s := range keys {
			switch {
			case len(s.old) == 0:
				added = append(added, first(s.new))
			case len(s.new) == 0:
				removed = append(removed, first(s.old))
			default:
				if from, to, ok := changed(s.old, s.new); ok {
					out = append(out, Change{Category: category, Key: key, Kind: KindChanged, Old: from.json(), New: to.json()})
				}
			}
		}
		added, removed = cancelMoves(added, removed, func(group string) bool {
			g := groups[category+"\x00"+group]
			return g != nil && g[0] && g[1]
		})
		for _, it := range added {
			out = append(out, Change{Category: category, Key: it.key, Kind: KindAdded, New: it.json()})
		}
		for _, it := range removed {
			out = append(out, Change{Category: category, Key: it.key, Kind: KindRemoved, Old: it.json()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i], out[j]) })
	return explain(out)
}

func less(a, b Change) bool {
	if a.Category != b.Category {
		return a.Category < b.Category
	}
	if a.Key != b.Key {
		return a.Key < b.Key
	}
	return a.Kind < b.Kind
}

// first picks the item that stands for several with one key, the same one every time.
func first(items []item) item {
	best := items[0]
	for _, it := range items[1:] {
		if it.json() < best.json() {
			best = it
		}
	}
	return best
}

// changed reports the new form of an item that no old form equals. Several items share a key when a role has replicas;
// one that only lost a replica has not changed.
func changed(old, new []item) (item, item, bool) {
	var fresh []item
	for _, n := range new {
		if n.silent || slices.ContainsFunc(old, func(o item) bool { return o.silent || same(o, n) }) {
			continue
		}
		fresh = append(fresh, n)
	}
	if len(fresh) == 0 {
		return item{}, item{}, false
	}
	return first(old), first(fresh), true
}

func same(a, b item) bool {
	skip := func(f string) bool { return slices.Contains(a.unsure, f) || slices.Contains(b.unsure, f) }
	for f, v := range a.data {
		if !skip(f) && !reflect.DeepEqual(v, b.data[f]) {
			return false
		}
	}
	for f, v := range b.data {
		if _, ok := a.data[f]; !ok && !skip(f) && v != nil {
			return false
		}
	}
	return true
}

func (it item) json() string {
	b, err := json.Marshal(it.data) // sorted keys
	if err != nil {
		return "{}"
	}
	return string(b)
}

// cancelMoves drops what only got another name: within a group, one that came and one that went are the same thing (a
// daemon whose random port is another one after a restart).
func cancelMoves(added, removed []item, inBoth func(group string) bool) (a, r []item) {
	sort.Slice(added, func(i, j int) bool { return added[i].key < added[j].key })
	sort.Slice(removed, func(i, j int) bool { return removed[i].key < removed[j].key })
	gone := map[string]int{}
	for _, it := range removed {
		if it.group != "" {
			gone[it.group]++
		}
	}
	cancelled := map[string]int{}
	for _, it := range added {
		switch {
		case it.silent, it.group != "" && it.anyInGroup && inBoth(it.group):
		case it.group != "" && gone[it.group] > cancelled[it.group]:
			cancelled[it.group]++
		default:
			a = append(a, it)
		}
	}
	for _, it := range removed {
		switch {
		case it.silent, it.group != "" && it.anyInGroup && inBoth(it.group):
		case it.group != "" && cancelled[it.group] > 0:
			cancelled[it.group]--
		default:
			r = append(r, it)
		}
	}
	return a, r
}

// explain ties changes to the packages that changed at the same time, and folds the parts of an upgrade into its row.
//
// Only an upgrade folds. A first installation keeps its unit, user and port as rows of their own, because "a new service
// is running here" is exactly what a person or an alert rule looks for, and so does a new port or user whatever caused it.
func explain(changes []Change) []Change {
	pkgs := map[string]int{} // package name -> index
	var names []string
	for i, c := range changes {
		if c.Category != "package" {
			continue
		}
		changes[i].ExplainedBy = c.Key
		_, name, ok := strings.Cut(c.Key, ":")
		if !ok {
			name = c.Key
		}
		if _, dup := pkgs[name]; !dup {
			names = append(names, name)
		}
		pkgs[name] = i
	}
	if len(names) == 0 {
		return changes
	}
	folded := make([]bool, len(changes))
	for i := range changes {
		c := &changes[i]
		if c.Category == "package" {
			continue
		}
		owner := ownerOf(*c, names, func(name string) string { return changes[pkgs[name]].Kind })
		if owner == "" {
			continue
		}
		pkg := &changes[pkgs[owner]]
		c.ExplainedBy = pkg.Key
		if pkg.Kind == KindChanged && (c.Category == "systemd_unit" || c.Category == "os" ||
			c.Category == "discovered_service" && c.Kind == KindChanged) {
			pkg.Related = append(pkg.Related, Related{Category: c.Category, Key: c.Key, Kind: c.Kind,
				Old: json.RawMessage(c.Old), New: json.RawMessage(c.New)})
			folded[i] = true
		}
	}
	out := changes[:0]
	for i, c := range changes {
		if !folded[i] {
			out = append(out, c)
		}
	}
	return out
}

// ownerOf returns the changed package that explains a change, or "" when nothing certain does.
func ownerOf(c Change, names []string, kindOf func(string) string) string {
	data := c.New
	if data == "" {
		data = c.Old
	}
	var m map[string]any
	if json.Unmarshal([]byte(data), &m) != nil {
		return ""
	}
	longest := func(ok func(name string) bool) string {
		best := ""
		for _, n := range names {
			if ok(n) && len(n) > len(best) {
				best = n
			}
		}
		return best
	}
	switch c.Category {
	case "systemd_unit":
		// A package ships its units in the vendor directories. One in /etc was written there by someone.
		p := str(m, "path")
		if !strings.HasPrefix(p, "/usr/lib/systemd/") && !strings.HasPrefix(p, "/lib/systemd/") {
			return ""
		}
		return packageForUnit(names, c.Key, str(m, "exec_start"))
	case "os":
		var old map[string]any
		_ = json.Unmarshal([]byte(c.Old), &old)
		if !reflect.DeepEqual(old["hostname"], m["hostname"]) || !reflect.DeepEqual(old["arch"], m["arch"]) || old["id"] != m["id"] {
			return ""
		}
		return longest(osPackage.MatchString)
	case "discovered_service":
		list, _ := m["packages"].([]any)
		return longest(func(n string) bool { return slices.Contains(list, any(n)) })
	case "user":
		// A package's own account: a system uid, created with the package.
		if uid, ok := m["uid"].(float64); !ok || uid == 0 || uid >= 1000 {
			return ""
		}
		return longest(func(n string) bool { return kindOf(n) == c.Kind && shipsFor(n, c.Key) })
	case "listening_port":
		return longest(func(n string) bool { return PackageRunsExe(n, str(m, "process_exe")) })
	}
	return ""
}
