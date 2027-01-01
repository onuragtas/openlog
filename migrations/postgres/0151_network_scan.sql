-- openlog:phase expand
-- 0151_network_scan: a private network as a target of openlog-scanner (docs/contracts/discovery.md §3, D-179).
--
-- Mixed versions: the constraints only allow more. An older api pod hands such a target out without an address, which the scanner refuses,
-- and only to a scanner that is newer than itself.

ALTER TABLE security_scan_targets DROP CONSTRAINT IF EXISTS security_scan_targets_kind_check;
ALTER TABLE security_scan_targets ADD CONSTRAINT security_scan_targets_kind_check CHECK (kind IN ('host', 'domain', 'image', 'github', 'network'));
ALTER TABLE security_scan_checks DROP CONSTRAINT IF EXISTS security_scan_checks_scan_check;
ALTER TABLE security_scan_checks ADD CONSTRAINT security_scan_checks_scan_check CHECK (scan IN ('openvas', 'nuclei', 'domain', 'trivy', 'github', 'discovery'));
