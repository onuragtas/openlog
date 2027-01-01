-- openlog:phase expand
-- 0121_synthetic_secret_headers: values of request headers that can carry a credential leave synthetic_checks.headers
-- (docs/contracts/api.md "Synthetic monitoring", D-169).
--
-- secret_headers is the encrypted JSON object of names and values, sealed with OPENLOG_SECRETS_KEY for this organization, check and
-- target host. secret_header_names is what the API shows of it. Without a key the values stay in headers and only the API hides them.
--
-- Mixed versions (releases-updates.md §6): an older binary reads headers only. Existing rows are therefore moved by a job an hour after the
-- api started, not here. While an older pod is the leader, a check written by a newer one runs without its secret headers; an older
-- pod that changes a check leaves the column alone, and if it changed the host the value no longer decrypts.

ALTER TABLE synthetic_checks
    ADD COLUMN IF NOT EXISTS secret_headers text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS secret_headers_key_id text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS secret_header_names text[] NOT NULL DEFAULT '{}';
