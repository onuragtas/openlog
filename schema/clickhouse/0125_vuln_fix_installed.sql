-- openlog:phase expand
-- 0125_vuln_fix_installed: whether a fixed kernel is already on the host and only the reboot is missing (D-167, 0110).
--
-- `fix_installed` is the release of the newest installed kernel that does not have the flaw and is not the running one
-- ("6.8.0-51-generic"), '' without one. '' is also a row written before this migration, and the work then reads "update and
-- reboot", which is right in both cases.
--
-- Mixed versions: older matchers do not write the column, older API servers do not read it.

ALTER TABLE openlog.host_vulnerabilities_local ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS fix_installed String CODEC(ZSTD(1)) AFTER subscription_fix;

ALTER TABLE openlog.host_vulnerabilities ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS fix_installed String AFTER subscription_fix;
