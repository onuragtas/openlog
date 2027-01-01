-- openlog:phase expand
-- 0160_security_scan_facts: what a scan saw the last time, so that the next one can say what is new (docs/contracts/scanner.md §4.4, D-187).
--
-- Mixed versions (releases-updates.md §6): new tables, and columns with a default. An older api pod neither reads nor fills them; the scans it hands out
-- are compared with nothing and run in the time window as before.

-- One list of one kind, such as the deploy keys of a repository. Its first arrival is the baseline and says nothing.
CREATE TABLE IF NOT EXISTS security_scan_fact_sets (
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    scan         text NOT NULL CHECK (length(scan) BETWEEN 1 AND 40),
    scope        text NOT NULL CHECK (length(scope) BETWEEN 1 AND 512),
    kind         text NOT NULL CHECK (length(kind) BETWEEN 1 AND 40),
    grp          text NOT NULL DEFAULT '' CHECK (length(grp) <= 300),
    baseline_at  timestamptz NOT NULL,
    seen_at      timestamptz NOT NULL,
    PRIMARY KEY (org_id, scan, scope, kind, grp)
);

CREATE TABLE IF NOT EXISTS security_scan_facts (
    org_id         uuid NOT NULL,
    scan           text NOT NULL,
    scope          text NOT NULL,
    kind           text NOT NULL,
    grp            text NOT NULL DEFAULT '',
    key            text NOT NULL CHECK (length(key) BETWEEN 1 AND 300),
    name           text NOT NULL DEFAULT '' CHECK (length(name) <= 300),
    value          text NOT NULL DEFAULT '' CHECK (length(value) <= 2000),
    first_seen_at  timestamptz NOT NULL,
    last_seen_at   timestamptz NOT NULL,
    -- A complete list no longer had it. When it comes back it is new again.
    gone_at        timestamptz,
    PRIMARY KEY (org_id, scan, scope, kind, grp, key),
    FOREIGN KEY (org_id, scan, scope, kind, grp) REFERENCES security_scan_fact_sets (org_id, scan, scope, kind, grp) ON DELETE CASCADE
);

-- A scan that only reads public records or an API: it runs several times a day, outside the time window and while the machine is busy.
ALTER TABLE security_scan_jobs ADD COLUMN IF NOT EXISTS light boolean NOT NULL DEFAULT false;
-- Newer templates of Nuclei are fetched without waiting for a release of openlog.
ALTER TABLE security_scan_options ADD COLUMN IF NOT EXISTS nuclei_updates boolean NOT NULL DEFAULT true;
-- Accounts and domains that wait for their next night are looked at now. An older api pod still waits for the window.
UPDATE security_scan_checks SET next_run_at = now() WHERE scan IN ('github', 'domain') AND next_run_at > now();
