package api

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/security"
)

// What needs somebody, in one ranked list without doubles (overview.go).

const (
	// maxOverviewItems bounds each of the two lists; the consoles show the first six and the rest on demand.
	maxOverviewItems = 30
	// overviewGroupOver: more lines of a kind than this become one line that counts them. Incidents are only joined by rule.
	overviewGroupOver = 2
	// deploymentExplains is how long after a deployment something that begins may be because of it.
	deploymentExplains = 30 * time.Minute
	// diskHistory is how far back a disk is looked at, diskHistoryMin the hours it needs, diskFullSoon when a full disk is worth a line.
	diskHistory    = 7 * 24 * time.Hour
	diskHistoryMin = 24
	diskFullSoon   = 7 * 24 * time.Hour
	// diskForecastMax: what is further away is not a forecast any more.
	diskForecastMax = 60 * 24 * time.Hour
	// diskFullNow is the used share that needs somebody even when it does not grow.
	diskFullNow = 0.95
	// sloUsedUp is the used share of an error budget from which on it is worth a line.
	sloUsedUp = 0.75
)

// ---- forecast ----

type diskPoint struct {
	At   time.Time
	Used float64
}

// diskFullAt is when a disk reaches 100 % if it goes on as in points, nil when that cannot be said: too short a history, no growth, or a use
// that goes up and down. It is a straight line by least squares, drawn from what is used now.
func diskFullAt(points []diskPoint, used float64, now time.Time) *time.Time {
	if len(points) < diskHistoryMin {
		return nil
	}
	n := float64(len(points))
	var sx, sy, sxx, sxy, syy float64
	for _, p := range points {
		x, y := p.At.Sub(now).Hours(), p.Used
		sx, sy, sxx, sxy, syy = sx+x, sy+y, sxx+x*x, sxy+x*y, syy+y*y
	}
	vx, vy := n*sxx-sx*sx, n*syy-sy*sy
	if vx <= 0 || vy <= 0 {
		return nil
	}
	slope, correlation := (n*sxy-sx*sy)/vx, (n*sxy-sx*sy)/math.Sqrt(vx*vy)
	if slope <= 0 || correlation < 0.8 {
		return nil
	}
	hours := max(0, 1-used) / slope
	if hours > diskForecastMax.Hours() {
		return nil
	}
	at := now.Add(time.Duration(hours * float64(time.Hour))).Truncate(time.Minute)
	return &at
}

// ---- items ----

type overviewDeployJSON struct {
	Service         string `json:"service"`
	Version         string `json:"version"`
	PreviousVersion string `json:"previous_version"`
	At              string `json:"at"`
}

// overviewItemJSON is a line of "first these". Kind says which fields are set; the consoles make the sentence and the link.
type overviewItemJSON struct {
	// Kind is incident, anomaly, attack, finding, host_silent, disk, check, job, backup or slo.
	Kind     string `json:"kind"`
	Severity string `json:"severity"` // critical or warning
	ID       string `json:"id"`
	Name     string `json:"name"`
	// Count is how many things the line stands for; with more than one, Names are some of them and ID is empty.
	Count int      `json:"count"`
	Names []string `json:"names"`
	Since *string  `json:"since"`
	// Reason says more about a check, a job or a backup: its error, or late, failed, missed, restore_test.
	Reason string `json:"reason"`
	RuleID string `json:"rule_id"`
	Title  string `json:"title"`
	HostID string `json:"host_id"`
	Mount  string `json:"mountpoint"`
	// Value is the used share of a disk or of an error budget.
	Value   *float64 `json:"value"`
	FullAt  *string  `json:"full_at"`
	DueAt   *string  `json:"due_at"`
	Overdue bool     `json:"overdue"`
	// TakenBy: somebody works on it, or it is muted ("" then). It is still listed, last, and not counted.
	Taken      bool                `json:"taken"`
	TakenBy    string              `json:"taken_by"`
	Incident   *alertIncidentJSON  `json:"incident"`
	Anomaly    *overviewAnomalyRef `json:"anomaly"`
	Deployment *overviewDeployJSON `json:"deployment"`

	since time.Time
	rank  int
	group string
}

// overviewAnomalyRef is an entry of GET /anomalies as that answered it.
type overviewAnomalyRef struct{ raw []byte }

func (a *overviewAnomalyRef) MarshalJSON() ([]byte, error) { return a.raw, nil }

type overviewFirstJSON struct {
	State string `json:"state"`
	// Total is the number of lines there are, Items the first of them.
	Total int                `json:"total"`
	Items []overviewItemJSON `json:"items"`
}

// overviewFacts is everything the list is made of. What was not read, or may not be seen, is empty.
type overviewFacts struct {
	now         time.Time
	incidents   []alert.Incident
	anomalies   []overviewAnomaly
	deployments overviewDeployments
	hosts       []overviewHost
	disks       []overviewDisk
	security    overviewSecurity
	checks      []overviewItemJSON // already lines: kind check, job, slo, backup
}

// explain finds the last deployment shortly before t, of the service or of one that runs on the host.
func (d overviewDeployments) explain(service, host string, t time.Time) *overviewDeployJSON {
	var best *hostdeploy.Deployment
	for i := range d.list {
		x := &d.list[i]
		if x.Time.After(t) || t.Sub(x.Time) > deploymentExplains {
			continue
		}
		if (service != "" && x.Service == service) || (service == "" && host != "" && d.hosts[x.Service][host]) {
			best = x
		}
	}
	if best == nil {
		return nil
	}
	return &overviewDeployJSON{Service: best.Service, Version: best.Version, PreviousVersion: best.PreviousVersion, At: formatTime(best.Time)}
}

// overviewItems makes the lines, without doubles, ranked.
func overviewItems(f overviewFacts) []overviewItemJSON {
	var out []overviewItemJSON
	add := func(x overviewItemJSON) *overviewItemJSON {
		if x.Count == 0 {
			x.Count = 1
		}
		if !x.since.IsZero() {
			at := formatTime(x.since)
			x.Since = &at
		}
		out = append(out, x)
		return &out[len(out)-1]
	}
	hostNames := map[string]string{}
	for _, h := range f.hosts {
		hostNames[h.ID] = h.Name
	}
	disks := map[[2]string]*overviewDisk{}
	for i := range f.disks {
		d := &f.disks[i]
		for _, m := range append([]string{d.Mount}, d.Also...) {
			disks[[2]string{d.HostID, m}] = d
		}
	}
	known := map[*overviewDisk]bool{} // has a line already

	// Sudden changes that began together are one line, the first of them. Its incident is that line too.
	lead, covered := map[string]*overviewAnomaly{}, map[string]bool{}
	for i := range f.anomalies {
		a := &f.anomalies[i]
		if covered[a.ID] {
			if id := deref(a.IncidentID); id != "" {
				lead[id] = nil
			}
			continue
		}
		for _, id := range a.Related {
			covered[id] = true
		}
		if id := deref(a.IncidentID); id != "" {
			lead[id] = a
		}
	}
	shown := map[string]bool{}
	anomaly := func(a *overviewAnomaly) overviewItemJSON {
		shown[a.ID] = true
		at, _ := time.Parse(time.RFC3339Nano, a.StartedAt)
		x := overviewItemJSON{Kind: "anomaly", Severity: overviewSeverity(a.Severity), ID: a.ID, Name: a.Subject.Name, since: at, rank: 2,
			Anomaly: &overviewAnomalyRef{raw: a.raw}, Deployment: a.Deployment, Count: 1}
		if a.Subject.Type == "host" {
			x.HostID = a.Subject.ID
		}
		return x
	}

	silentKnown, checkKnown, jobKnown, sloKnown := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i := range f.incidents {
		inc := &f.incidents[i]
		a, ofAnomaly := lead[inc.ID]
		if ofAnomaly && a == nil {
			continue // belongs to the line of another sudden change
		}
		res := alertIncidentResponse(inc)
		host, service := inc.Labels["host.id"], inc.Labels["service.name"]
		x := overviewItemJSON{Kind: "incident", Severity: overviewSeverity(inc.Severity), ID: inc.ID, Name: res.Subject, HostID: host, since: inc.OpenedAt, rank: 1, group: inc.RuleID}
		if a != nil {
			x = anomaly(a)
		}
		x.Incident = &res
		x.Taken, x.TakenBy = inc.State == "acknowledged" || inc.Muted, inc.AcknowledgedByEmail
		if x.Deployment == nil {
			x.Deployment = f.deployments.explain(service, host, inc.OpenedAt)
		}
		switch {
		case inc.RuleType == alert.TypeNoData && host != "":
			silentKnown[host] = true
		case res.Measure != nil && res.Measure.Metric == metricFilesystemUtil:
			key := [2]string{host, inc.Labels["system.filesystem.mountpoint"]}
			if d := disks[key]; d != nil {
				x.Value, x.FullAt, x.Mount = &d.Used, optTime(d.FullAt), d.Mount
				known[d] = true
			}
		}
		checkKnown[inc.Labels["check.name"]], jobKnown[inc.Labels["job.name"]], sloKnown[inc.Labels["slo.id"]] = true, true, true
		add(x)
	}
	for i := range f.anomalies {
		if a := &f.anomalies[i]; !covered[a.ID] && !shown[a.ID] {
			if a.Signal == "disk" { // the same disk again
				for key, d := range disks {
					if key[0] == a.Subject.ID && d.Used < diskFullNow && d.FullAt == nil {
						known[d] = true
					}
				}
			}
			add(anomaly(a))
		}
	}

	// Findings of an attack that is listed are in its line.
	attacks := map[string]bool{}
	for _, a := range f.security.attacks {
		attacks[a.ID] = true
		add(overviewItemJSON{Kind: "attack", Severity: overviewSeverity(a.Severity), ID: a.ID, Name: firstOf(a.HostNames), Names: a.HostNames, Title: a.Title, RuleID: a.RuleID,
			since: a.FirstSeenAt, rank: 0})
	}
	inAttack := 0
	for i := range f.security.urgent {
		x := &f.security.urgent[i]
		if x.AttackID != "" && attacks[x.AttackID] {
			inAttack++
			continue
		}
		it := overviewItemJSON{Kind: "finding", Severity: overviewSeverity(x.Severity), ID: x.ID, Name: cmp.Or(x.Subject.Name, x.Subject.ID), Title: x.Title, RuleID: x.RuleID,
			DueAt: optTime(x.DueAt), Overdue: x.Overdue, since: x.OpenedAt, rank: 4}
		if x.Subject.Type == "host" {
			it.HostID = x.Subject.ID
		}
		if len(x.Deployments) > 0 {
			d := x.Deployments[0]
			it.Deployment = &overviewDeployJSON{Service: d.Service, Version: d.Version, PreviousVersion: d.PreviousVersion, At: formatTime(d.At)}
		}
		add(it)
	}
	for _, h := range f.hosts {
		if quiet := f.now.Sub(h.LastSeen); quiet > security.HostSilentAfter && quiet <= 24*time.Hour && !silentKnown[h.ID] {
			add(overviewItemJSON{Kind: "host_silent", Severity: alert.SeverityCritical, ID: h.ID, HostID: h.ID, Name: h.Name, since: h.LastSeen, rank: 2})
		}
	}
	for i := range f.disks {
		d := &f.disks[i]
		if known[d] {
			continue
		}
		soon := d.FullAt != nil && d.FullAt.Sub(f.now) <= diskFullSoon
		if !soon && d.Used < diskFullNow {
			continue
		}
		x := overviewItemJSON{Kind: "disk", Severity: alert.SeverityWarning, ID: d.HostID, HostID: d.HostID, Name: cmp.Or(hostNames[d.HostID], d.HostID), Mount: d.Mount,
			Value: &d.Used, FullAt: optTime(d.FullAt), rank: 3}
		if d.Used >= diskFullNow || d.FullAt.Sub(f.now) <= 48*time.Hour {
			x.Severity = alert.SeverityCritical
		}
		add(x)
	}
	for _, x := range f.checks {
		if (x.Kind == "check" && checkKnown[x.Name]) || (x.Kind == "job" && jobKnown[x.Name]) || (x.Kind == "slo" && sloKnown[x.ID]) {
			continue
		}
		add(x)
	}

	out = groupOverviewItems(out)
	for i := range out { // the findings read are only the first ones
		if out[i].Kind == "finding" && out[i].Count > 1 {
			out[i].Count = max(out[i].Count, f.security.urgentN-inAttack)
		}
	}
	slices.SortStableFunc(out, func(a, b overviewItemJSON) int {
		return cmp.Or(boolCompare(a.Taken, b.Taken), boolCompare(a.Severity != alert.SeverityCritical, b.Severity != alert.SeverityCritical),
			cmp.Compare(a.rank, b.rank), b.since.Compare(a.since))
	})
	return out
}

func boolCompare(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

func firstOf(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// overviewSeverity puts the four severities of findings and the two of alerts on one scale.
func overviewSeverity(v string) string {
	if v == alert.SeverityCritical {
		return v
	}
	return alert.SeverityWarning
}

// groupOverviewItems joins what would be many lines about the same: the worst stays and counts the others.
func groupOverviewItems(items []overviewItemJSON) []overviewItemJSON {
	key := func(x *overviewItemJSON) string {
		taken := ""
		if x.Taken {
			taken = "taken "
		}
		if x.Kind == "incident" {
			return taken + "incident " + cmp.Or(x.group, x.ID)
		}
		return taken + x.Kind
	}
	n := map[string]int{}
	for i := range items {
		n[key(&items[i])]++
	}
	var out []overviewItemJSON
	at := map[string]int{}
	for _, x := range items {
		k := key(&x)
		if n[k] <= overviewGroupOver {
			out = append(out, x)
			continue
		}
		i, ok := at[k]
		if !ok {
			at[k] = len(out)
			g := overviewItemJSON{Kind: x.Kind, Severity: x.Severity, Taken: x.Taken, Incident: x.Incident, Count: 1, Names: []string{}, Since: x.Since, Overdue: x.Overdue, DueAt: x.DueAt, FullAt: x.FullAt,
				Deployment: x.Deployment, since: x.since, rank: x.rank}
			if x.Name != "" {
				g.Names = append(g.Names, x.Name)
			}
			out = append(out, g)
			continue
		}
		g := &out[i]
		g.Count++
		if x.Name != "" && len(g.Names) < 4 && !slices.Contains(g.Names, x.Name) {
			g.Names = append(g.Names, x.Name)
		}
		if x.Severity == alert.SeverityCritical {
			g.Severity = x.Severity
		}
		if g.Since == nil || (x.Since != nil && x.since.Before(g.since)) {
			g.Since, g.since = x.Since, x.since
		}
		if g.FullAt == nil || (x.FullAt != nil && *x.FullAt < *g.FullAt) {
			g.FullAt = x.FullAt
		}
		g.Overdue = g.Overdue || x.Overdue
		if x.Deployment == nil || g.Deployment == nil || *x.Deployment != *g.Deployment {
			g.Deployment = nil
		}
	}
	return out
}

// overviewStatus is the sentence at the top. What somebody works on already is not counted.
func overviewStatus(items []overviewItemJSON, gaps []overviewUnknownJSON, isNew bool) overviewStatusJSON {
	out := overviewStatusJSON{State: "ok", Counts: []overviewCountJSON{}, Gaps: gaps}
	for _, x := range items {
		if x.Taken {
			continue
		}
		out.Total++
		i := slices.IndexFunc(out.Counts, func(c overviewCountJSON) bool { return c.Kind == x.Kind })
		if i < 0 {
			i = len(out.Counts)
			out.Counts = append(out.Counts, overviewCountJSON{Kind: x.Kind})
		}
		out.Counts[i].Count += x.Count
	}
	switch {
	case out.Total > 0:
		out.State = "attention"
	case isNew:
		out.State = "new"
	case len(gaps) > 0:
		out.State = "partial"
	}
	return out
}
