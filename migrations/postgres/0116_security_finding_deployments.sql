-- openlog:phase expand
-- 0116_security_finding_deployments: which findings report a change on a host, and the deployments that change happened next to
-- (docs/contracts/security.md §9, D-164).
--
-- Mixed versions (releases-updates.md §6): an older binary neither reads nor writes the columns. A finding it writes has
-- is_change = false and is not looked at, which is what happened before this migration.

ALTER TABLE security_findings
    ADD COLUMN IF NOT EXISTS is_change              boolean NOT NULL DEFAULT false,
    -- [{"service": "...", "version": "...", "previous_version": "...", "at": "..."}], at most 3. It labels and sorts findings of
    -- equal severity; it never changes a severity, a due date, a status or a notification.
    ADD COLUMN IF NOT EXISTS deployments            jsonb NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS deployments_checked_at timestamptz;

-- The work list: changes whose window may still get a deployment.
CREATE INDEX IF NOT EXISTS security_findings_deployments_idx ON security_findings (last_seen_at) WHERE is_change AND subject_type = 'host';
