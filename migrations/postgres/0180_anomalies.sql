-- openlog:phase expand
-- 0180_anomalies: sudden changes that openlog finds without a rule (docs/contracts/alerting.md §8, D-204).
--
-- The curves are in ClickHouse (anomaly_points); here is what was decided about them. An organization without a row in anomaly_settings has
-- the defaults: on, every area, every change is notified.
--
-- Mixed versions (releases-updates.md §6): older pods do not know the tables. Their incidents have change = NULL, and they show the incidents
-- of this kind with the English summary.

CREATE TABLE IF NOT EXISTS anomaly_settings (
    org_id      uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    enabled     boolean NOT NULL DEFAULT true,
    areas       text[] NOT NULL DEFAULT '{service,web,host,log}',
    sensitivity text NOT NULL DEFAULT 'normal' CHECK (sensitivity IN ('low', 'normal', 'high')),
    notify      text NOT NULL DEFAULT 'all' CHECK (notify IN ('all', 'big', 'none')),
    updated_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- What is normal by somebody's word: it is not watched. signal = '' is every signal of the subject.
CREATE TABLE IF NOT EXISTS anomaly_muted (
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    subject_type text NOT NULL CHECK (subject_type IN ('service', 'site', 'host', 'program')),
    subject_id   text NOT NULL CHECK (length(subject_id) <= 1100),
    environment  text NOT NULL DEFAULT '',
    signal       text NOT NULL DEFAULT '',
    subject_name text NOT NULL DEFAULT '',
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, subject_type, subject_id, environment, signal)
);

CREATE TABLE IF NOT EXISTS anomalies (
    id           uuid PRIMARY KEY,
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- Changes that began together and belong together have the same group, and one incident.
    group_id     uuid NOT NULL,
    incident_id  uuid REFERENCES alert_incidents (id) ON DELETE SET NULL,
    area         text NOT NULL,
    subject_type text NOT NULL,
    subject_id   text NOT NULL,
    subject_name text NOT NULL,
    namespace    text NOT NULL DEFAULT '',
    environment  text NOT NULL DEFAULT '',
    signal       text NOT NULL,
    direction    text NOT NULL CHECK (direction IN ('up', 'down')),
    severity     text NOT NULL CHECK (severity IN ('critical', 'warning')),
    unit         text NOT NULL,
    value        double precision NOT NULL,
    peak         double precision NOT NULL,
    normal_mid   double precision NOT NULL,
    normal_low   double precision NOT NULL,
    normal_high  double precision NOT NULL,
    started_at   timestamptz NOT NULL,
    detected_at  timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL,
    ended_at     timestamptz,
    end_reason   text CHECK (end_reason IN ('recovered', 'new_level', 'expected', 'no_data', 'off')),
    expected     boolean NOT NULL DEFAULT false,
    expected_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    deployment   jsonb,
    why          text[] NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS anomalies_org_idx ON anomalies (org_id, started_at DESC, id);
CREATE INDEX IF NOT EXISTS anomalies_group_idx ON anomalies (group_id);
CREATE INDEX IF NOT EXISTS anomalies_incident_idx ON anomalies (incident_id) WHERE incident_id IS NOT NULL;
-- At most one active change per value and direction.
CREATE UNIQUE INDEX IF NOT EXISTS anomalies_active_uniq ON anomalies (org_id, subject_type, subject_id, environment, signal) WHERE ended_at IS NULL;

-- One row per organization: who looks at it, how far it got and what it covers.
CREATE TABLE IF NOT EXISTS anomaly_state (
    org_id         uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    owner          text NOT NULL DEFAULT '',
    lease_until    timestamptz NOT NULL DEFAULT 'epoch',
    next_at        timestamptz NOT NULL DEFAULT 'epoch',
    -- The last five minutes that were looked at, as unix seconds / 300; 0 = none.
    last_bucket    bigint NOT NULL DEFAULT 0,
    checked_at     timestamptz,
    -- Reading the history goes backwards; back_from is the first bucket that was read.
    back_from      bigint NOT NULL DEFAULT 0,
    back_done      boolean NOT NULL DEFAULT false,
    watched        integer NOT NULL DEFAULT 0,
    learning       integer NOT NULL DEFAULT 0,
    learning_until timestamptz,
    skipped        integer NOT NULL DEFAULT 0,
    last_error     text NOT NULL DEFAULT '',
    -- When the first message went out, which explains what this is.
    explained_at   timestamptz
);
CREATE INDEX IF NOT EXISTS anomaly_state_due_idx ON anomaly_state (next_at);

-- What changed, for an incident without a rule: the consoles and the messages say it in the reader's language.
ALTER TABLE alert_incidents ADD COLUMN IF NOT EXISTS change jsonb;
ALTER TABLE alert_incidents DROP CONSTRAINT IF EXISTS alert_incidents_resolve_reason_check;
ALTER TABLE alert_incidents ADD CONSTRAINT alert_incidents_resolve_reason_check
    CHECK (resolve_reason IN ('recovered', 'manual', 'no_data', 'expired', 'rule_disabled', 'rule_deleted', 'rule_changed', 'expected', 'new_level'));
