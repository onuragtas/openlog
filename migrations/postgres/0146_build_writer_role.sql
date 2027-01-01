-- openlog:phase expand
-- 0146_build_writer_role: an API key that says what a CI built and does nothing else (docs/contracts/program-origin.md §2, D-176).
--
-- Mixed versions (releases-updates.md §6): an older api pod does not know the role and treats such a key as a viewer, so a key
-- created before the update has finished can read until then. It has no endpoint such a key could write to.

ALTER TABLE api_keys DROP CONSTRAINT IF EXISTS api_keys_role_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_role_check
    CHECK (role IN ('viewer', 'member', 'admin', 'findings_writer', 'scanner', 'security_reader', 'build_writer'));
