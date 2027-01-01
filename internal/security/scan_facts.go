package security

import (
	"context"
	"crypto/sha256"

	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// What a scan saw, compared with what the scan before it saw (docs/contracts/scanner.md §4.4, D-187). The scanner only lists: the keys of an account, the
// name servers of a domain. Whether something is new, and whether that matters, is decided here, by the built-in rules of the category scan_change.

// CategoryScanChange are changes between two scans of one target. Built-in rules only.
const CategoryScanChange = "scan_change"

// Kinds of lists. GitHub first, then domains.
const (
	FactAccessKey    = "access_key"
	FactSigningKey   = "signing_key"
	FactEmail        = "email"
	FactApp          = "app"
	FactMember       = "member"
	FactCollaborator = "collaborator"
	FactRepository   = "repository"
	FactDeployKey    = "deploy_key"
	FactWebhook      = "webhook"
	FactWorkflow     = "workflow"
	FactCloneSpike   = "clone_spike"

	FactNameServers     = "name_servers"
	FactMailServers     = "mail_servers"
	FactCertificateName = "certificate_name"
	FactLookalike       = "lookalike"

	// FactMachinePort is an open port of a machine without an agent, by its address. openlog makes this list itself, from what a discovery sends.
	FactMachinePort = "machine_port"
)

// Values of a fact that mean something to the rules.
const (
	RepositoryPublic  = "public"
	RepositoryPrivate = "private"

	LookalikeFree       = "free"       // nobody has registered it
	LookalikeRegistered = "registered" // somebody has, and it takes no e-mail
	LookalikeActive     = "active"     // it takes e-mail
)

// Attributes that the scanner adds to a workflow file.
const (
	FactReviewed = "reviewed" // "true": the change came through a merged pull request
	FactStranger = "stranger" // "true": by somebody who never committed to the repository before, or by nobody GitHub knows
)

// factKinds are the lists each scan may send.
var factKinds = map[string][]string{
	scantarget.ScanGitHub: {FactAccessKey, FactSigningKey, FactEmail, FactApp, FactMember, FactCollaborator, FactRepository, FactDeployKey, FactWebhook, FactWorkflow, FactCloneSpike},
	scantarget.ScanDomain: {FactNameServers, FactMailServers, FactCertificateName, FactLookalike},
}

const (
	// MaxFactSets and MaxFacts bound one request.
	MaxFactSets = 500
	MaxFacts    = 20_000
	// maxFactRows is how many facts of one target are kept.
	maxFactRows = 50_000
	// maxFactEvents is how many changes of one kind are reported one by one. What goes beyond is one finding.
	maxFactEvents = 10
)

// ScanFact is one entry of a list.
type ScanFact struct {
	// Key tells entries apart and stays the same while the thing does: an id, not a name that somebody can change.
	Key  string `json:"key"`
	Name string `json:"name"`
	// Value is what can change about it.
	Value string `json:"value"`
	// Attributes explain a change. They are not compared.
	Attributes map[string]string `json:"attributes,omitempty"`
}

// ScanFacts is one list as a scan saw it.
type ScanFacts struct {
	Kind string `json:"kind"`
	// Group is what the list belongs to, such as a repository. Each group has a baseline of its own: the keys of a repository that is new are not news.
	Group string `json:"group"`
	// Complete says that there is nothing else, so what is missing is gone.
	Complete bool       `json:"complete"`
	Facts    []ScanFact `json:"facts"`
}

func (f *ScanFacts) normalize(scan string) error {
	if !slices.Contains(factKinds[scan], f.Kind) {
		return invalid("facts.kind", "%q is not a list of this scan", oneLine(f.Kind, 50))
	}
	if f.Group = oneLine(f.Group, 300); len(f.Facts) > MaxFacts {
		return invalid("facts", "at most %d", MaxFacts)
	}
	seen := map[string]bool{}
	out := make([]ScanFact, 0, len(f.Facts))
	for _, x := range f.Facts {
		if x.Key = oneLine(x.Key, len(x.Key)+4); x.Key == "" || len(x.Key) > 300 {
			return invalid("facts.key", "must be 1-300 bytes")
		}
		x.Name, x.Value = Clean(Mask(oneLine(x.Name, 300)), 300), oneLine(x.Value, 2000)
		if !seen[x.Key] {
			seen[x.Key] = true
			out = append(out, x)
		}
	}
	slices.SortFunc(out, func(a, b ScanFact) int { return strings.Compare(a.Key, b.Key) })
	f.Facts = out
	return nil
}

// Changes of a fact.
const (
	factAdded   = "added"
	factChanged = "changed"
	factGone    = "gone"
)

// factChange is one difference between two scans.
type factChange struct {
	kind, group, what string
	fact              ScanFact
	before            string
}

type storedFact struct {
	name, value string
	gone        bool
}

// compareFacts returns what is different. known nil = there was no list before.
func compareFacts(f *ScanFacts, known map[string]storedFact) []factChange {
	if known == nil {
		return nil
	}
	var out []factChange
	listed := map[string]bool{}
	for _, x := range f.Facts {
		listed[x.Key] = true
		switch old, ok := known[x.Key]; {
		case !ok || old.gone:
			out = append(out, factChange{kind: f.Kind, group: f.Group, what: factAdded, fact: x})
		case old.value != x.Value:
			out = append(out, factChange{kind: f.Kind, group: f.Group, what: factChanged, fact: x, before: old.value})
		}
	}
	if f.Complete {
		for _, k := range sortedKeys(known) {
			if old := known[k]; !old.gone && !listed[k] {
				out = append(out, factChange{kind: f.Kind, group: f.Group, what: factGone, fact: ScanFact{Key: k, Name: old.name}, before: old.value})
			}
		}
	}
	return out
}

// access ranks what a collaborator may do.
func access(v string) int {
	return slices.Index([]string{"", "read", "triage", "write", "maintain", "admin"}, v)
}

// state is what the rules call a change, "" when it is none to speak of.
func (c *factChange) state() string {
	added, changed := c.what == factAdded, c.what == factChanged
	switch c.kind {
	case FactAccessKey, FactSigningKey, FactEmail, FactApp, FactMember, FactDeployKey, FactCertificateName, FactCloneSpike, FactMachinePort:
		if added {
			return c.kind + "_new"
		}
	case FactWebhook:
		if added || changed {
			return "webhook_new"
		}
	case FactCollaborator:
		if added || changed && access(c.fact.Value) > access(c.before) {
			return "collaborator_new"
		}
	case FactRepository:
		switch {
		case c.what == factGone:
			return "repository_gone"
		case c.fact.Value != RepositoryPublic:
		case added:
			return "repository_new_public"
		default:
			return "repository_public"
		}
	case FactWorkflow:
		if (added || changed) && c.fact.Attributes[FactReviewed] != "true" {
			return "workflow_changed"
		}
	case FactNameServers, FactMailServers:
		if changed {
			return c.kind + "_changed"
		}
	case FactLookalike:
		// A name that is looked up for the first time says nothing about when it was registered.
		if changed && (c.fact.Value == LookalikeActive || c.fact.Value == LookalikeRegistered && c.before == LookalikeFree) {
			return "lookalike_" + c.fact.Value
		}
	}
	return ""
}

func (c *factChange) text() string {
	name := orDefault(c.fact.Name, c.fact.Key)
	where := ""
	if c.group != "" && c.group != name {
		where = " (" + c.group + ")"
	}
	switch {
	case c.what == factGone:
		return name + where + " is no longer there"
	case c.what == factChanged && c.kind == FactWorkflow:
		return name + where + " has other content"
	case c.what == factChanged:
		return fmt.Sprintf("%s%s: before %s, now %s", name, where, orDefault(c.before, "nothing"), orDefault(c.fact.Value, "nothing"))
	case c.fact.Value != "" && c.kind != FactWorkflow:
		return name + where + ": " + c.fact.Value
	}
	return name + where
}

func (c *factChange) event(j *ScanJob, at time.Time) Event {
	e := Event{At: at, HostID: j.Ref, HostName: j.Name, Category: CategoryScanChange, Fields: map[string]string{"State": c.state(), "Object": orDefault(c.fact.Name, c.fact.Key),
		"Where": orDefault(c.group, j.Name), "Value": Clean(c.fact.Value, 300), "Before": Clean(c.before, 300), "Stranger": yes(c.fact.Attributes[FactStranger] == "true")}}
	// The scan is part of it: the same change made again later is another event.
	h := sha256.Sum256([]byte(strings.Join([]string{CategoryScanChange, j.ID, c.kind, c.group, c.what, c.fact.Key}, "\x00")))
	e.key = [16]byte(h[:16])
	return e
}

// changeObservations makes findings of changes. own are the organization's other domains, which resemble each other for a good reason.
func changeObservations(rules []*Rule, j *ScanJob, changes []factChange, own []string, at time.Time) []Observation {
	var out []Observation
	first := map[string]int{} // rule -> the finding that the many further ones are added to
	count := map[string]int{}
	for i := range changes {
		c := &changes[i]
		if c.state() == "" || c.kind == FactLookalike && slices.Contains(own, c.fact.Key) {
			continue
		}
		e := c.event(j, at)
		for _, r := range rules {
			fields, ok := r.Match(&e)
			if !ok {
				continue
			}
			o := sensorObservation(r, &e, fields, c.text())
			o.Subject, o.HostVerified = j.Subject(), nil
			for k, v := range c.fact.Attributes {
				o.Evidence[0].Attributes[k] = v
			}
			if count[r.ID]++; count[r.ID] > maxFactEvents {
				if at, ok := first[r.ID]; ok {
					if x := &out[at]; len(x.Evidence) < MaxEvidence {
						x.Evidence = append(x.Evidence, o.Evidence...)
					}
					continue
				}
				f := map[string]string{}
				for k, v := range fields {
					f[k] = v
				}
				f["Object"], f["Where"] = "many at once", j.Name
				o.Title, o.Item = fill(r.FindingTitle, f), Clean(fill(r.Item, f), 1000)
				first[r.ID] = len(out)
			}
			out = append(out, o)
		}
	}
	return out
}

// SaveScanFacts stores the lists that the scan an API key holds has read, and reports what is new since the last one. Sending them again changes nothing.
func (s *Store) SaveScanFacts(ctx context.Context, orgID, jobID, apiKeyID string, sets []ScanFacts) (ObserveResult, error) {
	var res ObserveResult
	j, err := s.HeldScan(ctx, orgID, jobID, apiKeyID)
	if err != nil {
		return res, err
	}
	if len(sets) > MaxFactSets {
		return res, invalid("facts", "at most %d lists in one request", MaxFactSets)
	}
	sets = slices.Clone(sets)
	total := 0
	for i := range sets {
		if err := sets[i].normalize(j.Scan); err != nil {
			return res, err
		}
		total += len(sets[i].Facts)
	}
	if total > MaxFacts {
		return res, invalid("facts", "at most %d in one request", MaxFacts)
	}
	slices.SortFunc(sets, func(a, b ScanFacts) int { return strings.Compare(a.Kind+"\x00"+a.Group, b.Kind+"\x00"+b.Group) })
	rules, err := s.sensorRules(ctx, orgID)
	if err != nil {
		return res, err
	}
	rules = slices.DeleteFunc(rules, func(r *Rule) bool { return r.Category != CategoryScanChange })
	now := s.clock()
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		// The facts and the findings about them are written together: a change that is stored and not reported would never be.
		var (
			changes []factChange
			rows    int
		)
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_scan_facts WHERE org_id = $1 AND scan = $2 AND scope = $3`, orgID, j.Scan, j.Scope).Scan(&rows); err != nil {
			return err
		}
		if rows+total > maxFactRows {
			// What is gone for a long time is not needed to recognize anything.
			if _, err := tx.Exec(ctx, `DELETE FROM security_scan_facts WHERE org_id = $1 AND scan = $2 AND scope = $3 AND last_seen_at < $4`, orgID, j.Scan, j.Scope, now.Add(-180*24*time.Hour)); err != nil {
				return err
			}
		}
		for i := range sets {
			list, err := s.saveFacts(ctx, tx, orgID, j, &sets[i], now)
			if err != nil {
				return err
			}
			changes = append(changes, list...)
		}
		if len(changes) == 0 {
			return nil
		}
		own, err := tx.Query(ctx, `SELECT ref FROM security_scan_targets WHERE org_id = $1 AND kind = 'domain'`, orgID)
		if err != nil {
			return err
		}
		domains, err := pgx.CollectRows(own, pgx.RowTo[string])
		if err != nil {
			return err
		}
		groups, err := groupObservations(changeObservations(rules, j, changes, domains, now), now)
		if err != nil {
			return err
		}
		res, err = s.observeTx(ctx, tx, orgID, groups, "")
		return err
	})
	return res, err
}

func (s *Store) saveFacts(ctx context.Context, tx pgx.Tx, orgID string, j *ScanJob, f *ScanFacts, now time.Time) ([]factChange, error) {
	id := []any{orgID, j.Scan, j.Scope, f.Kind, f.Group}
	var baseline bool // the list arrived for the first time
	err := tx.QueryRow(ctx, `INSERT INTO security_scan_fact_sets (org_id, scan, scope, kind, grp, baseline_at, seen_at) VALUES ($1, $2, $3, $4, $5, $6, $6)
		ON CONFLICT (org_id, scan, scope, kind, grp) DO UPDATE SET seen_at = EXCLUDED.seen_at RETURNING xmax = 0`, append(id, now)...).Scan(&baseline)
	if err != nil {
		return nil, err
	}
	var known map[string]storedFact
	if !baseline {
		known = map[string]storedFact{}
		rows, err := tx.Query(ctx, `SELECT key, name, value, gone_at IS NOT NULL FROM security_scan_facts WHERE org_id = $1 AND scan = $2 AND scope = $3 AND kind = $4 AND grp = $5`, id...)
		if err != nil {
			return nil, err
		}
		var (
			key string
			x   storedFact
		)
		if _, err := pgx.ForEachRow(rows, []any{&key, &x.name, &x.value, &x.gone}, func() error { known[key] = x; return nil }); err != nil {
			return nil, err
		}
	}
	changes := compareFacts(f, known)
	keys, names, values := make([]string, len(f.Facts)), make([]string, len(f.Facts)), make([]string, len(f.Facts))
	for i, x := range f.Facts {
		keys[i], names[i], values[i] = x.Key, x.Name, x.Value
	}
	if _, err := tx.Exec(ctx, `INSERT INTO security_scan_facts (org_id, scan, scope, kind, grp, key, name, value, first_seen_at, last_seen_at)
		SELECT $1, $2, $3, $4, $5, k, n, v, $6, $6 FROM unnest($7::text[], $8::text[], $9::text[]) AS x (k, n, v)
		ON CONFLICT (org_id, scan, scope, kind, grp, key) DO UPDATE SET name = EXCLUDED.name, value = EXCLUDED.value, last_seen_at = EXCLUDED.last_seen_at, gone_at = NULL,
			first_seen_at = CASE WHEN security_scan_facts.gone_at IS NULL THEN security_scan_facts.first_seen_at ELSE EXCLUDED.first_seen_at END`,
		append(id, now, keys, names, values)...); err != nil {
		return nil, err
	}
	if f.Complete {
		if _, err := tx.Exec(ctx, `UPDATE security_scan_facts SET gone_at = $6 WHERE org_id = $1 AND scan = $2 AND scope = $3 AND kind = $4 AND grp = $5 AND gone_at IS NULL
			AND NOT (key = ANY($7))`, append(id, now, keys)...); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

// lightEvery is how often the light scans run: they read public records or an API, so neither the night nor the load of the machine matters to them, and a
// stolen account must not wait until the morning. The interval of the target is for the others.
var lightEvery = map[string]time.Duration{scantarget.ScanGitHub: 6 * time.Hour, scantarget.ScanDomain: 6 * time.Hour}

const (
	// lightSlack makes a light scan due a little early, so that it does not move on by a minute every time.
	lightSlack = 2 * time.Minute
	// lightOverdue is how late a light scan may be before its absence is a finding.
	lightOverdue = 24 * time.Hour
)

// LightScans are those of the given ones that are light.
func LightScans(scans []string) []string {
	return slices.DeleteFunc(slices.Clone(scans), func(s string) bool { return lightEvery[s] == 0 })
}

// FeatureLight, FeatureFacts and FeatureNotJudged are what a scanner and openlog tell each other that they know (docs/contracts/scanner.md §4.5). They are
// released together, but updated one after the other.
const (
	FeatureLight     = "light"
	FeatureFacts     = "facts"
	FeatureNotJudged = "not_judged"
)

// ScanFeatures are all of them.
var ScanFeatures = []string{FeatureFacts, FeatureLight, FeatureNotJudged}

// list is an empty array for SQL instead of NULL, which compares with nothing.
func list(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
