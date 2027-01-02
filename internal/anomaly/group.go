package anomaly

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

func newID() string { return uuid.NewString() }

const (
	// together is how far apart two changes may begin and still be one story.
	together = 30 * time.Minute
	// storm is how many separate stories may begin at once. More than that have one cause, even when nobody can see which.
	storm = 5
	// stormSpan is how long ago counts as at once.
	stormSpan = 15 * time.Minute
)

// rank orders what began in the same five minutes: what is below usually takes along what is above it.
func rank(a *Anomaly) int {
	return slices.Index([]string{AreaHost, AreaService, AreaWeb, AreaLog}, a.Area)*2 + map[bool]int{true: 1}[a.Direction == Down]
}

// lead puts what probably began first at the front.
func lead(members []Anomaly) {
	slices.SortStableFunc(members, func(a, b Anomaly) int {
		if c := a.StartedAt.Compare(b.StartedAt); c != 0 {
			return c
		}
		return rank(&a) - rank(&b)
	})
}

// related reports whether two changes can have one cause: the same service, the host under it, or one that calls the other.
func (r *relations) related(a, b *Anomaly) bool {
	if d := a.StartedAt.Sub(b.StartedAt); d > together || d < -together {
		return false
	}
	ka, kb := a.Key(), b.Key()
	if a.Area == AreaHost || b.Area == AreaHost {
		if a.Area != AreaHost {
			ka, a, b = kb, b, a
		}
		return a.Area == b.Area && ka == b.Key() || slices.Contains(r.hostsOf(b), ka.Name)
	}
	if ka.Name == kb.Name && (ka.Environment == kb.Environment || ka.Environment == "" || kb.Environment == "") {
		return true
	}
	return r.calls[[2]string{ka.Name, kb.Name}] || r.calls[[2]string{kb.Name, ka.Name}]
}

func (r *relations) hostsOf(a *Anomaly) []string {
	if a.Area == AreaLog {
		return a.hosts
	}
	return r.hosts[a.Key()]
}

// assign gives every new change a group: that of a story that is going on, or a new one.
func (r *relations) assign(opened []*Anomaly, active []Anomaly, now time.Time) {
	parent := make([]int, len(opened))
	for i := range parent {
		parent[i] = i
	}
	var root func(i int) int
	root = func(i int) int {
		if parent[i] != i {
			parent[i] = root(parent[i])
		}
		return parent[i]
	}
	for i := range opened {
		for j := range i {
			if r.related(opened[i], opened[j]) {
				parent[root(i)] = root(j)
			}
		}
	}
	existing := map[int]string{}
	for i, o := range opened {
		for j := range active {
			if existing[root(i)] == "" && r.related(o, &active[j]) {
				existing[root(i)] = active[j].GroupID
			}
		}
	}
	fresh, recent := map[int]bool{}, map[string]int{}
	for i := range opened {
		if existing[root(i)] == "" {
			fresh[root(i)] = true
		}
	}
	for j := range active {
		if now.Sub(active[j].DetectedAt) <= stormSpan {
			recent[active[j].GroupID]++
		}
	}
	if len(fresh) > 0 && len(fresh)+len(recent) >= storm {
		group, most := newID(), 0
		for g, n := range recent { // one that is going on already
			if n > most || n == most && g < group {
				group, most = g, n
			}
		}
		for i := range fresh {
			existing[i] = group
		}
	}
	for i, o := range opened {
		if existing[root(i)] == "" {
			existing[root(i)] = newID()
		}
		o.GroupID = existing[root(i)]
	}
}
