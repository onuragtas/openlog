-- openlog:phase expand
-- 0120_security_reader_role: an API key that reads security findings and changes nothing (docs/contracts/security.md §3, D-169).
--
-- Mixed versions (releases-updates.md §6): an older api pod does not know the role and treats such a key as a viewer, so until the
-- update has finished it may answer 403 for findings. It never gains anything.

ALTER TABLE api_keys DROP CONSTRAINT IF EXISTS api_keys_role_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_role_check
    CHECK (role IN ('viewer', 'member', 'admin', 'findings_writer', 'scanner', 'security_reader'));
