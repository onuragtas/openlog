-- openlog:phase expand
-- 0154_vuln_fix_blocked: why installing the fixed version does nothing on a host (D-182, 0110).
--
-- `fix_blocked` names the affected packages that an ordinary update leaves as they are, with the reason: dropped (the
-- distribution builds the newer source without the package), held, not_offered (the host's repositories do not have the fix) or
-- others_fixed (another package of the source has it, and the agent does not know what the repositories offer). `offered` is
-- the newest version the repositories have, '' when they have nothing newer than what is installed. `fix_state` stays what it
-- was, because an older API reads a state it does not know as "no fix".
--
-- Mixed versions: older matchers do not write the columns, older API servers do not read them.

ALTER TABLE openlog.host_vulnerabilities_local ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS fix_blocked Map(LowCardinality(String), LowCardinality(String)) AFTER fix_installed,
    ADD COLUMN IF NOT EXISTS offered     String CODEC(ZSTD(1)) AFTER fix_blocked;

ALTER TABLE openlog.host_vulnerabilities ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS fix_blocked Map(LowCardinality(String), LowCardinality(String)) AFTER fix_installed,
    ADD COLUMN IF NOT EXISTS offered     String AFTER fix_blocked;
