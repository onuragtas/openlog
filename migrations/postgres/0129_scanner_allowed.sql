-- openlog:phase expand
-- 0129_scanner_allowed: organizations that may scan in an installation that is open to others (docs/contracts/scanner.md, D-171).
--
-- Mixed versions: an older api pod does not read it and keeps the scanner switched off.

ALTER TABLE org_saas_state ADD COLUMN IF NOT EXISTS scanner_allowed boolean NOT NULL DEFAULT false;
