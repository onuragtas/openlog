package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/hostidentity"
)

// Changes that weaken the protection (docs/contracts/security-operations.md §5, D-185). Whoever gets hold of an administrator's session switches a rule or a channel off first, and
// until now only the audit log said so. Every such change is written there already, by whatever part of openlog made it; the notifier reads it from there, tells the channels at
// once, and keeps what is needed to undo it. Nothing is delayed: a change that is right works immediately.

// Kinds of a change. The consoles have a text for each.
const (
	ProtectionRuleOff        = "rule_off"
	ProtectionRuleDeleted    = "rule_deleted"
	ProtectionRuleLowered    = "rule_lowered"
	ProtectionChannelsLess   = "channel_removed"
	ProtectionChannelChanged = "channel_changed"
	ProtectionThreshold      = "threshold_raised"
	ProtectionDigestOff      = "digest_off"
	ProtectionDecoys         = "decoys_removed"
	ProtectionLogKeep        = "log_keep_shortened"
	ProtectionMute           = "mute"
	ProtectionLearning       = "learning_ended"
	ProtectionStrictOff      = "strict_off"
	ProtectionException      = "exception_wide"
	ProtectionOutboundOff    = "outbound_off"
	ProtectionInboundOff     = "inbound_off"
	ProtectionSensor         = "sensor_removed"
	ProtectionBaseline       = "baseline_reset"
	ProtectionScannerOff     = "scanner_off"
	ProtectionScannerRemoved = "scanner_removed"
	ProtectionTargetOff      = "scan_target_off"
	ProtectionFirewall       = "firewall_off"
	ProtectionReviewOff      = "review_off"
	ProtectionOriginOff      = "origin_off"
	ProtectionCheckOff       = "check_off"
	ProtectionCheckDeleted   = "check_deleted"
	ProtectionIdentity       = "identity_mode"
	ProtectionTwoFactor      = "two_factor_off"
	ProtectionBackupOff      = "backup_off"
	ProtectionBackupTestOff  = "backup_test_off"
	ProtectionBackupKey      = "backup_key_changed"
)

// protectionActions are the events of the audit log that can weaken something.
var protectionActions = []string{"security.rule.disable", "security.rule.delete", "security.rule.update", "security.settings.update", "alert.channel.update", "alert.channel.delete",
	"alert.routing_rule.create", "alert.routing_rule.update", "alert.routing_rule.delete", "alert.routing_rule.reorder", "alert.mute.create", "alert.mute.update", "security.learning.end",
	"security.rule.strict", "security.exception.pattern.create", "security.outbound.alerts", "security.inbound.update", "security.sensor.forget", "security.sensor.reset_baseline", "security.scanner.settings.update",
	"security.scanner.remove", "security.scanner.target.update", "security.scanner.target.delete", "security.firewall.update", "security.firewall.delete",
	"security.review.settings.update", "security.origin.settings.update", "security.check.disable", "security.check.delete", "host_identity.mode", "org.two_factor_requirement", "installation_settings.update"}

// ProtectionChange is a change that weakened the protection.
type ProtectionChange struct {
	ID         string
	At         time.Time
	Kind       string
	Target     string
	Name       string
	ActorEmail string
	APIKeyName string
	ActorIP    string
	// CanUndo: openlog can restore what was before, and nobody has.
	CanUndo     bool
	Told        int // channels
	UndoneAt    *time.Time
	UndoneEmail string
}

// auditEntry is a row of the audit log.
type auditEntry struct {
	id                            int64
	org, action, target           string
	email, keyName, ip, targetTyp string
	details                       map[string]any
	at                            time.Time
}

func (e *auditEntry) text(key string) string { s, _ := e.details[key].(string); return s }

// is reports whether a detail is there and has this value.
func (e *auditEntry) is(key string, want bool) bool {
	v, ok := e.details[key].(bool)
	return ok && v == want
}

func (e *auditEntry) list(key string) []string {
	raw, _ := e.details[key].([]any)
	out := []string{}
	for _, v := range raw {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// weakened is what one entry weakened. undo is nil when nothing can be restored.
type weakened struct {
	kind, target, name string
	undo               map[string]any
}

// severityOr is the severity of a detail, or what applies without one.
func severityOr(s, or string) string {
	if slices.Contains(Severities, s) {
		return s
	}
	return or
}

// weakens judges one entry. before is the entry about the same settings that came before it, nil = there is none: then the defaults applied.
func (e *auditEntry) weakens(before *auditEntry) []weakened {
	one := func(kind, name string, undo map[string]any) []weakened {
		return []weakened{{kind, e.target, name, undo}}
	}
	was := func(key string, or bool) bool {
		if before == nil {
			return or
		}
		v, ok := before.details[key].(bool)
		return v || !ok && or
	}
	switch e.action {
	case "security.rule.disable":
		return one(ProtectionRuleOff, e.target, map[string]any{})
	case "security.rule.delete":
		if src := e.text("source"); src != "" {
			return one(ProtectionRuleDeleted, e.target, map[string]any{"source": src})
		}
		return one(ProtectionRuleDeleted, e.target, nil)
	case "security.rule.update":
		if before != nil && severityRank(severityOr(e.text("severity"), SeverityInfo)) > severityRank(severityOr(before.text("severity"), SeverityInfo)) {
			return one(ProtectionRuleLowered, e.target, nil)
		}
	case "security.settings.update":
		var out []weakened
		if e.is("digest_enabled", false) && was("digest_enabled", true) {
			out = append(out, weakened{ProtectionDigestOff, "", "", map[string]any{}})
		}
		if _, known := e.details["notify_severity"]; known {
			old := SeverityHigh
			if before != nil {
				old = severityOr(before.text("notify_severity"), SeverityHigh)
			}
			if now := severityOr(e.text("notify_severity"), SeverityHigh); severityRank(now) < severityRank(old) {
				out = append(out, weakened{ProtectionThreshold, "", now, map[string]any{"severity": old}})
			}
		}
		if days, known := e.details["log_keep_days"].(float64); known {
			old := float64(DefaultLogKeepDays)
			if before != nil {
				if d, ok := before.details["log_keep_days"].(float64); ok {
					old = d
				}
			}
			if days < old {
				out = append(out, weakened{ProtectionLogKeep, "", fmt.Sprintf("%.0f", days), map[string]any{"days": old}})
			}
		}
		if before != nil {
			gone := slices.DeleteFunc(before.list("decoy_users"), func(u string) bool { return slices.Contains(e.list("decoy_users"), u) })
			if _, known := e.details["decoy_users"]; known && len(gone) > 0 {
				out = append(out, weakened{ProtectionDecoys, "", strings.Join(gone, ", "), map[string]any{"users": gone}})
			}
		}
		return out
	case "alert.mute.create", "alert.mute.update":
		if e.is("everything", true) {
			return one(ProtectionMute, e.text("name"), map[string]any{})
		}
	case "alert.channel.update":
		if e.is("destination_changed", true) {
			return one(ProtectionChannelChanged, e.text("name"), nil)
		}
	case "security.learning.end":
		return one(ProtectionLearning, orDefault(e.text("rule_id"), "*"), nil)
	case "security.rule.strict":
		if e.is("strict", false) {
			return one(ProtectionStrictOff, e.target, map[string]any{})
		}
	case "security.exception.pattern.create":
		if e.is("wide", true) {
			return one(ProtectionException, e.text("rule"), map[string]any{})
		}
	case "security.outbound.alerts":
		if e.is("enabled", false) {
			return one(ProtectionOutboundOff, "", map[string]any{"learned": was("learned", true)})
		}
	case "security.inbound.update": // off is how it starts
		if e.is("alerts", false) && was("alerts", false) {
			return one(ProtectionInboundOff, "", map[string]any{})
		}
	case "security.sensor.forget":
		return one(ProtectionSensor, orDefault(e.text("name"), e.target), nil)
	case "security.sensor.reset_baseline":
		return one(ProtectionBaseline, orDefault(e.text("name"), e.target), nil)
	case "security.scanner.settings.update":
		if e.is("enabled", false) && was("enabled", false) {
			return one(ProtectionScannerOff, "", map[string]any{})
		}
	case "security.scanner.remove":
		return one(ProtectionScannerRemoved, orDefault(e.text("instance"), e.target), nil)
	case "security.scanner.target.update":
		if e.is("enabled", false) && was("enabled", true) {
			return one(ProtectionTargetOff, e.text("ref"), map[string]any{})
		}
	case "security.scanner.target.delete":
		return one(ProtectionTargetOff, e.text("ref"), nil)
	case "security.firewall.update":
		if e.is("enabled", false) && was("enabled", true) {
			return one(ProtectionFirewall, e.text("name"), nil)
		}
	case "security.firewall.delete":
		return one(ProtectionFirewall, e.text("name"), nil)
	case "security.review.settings.update":
		if e.is("enabled", false) && was("enabled", false) || e.is("automatic", false) && was("automatic", false) && was("enabled", false) {
			return one(ProtectionReviewOff, "", map[string]any{"automatic": was("automatic", false)})
		}
	case "security.origin.settings.update":
		if before != nil && before.text("state") == OriginOn && e.text("state") != OriginOn {
			return one(ProtectionOriginOff, "", map[string]any{})
		}
	case "security.check.disable":
		return one(ProtectionCheckOff, orDefault(e.text("name"), e.target), map[string]any{})
	case "security.check.delete":
		return one(ProtectionCheckDeleted, orDefault(e.text("name"), e.target), nil)
	case "host_identity.mode":
		order := []string{string(hostidentity.ModeOff), string(hostidentity.ModeObserve), string(hostidentity.ModeEnforce)}
		if slices.Index(order, e.text("to")) < slices.Index(order, e.text("from")) {
			return one(ProtectionIdentity, e.text("to"), map[string]any{"mode": e.text("from")})
		}
	case "org.two_factor_requirement":
		if e.is("required", false) {
			return one(ProtectionTwoFactor, "", nil)
		}
	case "installation_settings.update": // the entry has only what was changed, and it belongs to the operator's organization
		var out []weakened
		if e.is("backup_enabled", false) {
			out = append(out, weakened{ProtectionBackupOff, "", "", nil})
		}
		if e.is("backup_restore_test", false) {
			out = append(out, weakened{ProtectionBackupTestOff, "", "", nil})
		}
		// The first key is no loss. Another one, or none any more, decides who can read the copies from now on.
		if old, _ := e.details["backup_recipients_before"].([]any); len(old) > 0 {
			out = append(out, weakened{ProtectionBackupKey, "", "", nil})
		}
		return out
	}
	return nil
}

// comparedActions need the entry before them to be judged; those with a target the one about the same target.
var comparedActions = []string{"security.rule.update", "security.settings.update", "security.scanner.settings.update", "security.scanner.target.update", "security.firewall.update",
	"security.review.settings.update", "security.origin.settings.update", "security.outbound.alerts", "security.inbound.update"}

// routingActions can take a channel away from the security messages.
var routingActions = []string{"security.settings.update", "alert.channel.update", "alert.channel.delete", "alert.routing_rule.create", "alert.routing_rule.update",
	"alert.routing_rule.delete", "alert.routing_rule.reorder"}

type channelName struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// securityChannels are the channels that a severe finding about some host would reach at some hour of the week.
func (r *routing) securityChannels(now time.Time) []alert.ChannelRef {
	var out []alert.ChannelRef
	for _, sev := range []string{SeverityCritical, SeverityHigh} {
		f := Finding{Severity: sev, Kind: KindEvent, Source: SourceRules, RuleID: RuleSensorSilent, Subject: Subject{Type: SubjectHost}}
		for hour := range 7 * 24 { // a routing rule can be for the nights or the weekend only
			for _, c := range r.channels(alert.TypeSecurityFinding, alertSeverity(sev), f.labels(), now.Add(time.Duration(hour)*time.Hour)) {
				if !slices.ContainsFunc(out, func(x alert.ChannelRef) bool { return x.ID == c.ID }) {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

const (
	protectionRead = 500
	// protectionSettle is how long an entry of the audit log can become visible after one with a higher id.
	protectionSettle = time.Minute
	// protectionGap keeps the clicks of somebody at work from being a message each.
	protectionGap      = 20 * time.Second
	maxProtectionLines = 10
)

// tellProtectionChanges reads what was added to the audit log and tells the security channels what weakens the protection. It returns how many messages it queued.
func (s *Store) tellProtectionChanges(ctx context.Context) (int, error) {
	sent := 0
	var orgs []string
	rows, err := s.pool.Query(ctx, `WITH c AS (SELECT coalesce((SELECT audit_id FROM security_protection_cursor), (SELECT coalesce(max(id), 0) FROM audit_log)) AS id)
		SELECT DISTINCT a.org_id::text FROM audit_log a, c WHERE a.id > c.id AND a.org_id IS NOT NULL AND a.action = ANY($1)`, protectionActions)
	if err != nil {
		return 0, err
	}
	if orgs, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return 0, err
	}
	// Read before the transaction, like for a finding. An organization that was deleted in the meantime has nobody to tell.
	routes := map[string]*routing{}
	for _, org := range orgs {
		r, err := s.loadRouting(ctx, org)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return 0, err
		}
		routes[org] = r
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		sent = 0
		var mine bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtext('openlog-security-protection'))`).Scan(&mine); err != nil || !mine {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO security_protection_cursor (audit_id) SELECT coalesce(max(id), 0) FROM audit_log ON CONFLICT DO NOTHING`); err != nil {
			return err
		}
		var later int64 // what is left for the next round keeps the cursor before it
		entries, err := readAudit(ctx, tx)
		if err != nil {
			return err
		}
		if len(entries) == protectionRead {
			later = entries[len(entries)-1].id + 1
		}
		byOrg := map[string][]auditEntry{}
		for _, e := range entries {
			byOrg[e.org] = append(byOrg[e.org], e)
		}
		for _, org := range sortedKeys(byOrg) {
			told := false
			if r := routes[org]; r != nil { // otherwise written since the routes were read
				var n int
				if n, told, err = s.tellOrganization(ctx, tx, org, r, byOrg[org]); err != nil {
					return err
				}
				sent += n
			}
			if first := byOrg[org][0].id; !told && (later == 0 || first < later) {
				later = first
			}
		}
		_, err = tx.Exec(ctx, `UPDATE security_protection_cursor SET audit_id = greatest(audit_id, least(CASE WHEN $2 > 0 THEN $2 - 1 END,
			(SELECT max(id) FROM audit_log WHERE id > audit_id AND created_at < now() - make_interval(secs => $1))))`, protectionSettle.Seconds(), later)
		return err
	})
	return sent, err
}

const auditColumns = `a.id, a.org_id::text, a.action, a.target_type, a.target_id, a.actor_email, a.actor_api_key_name, a.ip, a.details, a.created_at`

func scanAudit(row pgx.CollectableRow) (auditEntry, error) {
	var e auditEntry
	return e, row.Scan(&e.id, &e.org, &e.action, &e.targetTyp, &e.target, &e.email, &e.keyName, &e.ip, &e.details, &e.at)
}

func readAudit(ctx context.Context, tx pgx.Tx) ([]auditEntry, error) {
	rows, err := tx.Query(ctx, `SELECT `+auditColumns+` FROM audit_log a, security_protection_cursor c WHERE a.id > c.audit_id AND a.org_id IS NOT NULL AND a.action = ANY($1)
		AND NOT EXISTS (SELECT 1 FROM security_protection_changes x WHERE x.audit_id = a.id) ORDER BY a.id LIMIT $2`, protectionActions, protectionRead)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanAudit)
}

// tellOrganization judges the entries of one organization and queues a message. done is false when it has to be looked at again: somebody is at work, and a message went out
// a moment ago.
func (s *Store) tellOrganization(ctx context.Context, tx pgx.Tx, org string, r *routing, entries []auditEntry) (sent int, done bool, err error) {
	now := s.clock()
	var last *time.Time
	if err := tx.QueryRow(ctx, `SELECT told_at FROM security_protection_state WHERE org_id = $1`, org).Scan(&last); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}
	if last != nil && now.Sub(*last) < protectionGap {
		return 0, false, nil
	}
	type change struct {
		weakened
		e *auditEntry
	}
	var changes []change
	reach := r.securityChannels(now)
	for i := range entries {
		e := &entries[i]
		var before *auditEntry
		if slices.Contains(comparedActions, e.action) {
			actions := []string{e.action}
			if e.action == "security.rule.update" {
				actions = append(actions, "security.rule.create")
			}
			if e.action == "security.scanner.target.update" {
				actions = append(actions, "security.scanner.target.create")
			}
			if e.action == "security.firewall.update" {
				actions = append(actions, "security.firewall.create")
			}
			rows, err := tx.Query(ctx, `SELECT `+auditColumns+` FROM audit_log a WHERE a.org_id = $1 AND a.target_type = $2 AND a.target_id = $3 AND a.action = ANY($4) AND a.id < $5
				ORDER BY a.created_at DESC, a.id DESC LIMIT 1`, org, e.targetTyp, e.target, actions, e.id)
			if err != nil {
				return 0, false, err
			}
			b, err := pgx.CollectOneRow(rows, scanAudit)
			if err == nil {
				before = &b
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return 0, false, err
			}
		}
		for _, w := range e.weakens(before) {
			if w.kind == ProtectionChannelChanged && !slices.ContainsFunc(reach, func(c alert.ChannelRef) bool { return c.ID == w.target }) {
				continue // security messages do not go there
			}
			changes = append(changes, change{w, e})
		}
	}
	// What the routing comes to is compared as a whole: rules, channels and settings can each take one away.
	tell := slices.Clone(reach)
	var moved *auditEntry
	for i := range entries {
		if slices.Contains(routingActions, entries[i].action) {
			moved = &entries[i]
		}
	}
	if moved != nil {
		gone, err := s.lostChannels(ctx, tx, org, reach)
		if err != nil {
			return 0, false, err
		}
		for _, id := range sortedKeys(gone) {
			c := gone[id]
			w := weakened{ProtectionChannelsLess, id, c.Name, nil}
			if c.exists {
				tell = append(tell, alert.ChannelRef{ID: id, Type: c.Type, Enabled: true})
				if c.off {
					w.undo = map[string]any{"enable": true}
				} else if moved.action == "security.settings.update" {
					w.undo = map[string]any{"channel": true}
				}
			}
			changes = append(changes, change{w, moved})
		}
	}
	if len(changes) == 0 {
		return 0, true, nil
	}
	// Pagers are for what somebody has to be woken for, unless there is nothing else.
	people := slices.DeleteFunc(slices.Clone(tell), func(c alert.ChannelRef) bool { return c.Type == notify.TypePagerDuty || c.Type == notify.TypeOpsgenie })
	if len(people) > 0 {
		tell = people
	}
	b := &pgx.Batch{}
	ids := make([]string, len(changes))
	for i, c := range changes {
		b.Queue(`INSERT INTO security_protection_changes (org_id, audit_id, at, kind, target, name, actor_email, actor_api_key_name, actor_ip, undo, told)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT (audit_id, kind, target) DO UPDATE SET told = EXCLUDED.told RETURNING id::text`,
			org, c.e.id, c.e.at, c.kind, c.target, Clean(c.name, 300), c.e.email, c.e.keyName, c.e.ip, nullJSON(c.undo), len(tell)).
			QueryRow(func(row pgx.Row) error { return row.Scan(&ids[i]) })
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return 0, false, err
	}
	if len(tell) == 0 {
		return 0, true, nil // the page of the protection says that nobody is told
	}
	list := make([]ProtectionChange, len(changes))
	for i, c := range changes {
		list[i] = ProtectionChange{ID: ids[i], At: c.e.at, Kind: c.kind, Target: c.target, Name: Clean(c.name, 300), ActorEmail: c.e.email, APIKeyName: c.e.keyName, ActorIP: c.e.ip, CanUndo: c.undo != nil}
	}
	var out []alert.Notification
	for _, c := range tell {
		out = append(out, newNotification(org, c, alert.KindFinding, "protection:"+ids[0]+":"+c.ID, s.protectionEvent(org, r, r.lang(c.ID), list)))
	}
	if _, err := tx.Exec(ctx, `UPDATE security_protection_state SET told_at = $2 WHERE org_id = $1`, org, now); err != nil {
		return 0, false, err
	}
	return len(out), true, alert.Enqueue(ctx, tx, out)
}

func nullJSON(m map[string]any) any {
	if m == nil {
		return nil
	}
	return m
}

type lostChannel struct {
	channelName
	exists, off bool
}

// lostChannels compares the channels that security messages reach now with those of the time before, and keeps the new ones.
func (s *Store) lostChannels(ctx context.Context, tx pgx.Tx, org string, reach []alert.ChannelRef) (map[string]lostChannel, error) {
	now := map[string]channelName{}
	out := map[string]lostChannel{}
	all := map[string]lostChannel{}
	rows, err := tx.Query(ctx, `SELECT id::text, name, type, enabled FROM alert_channels WHERE org_id = $1`, org)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			id string
			on bool
			c  = lostChannel{exists: true}
		)
		if err := rows.Scan(&id, &c.Name, &c.Type, &on); err != nil {
			rows.Close()
			return nil, err
		}
		c.off = !on
		all[id] = c
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, c := range reach {
		now[c.ID] = all[c.ID].channelName
	}
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT channels FROM security_protection_state WHERE org_id = $1`, org).Scan(&raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	before := map[string]channelName{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &before); err != nil {
			return nil, err
		}
	}
	for id, c := range before {
		if _, ok := now[id]; ok {
			continue
		}
		x, ok := all[id]
		if !ok {
			x = lostChannel{channelName: c}
		}
		out[id] = x
	}
	_, err = tx.Exec(ctx, `INSERT INTO security_protection_state (org_id, channels, updated_at) VALUES ($1, $2, $3) ON CONFLICT (org_id) DO UPDATE SET channels = EXCLUDED.channels,
		updated_at = EXCLUDED.updated_at`, org, now, s.clock())
	return out, err
}

// rememberChannels writes down which channels an organization has before anybody changes them: without it the first change would have nothing to be compared with.
func (s *Store) rememberChannels(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT o.id::text FROM organizations o WHERE o.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM security_protection_state x WHERE x.org_id = o.id)
		AND EXISTS (SELECT 1 FROM alert_channels c WHERE c.org_id = o.id) LIMIT 200`)
	if err != nil {
		return err
	}
	orgs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, org := range orgs {
		r, err := s.loadRouting(ctx, org)
		if err != nil {
			return err
		}
		if err := s.inTx(ctx, func(tx pgx.Tx) error {
			_, err := s.lostChannels(ctx, tx, org, r.securityChannels(s.clock()))
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) protectionEvent(org string, r *routing, l notify.Lang, list []ProtectionChange) notify.Event {
	lines := []string{}
	for i, c := range list {
		if i == maxProtectionLines {
			lines = append(lines, l.F("and %d more", len(list)-i))
			break
		}
		lines = append(lines, "- "+protectionText(l, &c))
	}
	first := &list[0]
	lines = append(lines, "", l.F("By: %s", first.by(l)))
	title := l.T("The protection was weakened")
	return notify.Event{Version: "1", Event: notify.EventProtection, Language: string(l), Organization: notify.Org{ID: org, Name: r.orgName},
		Rule: notify.RuleInfo{Name: title, Type: alert.TypeSecurityFinding, Severity: alertSeverity(SeverityHigh)},
		Incident: notify.IncidentInfo{ID: first.ID, State: StatusOpen, URL: s.link("/security/coverage?change=" + first.ID), Summary: strings.Join(lines, "\n"),
			Labels: map[string]string{"alert.severity": alertSeverity(SeverityHigh), "alert.rule_name": "The protection was weakened", "security.change": first.Kind}, OpenedAt: first.At.UTC().Format(time.RFC3339)}}
}

func (c *ProtectionChange) by(l notify.Lang) string {
	who := c.ActorEmail
	if c.APIKeyName != "" {
		who = l.F("API key %s", c.APIKeyName)
	}
	who = orDefault(who, "openlog")
	if c.ActorIP != "" {
		who = l.F("%s from %s", who, c.ActorIP)
	}
	return who
}

var protectionTexts = map[string]string{
	ProtectionRuleOff: "Rule switched off: %s", ProtectionRuleDeleted: "Rule deleted: %s", ProtectionRuleLowered: "Severity of a rule lowered: %s",
	ProtectionChannelsLess: "No security messages any more to the channel %s", ProtectionChannelChanged: "A channel sends to another place now: %s",
	ProtectionThreshold: "Only findings from this severity on are sent at once: %s", ProtectionDigestOff: "Daily digest switched off", ProtectionDecoys: "Decoy SSH accounts removed: %s", ProtectionLogKeep: "The security log is kept for fewer days: %s",
	ProtectionMute: "All alerts and security messages muted: %s", ProtectionLearning: "Learning ended early for the rule %s", ProtectionStrictOff: "Strict mode switched off: %s",
	ProtectionException: "Exception for many findings at once: %s", ProtectionOutboundOff: "New outbound connections are not reported any more", ProtectionInboundOff: "Connections from the internet are not reported any more", ProtectionSensor: "Security sensor removed: %s",
	ProtectionBaseline: "The files of a host count as normal from now on: %s", ProtectionScannerOff: "Scans switched off", ProtectionScannerRemoved: "Scanner removed: %s",
	ProtectionTargetOff: "No longer scanned: %s", ProtectionFirewall: "Firewall switched off or removed for blocking: %s", ProtectionReviewOff: "Reviews with AI switched off",
	ProtectionOriginOff: "The origin of programs is not checked any more", ProtectionCheckOff: "Custom check switched off: %s", ProtectionCheckDeleted: "Custom check deleted: %s",
	ProtectionIdentity: "Host identity lowered to %s", ProtectionTwoFactor: "Two-factor sign-in is not required any more",
	ProtectionBackupOff: "openlog's own backups switched off", ProtectionBackupTestOff: "Restore test of openlog's own backups switched off",
	ProtectionBackupKey: "Encryption key of openlog's own backups changed or removed"}

func protectionText(l notify.Lang, c *ProtectionChange) string {
	t := l.T(protectionTexts[c.Kind])
	if strings.Contains(t, "%s") {
		return fmt.Sprintf(t, oneLine(orDefault(c.Name, c.Target), 200))
	}
	return t
}

// ProtectionChanges lists the changes, the newest first.
func (s *Store) ProtectionChanges(ctx context.Context, orgID string, limit, offset int) ([]ProtectionChange, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_protection_changes WHERE org_id = $1`, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, protectionSelect+` WHERE x.org_id = $1 ORDER BY x.at DESC, x.id LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanProtection)
	if out == nil {
		out = []ProtectionChange{}
	}
	return out, total, err
}

const protectionSelect = `SELECT x.id::text, x.at, x.kind, x.target, x.name, x.actor_email, x.actor_api_key_name, x.actor_ip, x.undo IS NOT NULL AND x.undone_at IS NULL, x.told, x.undone_at, x.undone_email
	FROM security_protection_changes x`

func scanProtection(row pgx.CollectableRow) (ProtectionChange, error) {
	var c ProtectionChange
	return c, row.Scan(&c.ID, &c.At, &c.Kind, &c.Target, &c.Name, &c.ActorEmail, &c.APIKeyName, &c.ActorIP, &c.CanUndo, &c.Told, &c.UndoneAt, &c.UndoneEmail)
}

// UndoProtectionChange restores what a change took away, in the name of who asks. ErrConflict: it was undone already, or cannot be.
func (s *Store) UndoProtectionChange(ctx context.Context, orgID, id string, a Actor) (*ProtectionChange, error) {
	if !validID(id) {
		return nil, ErrNotFound
	}
	var (
		kind, target string
		undo         map[string]any
		undone       *time.Time
	)
	if err := s.pool.QueryRow(ctx, `SELECT kind, target, undo, undone_at FROM security_protection_changes WHERE org_id = $1 AND id = $2`, orgID, id).Scan(&kind, &target, &undo, &undone); err != nil {
		return nil, mapErr(err)
	}
	if undo == nil || undone != nil {
		return nil, ErrConflict
	}
	if err := s.undo(ctx, orgID, kind, target, undo, a); err != nil {
		return nil, err
	}
	if _, err := s.pool.Exec(ctx, `UPDATE security_protection_changes SET undone_at = $3, undone_by = $4, undone_email = $5 WHERE org_id = $1 AND id = $2`, orgID, id, s.clock(), nullID(a.UserID),
		orDefault(a.Email, a.APIKeyName)); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, protectionSelect+` WHERE x.org_id = $1 AND x.id = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scanProtection)
	return &c, err
}

func (s *Store) undo(ctx context.Context, orgID, kind, target string, undo map[string]any, a Actor) error {
	change := func(sql, action, targetType string, details map[string]any, args ...any) error {
		return s.inTx(ctx, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, sql, args...)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrConflict // it is gone since
			}
			b := &pgx.Batch{}
			audit(b, orgID, a, action, targetType, target, details)
			return tx.SendBatch(ctx, b).Close()
		})
	}
	settings := func(f func(x *Settings)) error {
		x, err := s.Settings(ctx, orgID)
		if err != nil {
			return err
		}
		f(x)
		// One that was deleted since cannot be chosen any more.
		rows, err := s.pool.Query(ctx, `SELECT id::text FROM alert_channels WHERE org_id = $1 AND id::text = ANY($2)`, orgID, x.ChannelIDs)
		if err != nil {
			return err
		}
		if x.ChannelIDs, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		_, err = s.UpdateSettings(ctx, orgID, *x, a)
		return err
	}
	switch kind {
	case ProtectionRuleOff:
		return s.SetRuleEnabled(ctx, orgID, target, true, a)
	case ProtectionRuleDeleted:
		src, _ := undo["source"].(string)
		_, err := s.SaveRule(ctx, orgID, "", src, true, a)
		return err
	case ProtectionDigestOff:
		return settings(func(x *Settings) { x.DigestEnabled = true })
	case ProtectionThreshold:
		return settings(func(x *Settings) { x.NotifySeverity, _ = undo["severity"].(string) })
	case ProtectionLogKeep:
		return settings(func(x *Settings) {
			if d, ok := undo["days"].(float64); ok {
				x.LogKeepDays = int(d)
			}
		})
	case ProtectionStrictOff:
		return s.SetRuleStrict(ctx, orgID, target, true, "", a)
	case ProtectionDecoys:
		return settings(func(x *Settings) {
			users, _ := undo["users"].([]any)
			for _, u := range users {
				if name, ok := u.(string); ok {
					x.DecoyUsers = append(x.DecoyUsers, name)
				}
			}
		})
	case ProtectionChannelsLess:
		if undo["enable"] == true {
			return change(`UPDATE alert_channels SET enabled = true, updated_at = now() WHERE org_id = $1 AND id::text = $2`, "alert.channel.update", "alert_channel", map[string]any{"enabled": true}, orgID, target)
		}
		return settings(func(x *Settings) { x.ChannelIDs = append(x.ChannelIDs, target) })
	case ProtectionMute:
		return change(`DELETE FROM alert_mutes WHERE org_id = $1 AND id::text = $2`, "alert.mute.delete", "alert_mute", nil, orgID, target)
	case ProtectionException:
		return s.EndPattern(ctx, orgID, target, a)
	case ProtectionOutboundOff:
		return s.SetOutboundAlerts(ctx, orgID, true, undo["learned"] != false, a)
	case ProtectionInboundOff:
		x, err := s.Inbound(ctx, orgID)
		if err != nil {
			return err
		}
		x.Alerts = true
		_, err = s.SetInbound(ctx, orgID, x, a)
		return err
	case ProtectionScannerOff:
		return change(`UPDATE security_scan_settings SET enabled = true, updated_at = now() WHERE org_id = $1`, "security.scanner.settings.update", "security_scanner", map[string]any{"enabled": true}, orgID)
	case ProtectionTargetOff:
		return change(`UPDATE security_scan_targets SET enabled = true, updated_at = now() WHERE org_id = $1 AND id::text = $2`, "security.scanner.target.update", "security_scan_target",
			map[string]any{"enabled": true}, orgID, target)
	case ProtectionReviewOff:
		return change(`UPDATE security_review_settings SET enabled = provider <> 'own', own_enabled = provider = 'own', automatic = $2, updated_at = now()
			WHERE org_id = $1 AND (provider = 'own' OR api_key <> '')`, "security.review.settings.update", "security_review",
			map[string]any{"enabled": true, "automatic": undo["automatic"] == true}, orgID, undo["automatic"] == true)
	case ProtectionOriginOff:
		return change(`UPDATE security_origin_settings SET state = 'on', updated_at = now() WHERE org_id = $1`, "security.origin.settings.update", "security_origin", map[string]any{"state": OriginOn}, orgID)
	case ProtectionCheckOff:
		return s.SetCheckEnabled(ctx, orgID, target, true, a)
	case ProtectionIdentity:
		mode, _ := undo["mode"].(string)
		return hostidentity.NewPGStore(s.pool).SetMode(ctx, orgID, hostidentity.Mode(mode), hostidentity.Actor{UserID: a.UserID, Email: a.Email, IP: a.IP, APIKeyID: a.APIKeyID, APIKeyName: a.APIKeyName}, s.clock())
	}
	return ErrConflict
}

// SubjectOrganization is the subject of a finding about the organization itself; Subject.ID is its id.
const SubjectOrganization = "organization"

const (
	noChannelEvery = 5 * time.Minute
	// noChannelAfter leaves time to set openlog up.
	noChannelAfter = time.Hour
)

// noChannel keeps a finding while nobody is told about findings. It cannot be told itself; the consoles show it, and so does the page of what is watched.
func (s *sensorRun) noChannel(ctx context.Context) error {
	e, org := s.e, s.st.OrgID
	e.mu.Lock()
	due := s.now.Sub(e.channelsAt[org]) >= noChannelEvery
	e.mu.Unlock()
	if !due {
		return nil
	}
	var since *time.Time
	if err := e.store.pool.QueryRow(ctx, `SELECT least((SELECT min(enrolled_at) FROM host_identities WHERE org_id = $1), (SELECT min(first_seen_at) FROM agent_hosts WHERE org_id = $1),
			(SELECT min(first_contact_at) FROM security_sensors WHERE org_id = $1))`, org).Scan(&since); err != nil {
		return err
	}
	route, err := e.store.loadRouting(ctx, org)
	if err != nil {
		return err
	}
	var obs []Observation
	if since != nil && s.now.Sub(*since) > noChannelAfter && len(route.securityChannels(s.now)) == 0 {
		const text = "no channel is chosen in the security settings, and no routing rule leads a severe finding to one"
		x := hostState{host: org, name: route.orgName, text: text, at: s.now}
		ev := x.event(StateNoChannel)
		for _, o := range s.match(&ev, text) {
			o.Kind, o.Scope, o.HostVerified, o.Subject.Type = KindState, "host-state:"+StateNoChannel, nil, SubjectOrganization
			obs = append(obs, o)
		}
	}
	if _, err := e.store.syncStates(ctx, org, "host-state:"+StateNoChannel, obs); err != nil {
		return err
	}
	e.mu.Lock()
	e.channelsAt[org] = s.now
	e.mu.Unlock()
	return nil
}
