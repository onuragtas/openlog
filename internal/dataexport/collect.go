package dataexport

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// document is one JSON file of the archive: SQL returns either a single jsonb value (single) or one jsonb value per
// row (written as a JSON array without holding the rows in memory). Every query selects explicit columns: secrets,
// key hashes, tokens and encrypted values are never exported.
type document struct {
	name   string
	single bool
	sql    string
}

// OrgDocuments are the PostgreSQL files of an organization export ($1 = organization id).
var OrgDocuments = []document{
	{"organization.json", true, `SELECT jsonb_build_object('id', id, 'tenant_id', tenant_id, 'name', name, 'email_language', locale,
		'created_at', created_at, 'updated_at', updated_at) FROM organizations WHERE id::text = $1`},
	{"members.json", false, `SELECT jsonb_build_object('user_id', u.id, 'email', u.email, 'name', u.name, 'role', m.role, 'joined_at', m.created_at,
		'last_login_at', u.last_login_at) FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.org_id::text = $1 ORDER BY u.email`},
	{"invitations.json", false, `SELECT jsonb_build_object('id', i.id, 'email', i.email, 'role', i.role, 'invited_by', coalesce(u.email, ''),
		'created_at', i.created_at, 'expires_at', i.expires_at, 'accepted_at', i.accepted_at, 'revoked_at', i.revoked_at)
		FROM invitations i LEFT JOIN users u ON u.id = i.invited_by WHERE i.org_id::text = $1 ORDER BY i.created_at`},
	{"license_keys.json", false, `SELECT jsonb_build_object('id', k.id, 'name', k.name, 'prefix', k.key_prefix, 'custom', k.custom,
		'created_by', coalesce(u.email, ''), 'created_at', k.created_at, 'last_used_at', k.last_used_at, 'revoked_at', k.revoked_at)
		FROM license_keys k LEFT JOIN users u ON u.id = k.created_by WHERE k.org_id::text = $1 ORDER BY k.created_at`},
	{"api_keys.json", false, `SELECT jsonb_build_object('id', k.id, 'name', k.name, 'prefix', k.key_prefix, 'scope', k.scope,
		'created_by', coalesce(u.email, ''), 'created_at', k.created_at, 'last_used_at', k.last_used_at, 'expires_at', k.expires_at, 'revoked_at', k.revoked_at)
		FROM api_keys k LEFT JOIN users u ON u.id = k.created_by WHERE k.org_id::text = $1 ORDER BY k.created_at`},
	{"dashboards.json", false, `SELECT jsonb_build_object('id', d.id, 'name', d.name, 'description', d.description, 'visibility', d.visibility,
		'variables', d.variables, 'created_by', coalesce(u.email, ''), 'created_at', d.created_at, 'updated_at', d.updated_at,
		'pages', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', p.id, 'name', p.name, 'widgets',
			(SELECT coalesce(jsonb_agg(jsonb_build_object('id', w.id, 'title', w.title, 'visualization', w.visualization, 'x', w.x, 'y', w.y,
				'w', w.w, 'h', w.h, 'query', w.query, 'markdown', w.markdown, 'unit', w.unit, 'thresholds', w.thresholds, 'options', w.options)
				ORDER BY w.position), '[]'::jsonb) FROM dashboard_widgets w WHERE w.page_id = p.id)) ORDER BY p.position), '[]'::jsonb)
			FROM dashboard_pages p WHERE p.dashboard_id = d.id))
		FROM dashboards d LEFT JOIN users u ON u.id = d.created_by WHERE d.org_id::text = $1 ORDER BY d.name`},
	{"dashboard_reports.json", false, `SELECT jsonb_build_object('id', r.id, 'dashboard_id', r.dashboard_id, 'name', r.name, 'frequency', r.frequency,
		'weekday', r.weekday, 'hour', r.hour, 'minute', r.minute, 'timezone', r.timezone, 'recipients', r.recipients, 'language', r.language,
		'time_range', r.time_range, 'variables', r.variables, 'enabled', r.enabled, 'created_at', r.created_at, 'updated_at', r.updated_at)
		FROM dashboard_reports r WHERE r.org_id::text = $1 ORDER BY r.created_at`},
	{"alert_rules.json", false, `SELECT jsonb_build_object('id', r.id, 'name', r.name, 'description', r.description, 'type', r.type,
		'severity', r.severity, 'enabled', r.enabled, 'interval_seconds', r.interval_seconds, 'for_seconds', r.for_seconds,
		'recovery_for_seconds', r.recovery_for_seconds, 'condition', r.condition, 'renotify_interval_seconds', r.renotify_interval_seconds,
		'flapping', r.flapping, 'runbook_url', r.runbook_url, 'labels', r.labels, 'created_by', coalesce(u.email, ''),
		'created_at', r.created_at, 'updated_at', r.updated_at,
		'channel_ids', (SELECT coalesce(jsonb_agg(rc.channel_id), '[]'::jsonb) FROM alert_rule_channels rc WHERE rc.rule_id = r.id))
		FROM alert_rules r LEFT JOIN users u ON u.id = r.created_by WHERE r.org_id::text = $1 ORDER BY r.name`},
	// Channel secrets (webhook URLs, tokens, SMTP passwords) stay out; secret_hints are the masked forms the API shows.
	{"alert_channels.json", false, `SELECT jsonb_build_object('id', c.id, 'name', c.name, 'type', c.type, 'enabled', c.enabled, 'config', c.config,
		'secret_hints', c.secret_hints, 'created_at', c.created_at, 'updated_at', c.updated_at)
		FROM alert_channels c WHERE c.org_id::text = $1 ORDER BY c.name`},
	{"alert_mutes.json", false, `SELECT to_jsonb(m) - 'org_id' - 'created_by' FROM alert_mutes m WHERE m.org_id::text = $1 ORDER BY m.created_at`},
	{"alert_incidents.json", false, `SELECT to_jsonb(i) - 'org_id' - 'acknowledged_by' - 'resolved_by' FROM alert_incidents i
		WHERE i.org_id::text = $1 ORDER BY i.id LIMIT 100000`},
	{"anomaly_settings.json", false, `SELECT to_jsonb(x) - 'org_id' - 'updated_by' FROM anomaly_settings x WHERE x.org_id::text = $1`},
	{"anomaly_muted.json", false, `SELECT to_jsonb(x) - 'org_id' - 'created_by' FROM anomaly_muted x WHERE x.org_id::text = $1 ORDER BY x.created_at, x.subject_id, x.signal`},
	{"anomalies.json", false, `SELECT to_jsonb(x) - 'org_id' - 'expected_by' FROM anomalies x WHERE x.org_id::text = $1 ORDER BY x.started_at, x.id LIMIT 100000`},
	{"security_findings.json", false, `SELECT to_jsonb(f) - 'org_id' - 'fingerprint' - 'assignee_user_id' - 'acknowledged_by' - 'resolved_by'
		|| jsonb_build_object('assignee', coalesce(u.email, '')) FROM security_findings f LEFT JOIN users u ON u.id = f.assignee_user_id
		WHERE f.org_id::text = $1 ORDER BY f.created_at, f.id LIMIT 100000`},
	{"security_exceptions.json", false, `SELECT to_jsonb(e) - 'org_id' - 'owner_user_id' - 'created_by' FROM security_exceptions e
		WHERE e.org_id::text = $1 ORDER BY e.created_at, e.id`},
	{"security_exception_patterns.json", false, `SELECT to_jsonb(p) - 'org_id' - 'owner_user_id' - 'created_by' FROM security_exception_patterns p
		WHERE p.org_id::text = $1 ORDER BY p.created_at, p.id`},
	{"security_protection_changes.json", false, `SELECT to_jsonb(c) - 'org_id' - 'undone_by' - 'undo' FROM security_protection_changes c WHERE c.org_id::text = $1 ORDER BY c.at, c.id LIMIT 100000`},
	// The token that proves a domain is left out: it says who may have the domain scanned.
	{"security_scan_targets.json", false, `SELECT to_jsonb(t) - 'org_id' - 'created_by' - 'verify_token' FROM security_scan_targets t
		WHERE t.org_id::text = $1 ORDER BY t.created_at, t.id`},
	{"security_exposure_settings.json", false, `SELECT to_jsonb(x) - 'org_id' - 'updated_by' FROM security_exposure_settings x WHERE x.org_id::text = $1`},
	{"security_scan_settings.json", false, `SELECT to_jsonb(x) - 'org_id' - 'consent_by' - 'updated_by' FROM security_scan_settings x WHERE x.org_id::text = $1`},
	// Column by column, so that a secret that is added later stays out like the token that is there now.
	{"security_scan_options.json", false, `SELECT jsonb_build_object('nuclei_rate', x.nuclei_rate, 'disabled_scans', x.disabled_scans, 'ct_url', x.ct_url,
		'github_api_url', x.github_api_url, 'github_token_set', x.github_token <> '', 'updated_at', x.updated_at) FROM security_scan_options x WHERE x.org_id::text = $1`},
	// Column by column: keys and the hash of a list's token stay out.
	{"security_firewalls.json", false, `SELECT jsonb_build_object('id', f.id, 'kind', f.kind, 'name', f.name, 'enabled', f.enabled, 'config', f.config, 'key_set', f.secret <> '',
		'token_set', f.token_hash IS NOT NULL, 'created_at', f.created_at, 'updated_at', f.updated_at) FROM security_firewalls f WHERE f.org_id::text = $1 ORDER BY f.created_at, f.id`},
	{"security_block_settings.json", false, `SELECT jsonb_build_object('protected', x.protected, 'updated_at', x.updated_at) FROM security_block_settings x WHERE x.org_id::text = $1`},
	{"security_blocks.json", false, `SELECT to_jsonb(b) - 'org_id' - 'created_by' || jsonb_build_object('firewalls', (SELECT coalesce(jsonb_agg(jsonb_build_object('name', t.name,
		'kind', t.kind, 'state', t.state, 'changed_at', t.changed_at) ORDER BY t.name), '[]'::jsonb) FROM security_block_targets t WHERE t.block_id = b.id))
		FROM security_blocks b WHERE b.org_id::text = $1 ORDER BY b.created_at, b.id LIMIT 100000`},
	{"security_attacks.json", false, `SELECT to_jsonb(a) - 'org_id' || jsonb_build_object('finding_ids', (SELECT coalesce(jsonb_agg(m.finding_id ORDER BY m.joined_at, m.finding_id), '[]')
		FROM security_attack_findings m WHERE m.attack_id = a.id)) FROM security_attacks a WHERE a.org_id::text = $1 ORDER BY a.created_at, a.id LIMIT 100000`},
	{"security_address_settings.json", false, `SELECT jsonb_build_object('lookups', x.lookups, 'abuseipdb_key_set', x.abuseipdb_key <> '', 'updated_at', x.updated_at)
		FROM security_address_settings x WHERE x.org_id::text = $1`},
	{"telegram_links.json", false, `SELECT jsonb_build_object('email', u.email, 'telegram_user_id', l.telegram_user_id, 'telegram_name', l.telegram_name, 'linked_at', l.linked_at)
		FROM telegram_links l JOIN users u ON u.id = l.user_id WHERE l.org_id::text = $1 ORDER BY u.email`},
	{"security_rules.json", false, `SELECT jsonb_build_object('id', r.rule_id, 'source', r.source_yaml, 'enabled', r.enabled, 'strict_since', r.strict_since,
		'strict_severity', r.strict_severity, 'created_at', r.created_at, 'updated_at', r.updated_at) FROM security_rules r WHERE r.org_id::text = $1 ORDER BY r.rule_id`},
	{"security_checks.json", false, `SELECT jsonb_build_object('id', c.id, 'type', c.type, 'origin', c.origin, 'enabled', c.enabled, 'version', c.version, 'definition', c.definition,
		'created_at', c.created_at, 'updated_at', c.updated_at) FROM security_checks c WHERE c.org_id::text = $1 ORDER BY c.id`},
	{"security_sensors.json", false, `SELECT to_jsonb(x) - 'org_id' FROM security_sensors x WHERE x.org_id::text = $1 ORDER BY x.host_id`},
	{"network_machines.json", false, `SELECT to_jsonb(m) - 'org_id' - 'decided_by' FROM network_machines m WHERE m.org_id::text = $1 ORDER BY m.first_seen_at, m.id`},
	{"network_discovery.json", false, `SELECT jsonb_build_object('alert_new', d.alert_new, 'updated_at', d.updated_at) FROM network_discovery d WHERE d.org_id::text = $1`},
	{"security_ports.json", false, `SELECT to_jsonb(x) - 'org_id' - 'decided_by' FROM security_ports x WHERE x.org_id::text = $1 AND x.state = 'expected' ORDER BY x.host_id, x.port, x.protocol, x.program`},
	{"security_outbound_rules.json", false, `SELECT to_jsonb(r) - 'org_id' - 'created_by' || jsonb_build_object('destination', regexp_replace(r.destination, '^udp:', ''), 'protocol', CASE WHEN r.destination LIKE 'udp:%' THEN 'udp' ELSE '' END) FROM security_outbound_rules r WHERE r.org_id::text = $1 ORDER BY r.created_at, r.id`},
	{"security_expected.json", false, `SELECT to_jsonb(x) - 'org_id' - 'created_by' - 'ended_by' FROM security_expected x WHERE x.org_id::text = $1 ORDER BY x.created_at, x.id`},
	{"security_learned.json", false, `SELECT to_jsonb(x) - 'org_id' FROM security_learned_items x WHERE x.org_id::text = $1 ORDER BY x.rule_id, x.host_id, x.value, x.item`},
	// Column by column: the mailbox's password is in this table.
	{"security_dmarc_settings.json", false, `SELECT jsonb_build_object('min_messages', x.min_messages, 'host', x.host, 'username', x.username, 'folder', x.folder,
		'password_set', x.password <> '', 'updated_at', x.updated_at) FROM security_dmarc_settings x WHERE x.org_id::text = $1`},
	{"security_dmarc_reports.json", false, `SELECT to_jsonb(r) - 'org_id' || jsonb_build_object('rows', (SELECT coalesce(jsonb_agg(to_jsonb(x) - 'report' ORDER BY x.address), '[]'::jsonb)
		FROM security_dmarc_rows x WHERE x.report = r.id)) FROM security_dmarc_reports r WHERE r.org_id::text = $1 ORDER BY r.end_at, r.id`},
	{"security_dmarc_allowed.json", false, `SELECT to_jsonb(r) - 'org_id' - 'created_by' FROM security_dmarc_allowed r WHERE r.org_id::text = $1 ORDER BY r.created_at, r.id`},
	{"security_origin_settings.json", false, `SELECT to_jsonb(x) - 'org_id' - 'updated_by' FROM security_origin_settings x WHERE x.org_id::text = $1`},
	{"security_builds.json", false, `SELECT to_jsonb(b) - 'org_id' - 'api_key_id' || jsonb_build_object('artifacts', (SELECT coalesce(jsonb_agg(to_jsonb(a) - 'org_id' - 'build_id'
		ORDER BY a.sha256), '[]'::jsonb) FROM security_build_artifacts a WHERE a.build_id = b.id)) FROM security_builds b WHERE b.org_id::text = $1 ORDER BY b.received_at, b.id`},
	{"security_origin_items.json", false, `SELECT to_jsonb(x) - 'org_id' FROM security_origin_items x WHERE x.org_id::text = $1 ORDER BY x.host_id, x.kind, x.name, x.hash`},
	// Without the key of the Anthropic account.
	{"security_review_settings.json", false, `SELECT jsonb_build_object('enabled', x.enabled, 'automatic', x.automatic, 'questions', x.questions, 'model', x.model, 'language', x.language,
		'daily_limit', x.daily_limit, 'api_key_set', x.api_key <> '', 'consent_version', x.consent_version, 'consent_at', x.consent_at, 'provider', x.provider,
		'own_enabled', x.own_enabled, 'own_consent_version', x.own_consent_version, 'own_consent_at', x.own_consent_at, 'updated_at', x.updated_at)
		FROM security_review_settings x WHERE x.org_id::text = $1`},
	{"security_reviews.json", false, `SELECT to_jsonb(r) - 'org_id' - 'requested_by' - 'owner' - 'session' - 'lease_until' - 'reply_channel_id' - 'reply_message_id' - 'reply_thread_id' FROM security_reviews r
		WHERE r.org_id::text = $1 ORDER BY r.requested_at, r.id LIMIT 100000`},
	{"security_questions.json", false, `SELECT to_jsonb(q) - 'org_id' - 'asked_by' - 'owner' - 'session' - 'lease_until' - 'reply_channel_id' - 'reply_message_id' - 'reply_thread_id'
		FROM security_questions q WHERE q.org_id::text = $1 ORDER BY q.asked_at, q.id LIMIT 100000`},
	{"security_review_notes.json", false, `SELECT to_jsonb(n) - 'org_id' - 'created_by' - 'updated_by' FROM security_review_notes n
		WHERE n.org_id::text = $1 ORDER BY n.created_at, n.id`},
	// Client secrets and SP private keys are encrypted columns that are not selected.
	{"sso.json", true, `SELECT jsonb_build_object(
		'connections', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', c.id, 'protocol', c.protocol, 'name', c.name, 'enabled', c.enabled,
			'config', c.config, 'email_attribute', c.email_attribute, 'name_attribute', c.name_attribute, 'groups_attribute', c.groups_attribute,
			'jit_enabled', c.jit_enabled, 'default_role', c.default_role, 'session_max_age_seconds', c.session_max_age_seconds, 'enforce', c.enforce,
			'allow_external_invitations', c.allow_external_invitations, 'created_at', c.created_at, 'updated_at', c.updated_at) ORDER BY c.created_at), '[]'::jsonb)
			FROM sso_connections c WHERE c.org_id::text = $1),
		'domains', (SELECT coalesce(jsonb_agg(jsonb_build_object('domain', d.domain, 'connection_id', d.connection_id, 'verified_at', d.verified_at,
			'verification_method', d.verification_method, 'created_at', d.created_at) ORDER BY d.domain), '[]'::jsonb) FROM sso_domains d WHERE d.org_id::text = $1),
		'role_mappings', (SELECT coalesce(jsonb_agg(jsonb_build_object('group', r.group_name, 'role', r.role, 'connection_id', r.connection_id)
			ORDER BY r.group_name), '[]'::jsonb) FROM sso_role_mappings r WHERE r.org_id::text = $1),
		'scim_tokens', (SELECT coalesce(jsonb_agg(jsonb_build_object('id', t.id, 'name', t.name, 'prefix', t.key_prefix, 'created_at', t.created_at,
			'last_used_at', t.last_used_at, 'expires_at', t.expires_at, 'revoked_at', t.revoked_at) ORDER BY t.created_at), '[]'::jsonb)
			FROM scim_tokens t WHERE t.org_id::text = $1))`},
	{"plan.json", true, `SELECT jsonb_build_object(
		'plan', (SELECT to_jsonb(p) - 'org_id' - 'updated_by' FROM org_plans p WHERE p.org_id::text = $1),
		'query_limits', (SELECT to_jsonb(q) - 'org_id' - 'updated_by' FROM org_query_limits q WHERE q.org_id::text = $1),
		'tail_sampling_policy', (SELECT to_jsonb(t) - 'org_id' - 'updated_by' FROM tail_sampling_policies t WHERE t.org_id::text = $1))`},
	{"audit_log.json", false, `SELECT jsonb_build_object('id', a.id, 'actor_email', a.actor_email, 'action', a.action, 'target_type', a.target_type,
		'target_id', a.target_id, 'details', a.details, 'ip', a.ip, 'created_at', a.created_at)
		FROM audit_log a WHERE a.org_id::text = $1 ORDER BY a.created_at, a.id`},
}

// UserDocuments are the files of a personal export ($1 = user id).
var UserDocuments = []document{
	{"profile.json", true, `SELECT jsonb_build_object('id', id, 'email', email, 'name', name, 'language', CASE WHEN locale_explicit THEN locale ELSE 'auto' END,
		'request_language', locale, 'has_password', password_hash IS NOT NULL, 'email_verified_at', email_verified_at, 'created_at', created_at,
		'updated_at', updated_at, 'last_login_at', last_login_at, 'disabled_at', disabled_at,
		'two_factor_since', (SELECT t.confirmed_at FROM user_two_factor t WHERE t.user_id = users.id)) FROM users WHERE id::text = $1`},
	{"memberships.json", false, `SELECT jsonb_build_object('organization_id', o.id, 'organization_name', o.name, 'tenant_id', o.tenant_id,
		'role', m.role, 'joined_at', m.created_at) FROM memberships m JOIN organizations o ON o.id = m.org_id WHERE m.user_id::text = $1 ORDER BY m.created_at`},
	// Session metadata only: token hashes and CSRF tokens are never exported.
	{"sessions.json", false, `SELECT jsonb_build_object('id', s.id, 'created_at', s.created_at, 'last_seen_at', s.last_seen_at, 'expires_at', s.expires_at,
		'revoked_at', s.revoked_at, 'ip', s.ip, 'user_agent', s.user_agent, 'auth_method', s.auth_method, 'organization_id', s.org_id)
		FROM sessions s WHERE s.user_id::text = $1 ORDER BY s.created_at`},
	{"api_keys.json", false, `SELECT jsonb_build_object('id', k.id, 'organization_id', k.org_id, 'name', k.name, 'prefix', k.key_prefix,
		'created_at', k.created_at, 'last_used_at', k.last_used_at, 'expires_at', k.expires_at, 'revoked_at', k.revoked_at)
		FROM api_keys k WHERE k.created_by::text = $1 ORDER BY k.created_at`},
	{"invitations.json", false, `SELECT jsonb_build_object('organization_id', i.org_id, 'email', i.email, 'role', i.role, 'created_at', i.created_at,
		'expires_at', i.expires_at, 'accepted_at', i.accepted_at, 'revoked_at', i.revoked_at)
		FROM invitations i JOIN users u ON u.email = i.email WHERE u.id::text = $1 ORDER BY i.created_at`},
	{"sso_identities.json", true, `SELECT jsonb_build_object(
		'scim_users', (SELECT coalesce(jsonb_agg(jsonb_build_object('organization_id', s.org_id, 'user_name', s.user_name, 'external_id', s.external_id,
			'active', s.active, 'display_name', s.display_name, 'given_name', s.given_name, 'family_name', s.family_name,
			'created_at', s.created_at, 'updated_at', s.updated_at)), '[]'::jsonb) FROM scim_users s WHERE s.user_id::text = $1),
		'sso_sessions', (SELECT coalesce(jsonb_agg(jsonb_build_object('connection_id', x.connection_id, 'organization_id', x.org_id, 'subject', x.subject,
			'created_at', x.created_at)), '[]'::jsonb) FROM sso_sessions x WHERE x.user_id::text = $1))`},
	{"telegram_links.json", false, `SELECT jsonb_build_object('organization_id', l.org_id, 'telegram_user_id', l.telegram_user_id, 'telegram_name', l.telegram_name,
		'linked_at', l.linked_at) FROM telegram_links l WHERE l.user_id::text = $1 ORDER BY l.linked_at`},
	{"comments.json", false, `SELECT jsonb_build_object('organization_id', c.org_id, 'body', c.body, 'created_at', c.created_at)
		FROM apm_error_group_comments c WHERE c.author_user_id::text = $1 ORDER BY c.created_at`},
	{"audit_log.json", false, `SELECT jsonb_build_object('organization_id', a.org_id, 'actor_email', a.actor_email, 'action', a.action,
		'target_type', a.target_type, 'target_id', a.target_id, 'details', a.details, 'ip', a.ip, 'created_at', a.created_at)
		FROM audit_log a WHERE a.actor_user_id::text = $1 OR (a.target_type = 'user' AND a.target_id = $1) ORDER BY a.created_at, a.id`},
}

// writeDocuments writes docs into zw and returns the file names.
func writeDocuments(ctx context.Context, pool *pgxpool.Pool, zw *zip.Writer, prefix string, docs []document, arg string, now time.Time) ([]string, error) {
	var names []string
	for _, d := range docs {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: prefix + d.name, Method: zip.Deflate, Modified: now})
		if err != nil {
			return nil, err
		}
		if err := writeDocument(ctx, pool, w, d, arg); err != nil {
			return nil, fmt.Errorf("%s: %w", d.name, err)
		}
		names = append(names, prefix+d.name)
	}
	return names, nil
}

func writeDocument(ctx context.Context, pool *pgxpool.Pool, w io.Writer, d document, arg string) error {
	if d.single {
		var raw []byte
		err := pool.QueryRow(ctx, d.sql, arg).Scan(&raw)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if raw == nil {
			raw = []byte("null")
		}
		_, err = w.Write(append(raw, '\n'))
		return err
	}
	rows, err := pool.Query(ctx, d.sql, arg)
	if err != nil {
		return err
	}
	defer rows.Close()
	if _, err := io.WriteString(w, "["); err != nil {
		return err
	}
	first := true
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		sep := ",\n"
		if first {
			sep, first = "\n", false
		}
		if _, err := io.WriteString(w, sep); err != nil {
			return err
		}
		if _, err := w.Write(raw); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = io.WriteString(w, "\n]\n")
	return err
}
