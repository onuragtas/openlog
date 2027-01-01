-- openlog:phase expand
-- 0127_security_scan_options: what the scanner is told from the console instead of from its environment (docs/contracts/scanner.md §2, D-170).
--
-- A table of its own and not columns of security_scan_settings, because the data export of an older api pod writes every column of that one.

CREATE TABLE IF NOT EXISTS security_scan_options (
    org_id               uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    nuclei_rate          integer CHECK (nuclei_rate BETWEEN 1 AND 500), -- NULL = the default
    disabled_scans       text[] NOT NULL DEFAULT '{}',
    ct_url               text NOT NULL DEFAULT '' CHECK (length(ct_url) <= 300), -- '' = the default, 'off' = none
    github_api_url       text NOT NULL DEFAULT '' CHECK (length(github_api_url) <= 300), -- '' = https://api.github.com
    -- Encrypted with OPENLOG_SECRETS_KEY, for this organization and github_api_url only; '' = none.
    github_token         text NOT NULL DEFAULT '',
    github_token_set_at  timestamptz,
    github_token_email   text NOT NULL DEFAULT '',
    -- Goes up with every change, so that a scanner asks for the settings only then.
    revision             bigint NOT NULL DEFAULT 1,
    updated_by           uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at           timestamptz NOT NULL DEFAULT now()
);
