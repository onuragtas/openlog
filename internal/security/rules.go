package security

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed rules/*.yml
var ruleFiles embed.FS

// builtinRules compiles the rules that come with openlog, once. A broken one cannot be released: TestBuiltinRules fails.
var builtinRules = sync.OnceValues(func() ([]builtin, error) {
	files, err := ruleFiles.ReadDir("rules")
	if err != nil {
		return nil, err
	}
	var out []builtin
	for _, f := range files {
		src, err := ruleFiles.ReadFile(path.Join("rules", f.Name()))
		if err != nil {
			return nil, err
		}
		r, err := ParseRule(src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), err)
		}
		r.Builtin = true
		out = append(out, builtin{rule: r, src: string(src)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].rule.ID < out[j].rule.ID })
	return out, nil
})

type builtin struct {
	rule *Rule
	src  string
}

// RuleView is a rule as the API shows it.
type RuleView struct {
	Rule    *Rule // nil when a stored rule no longer compiles
	ID      string
	Source  string // YAML
	Builtin bool
	Enabled bool
	// StrictSince is set in strict mode; StrictSeverity "" = the rule's own.
	StrictSince    *time.Time
	StrictSeverity string
	Error          string
	UpdatedByEmail string
	UpdatedAt      *time.Time
	// Findings counts the open and acknowledged findings of the rule.
	Findings int
}

type storedRule struct {
	id, src, email string
	enabled        bool
	updatedAt      time.Time
	strictSince    *time.Time
	strictSeverity string
}

func (s *Store) storedRules(ctx context.Context, orgID string) (map[string]storedRule, error) {
	rows, err := s.pool.Query(ctx, `SELECT r.rule_id, r.source_yaml, r.enabled, coalesce(u.email, ''), r.updated_at, r.strict_since, r.strict_severity FROM security_rules r
		LEFT JOIN users u ON u.id = r.updated_by WHERE r.org_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]storedRule{}
	for rows.Next() {
		var r storedRule
		if err := rows.Scan(&r.id, &r.src, &r.enabled, &r.email, &r.updatedAt, &r.strictSince, &r.strictSeverity); err != nil {
			return nil, err
		}
		out[r.id] = r
	}
	return out, rows.Err()
}

// ListRules returns the built-in rules and the organization's own.
func (s *Store) ListRules(ctx context.Context, orgID string) ([]RuleView, error) {
	base, err := builtinRules()
	if err != nil {
		return nil, err
	}
	stored, err := s.storedRules(ctx, orgID)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT f.rule_id, count(*) FROM security_findings f WHERE f.org_id = $1 AND f.source = 'rules'
		AND `+statusExpr+` IN ('open', 'acknowledged') GROUP BY 1`, orgID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			id string
			n  int
		)
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return nil, err
		}
		counts[id] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]RuleView, 0, len(base)+len(stored))
	for _, b := range base {
		v := RuleView{Rule: b.rule, ID: b.rule.ID, Source: b.src, Builtin: true, Enabled: true, Findings: counts[b.rule.ID]}
		if st, ok := stored[v.ID]; ok {
			v.Enabled, v.UpdatedByEmail, v.UpdatedAt = st.enabled, st.email, &st.updatedAt
			v.StrictSince, v.StrictSeverity = st.strictSince, st.strictSeverity
		}
		out = append(out, v)
	}
	var own []RuleView
	for _, st := range stored {
		if st.src == "" {
			continue
		}
		v := RuleView{ID: st.id, Source: st.src, Enabled: st.enabled, UpdatedByEmail: st.email, UpdatedAt: &st.updatedAt, Findings: counts[st.id]}
		if v.Rule, err = ParseRule([]byte(st.src)); err != nil {
			v.Error = err.Error()
		}
		own = append(own, v)
	}
	sort.Slice(own, func(i, j int) bool { return own[i].ID < own[j].ID })
	return append(out, own...), nil
}

// logRules leaves out the rules over sensor events, which the sensor stream evaluates (sensor.go).
func logRules(in []*Rule) []*Rule {
	return slices.DeleteFunc(in, func(r *Rule) bool { return r.Category != "" })
}

// sensorRules are the switched-on rules over sensor events, built-in and own.
func (s *Store) sensorRules(ctx context.Context, orgID string) ([]*Rule, error) {
	var out []*Rule
	for _, stream := range []string{StreamBuiltin, StreamCustom} {
		rules, _, err := s.activeRules(ctx, orgID, stream)
		if err != nil {
			return nil, err
		}
		for _, r := range rules {
			if r.Category != "" {
				out = append(out, r)
			}
		}
	}
	return out, nil
}

// activeRules are the rules one stream evaluates. A stored rule that no longer compiles is left out and named in the error text.
func (s *Store) activeRules(ctx context.Context, orgID, stream string) ([]*Rule, string, error) {
	stored, err := s.storedRules(ctx, orgID)
	if err != nil {
		return nil, "", err
	}
	var (
		out    []*Rule
		broken []string
	)
	if stream == StreamBuiltin {
		base, err := builtinRules()
		if err != nil {
			return nil, "", err
		}
		for _, b := range base {
			if st, ok := stored[b.rule.ID]; !ok || st.enabled {
				out = append(out, b.rule)
			}
		}
		return out, "", nil
	}
	for _, id := range sortedKeys(stored) {
		st := stored[id]
		if st.src == "" || !st.enabled {
			continue
		}
		r, err := ParseRule([]byte(st.src))
		if err != nil {
			broken = append(broken, id+": "+err.Error())
			continue
		}
		out = append(out, r)
	}
	return out, strings.Join(broken, "; "), nil
}

// SaveRule creates or replaces a rule of the organization. create refuses an id that exists; otherwise id must be the rule's own.
func (s *Store) SaveRule(ctx context.Context, orgID, id, src string, create bool, a Actor) (*Rule, error) {
	r, err := ParseRule([]byte(src))
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(r.ID, builtinPrefix) {
		return nil, invalid("id", "ids that start with %s belong to the built-in rules", builtinPrefix)
	}
	if !create && r.ID != id {
		return nil, invalid("id", "cannot change: findings are kept by rule id")
	}
	if slices.Contains(builtinCategories, r.Category) {
		return nil, invalid("logsource.category", "%s is evaluated by the built-in rules only", r.Category)
	}
	if r.Expected != nil {
		return nil, invalid("openlog.expected", "is for the built-in rules only")
	}
	now := s.clock()
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		action := "security.rule.update"
		if create {
			action = "security.rule.create"
			var n int
			// The organization's row serializes the count with the insert.
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_rules WHERE org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE)
				AND source_yaml <> ''`, orgID).Scan(&n); err != nil {
				return err
			}
			if n >= MaxRulesPerOrg {
				return ErrLimit
			}
			tag, err := tx.Exec(ctx, `INSERT INTO security_rules (org_id, rule_id, source_yaml, created_by, updated_by, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $4, $5, $5) ON CONFLICT DO NOTHING`, orgID, r.ID, src, nullID(a.UserID), now)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrConflict
			}
		} else {
			tag, err := tx.Exec(ctx, `UPDATE security_rules SET source_yaml = $3, updated_by = $4, updated_at = $5
				WHERE org_id = $1 AND rule_id = $2 AND source_yaml <> ''`, orgID, id, src, nullID(a.UserID), now)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, action, "security_rule", r.ID, map[string]any{"title": r.Title, "severity": r.Severity})
		return tx.SendBatch(ctx, b).Close()
	})
	return r, err
}

// SetRuleEnabled switches a rule on or off. A rule that learns starts learning again when it is switched on: what happened in between
// was not seen, and all of it would be new.
func (s *Store) SetRuleEnabled(ctx context.Context, orgID, id string, enabled bool, a Actor) error {
	base, err := builtinRules()
	if err != nil {
		return err
	}
	known := false
	for _, b := range base {
		known = known || b.rule.ID == id
	}
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		was := true
		err := tx.QueryRow(ctx, `SELECT enabled FROM security_rules WHERE org_id = $1 AND rule_id = $2 FOR UPDATE`, orgID, id).Scan(&was)
		switch {
		case errors.Is(err, pgx.ErrNoRows) && !known:
			return ErrNotFound
		case err != nil && !errors.Is(err, pgx.ErrNoRows):
			return err
		case was == enabled:
			return nil
		}
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_rules (org_id, rule_id, enabled, created_by, updated_by, created_at, updated_at) VALUES ($1, $2, $3, $4, $4, $5, $5)
			ON CONFLICT (org_id, rule_id) DO UPDATE SET enabled = EXCLUDED.enabled, updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`,
			orgID, id, enabled, nullID(a.UserID), now)
		if enabled {
			b.Queue(`DELETE FROM security_learning WHERE org_id = $1 AND rule_id = $2`, orgID, id)
		}
		action := "security.rule.disable"
		if enabled {
			action = "security.rule.enable"
		}
		audit(b, orgID, a, action, "security_rule", id, nil)
		return tx.SendBatch(ctx, b).Close()
	})
}

// DeleteRule deletes a rule of the organization. Its findings stay.
func (s *Store) DeleteRule(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var src string
		if err := tx.QueryRow(ctx, `DELETE FROM security_rules WHERE org_id = $1 AND rule_id = $2 AND source_yaml <> '' RETURNING source_yaml`, orgID, id).Scan(&src); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		b.Queue(`DELETE FROM security_learning WHERE org_id = $1 AND rule_id = $2`, orgID, id)
		b.Queue(`DELETE FROM security_baselines WHERE org_id = $1 AND rule_id = $2`, orgID, id)
		b.Queue(`DELETE FROM security_learned_items WHERE org_id = $1 AND rule_id = $2`, orgID, id)
		audit(b, orgID, a, "security.rule.delete", "security_rule", id, map[string]any{"source": src}) // to undo it (protection.go)
		return tx.SendBatch(ctx, b).Close()
	})
}

// StreamStatus says how far the rules of an organization have been evaluated.
type StreamStatus struct {
	Stream      string
	EvaluatedTo *time.Time
	LastRunAt   *time.Time
	LastError   string
}

// Streams returns the evaluation status of an organization's rules.
func (s *Store) Streams(ctx context.Context, orgID string) ([]StreamStatus, error) {
	rows, err := s.pool.Query(ctx, `SELECT stream, cursor_at, last_run_at, last_error FROM security_rule_streams WHERE org_id = $1 ORDER BY stream`, orgID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StreamStatus, error) {
		var x StreamStatus
		return x, row.Scan(&x.Stream, &x.EvaluatedTo, &x.LastRunAt, &x.LastError)
	})
	if out == nil {
		out = []StreamStatus{}
	}
	return out, err
}
