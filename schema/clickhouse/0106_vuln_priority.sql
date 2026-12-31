-- openlog:phase expand
-- 0106_vuln_priority: what decides which finding to fix first (D-159, 0100_host_vulns).
--
-- `exploited` comes from the KEV catalog, `epss` from the EPSS scores, `running` and `exposed` from the host's own
-- inventory. Each of the three states has a third value, 'unknown', and it is the default: a row written before
-- this migration, a feed that never synced and a library no process can be tied to all say "not known", which is a
-- different answer from "no". `epss` is -1 when there is no score, because 0 is one.
--
-- Mixed versions: older matchers do not write the columns, older API servers do not read them.

ALTER TABLE openlog.host_vulnerabilities_local ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS exploited       LowCardinality(String) DEFAULT 'unknown' AFTER summary,
    ADD COLUMN IF NOT EXISTS exploited_since Date DEFAULT toDate(0) AFTER exploited,
    ADD COLUMN IF NOT EXISTS ransomware      Bool DEFAULT false AFTER exploited_since,
    ADD COLUMN IF NOT EXISTS epss            Float32 DEFAULT -1 CODEC(ZSTD(1)) AFTER ransomware,
    ADD COLUMN IF NOT EXISTS epss_percentile Float32 DEFAULT -1 CODEC(ZSTD(1)) AFTER epss,
    ADD COLUMN IF NOT EXISTS running         LowCardinality(String) DEFAULT 'unknown' AFTER epss_percentile,
    ADD COLUMN IF NOT EXISTS exposed         LowCardinality(String) DEFAULT 'unknown' AFTER running,
    ADD COLUMN IF NOT EXISTS evidence        String CODEC(ZSTD(1)) AFTER exposed;

ALTER TABLE openlog.host_vulnerabilities ON CLUSTER '{cluster}'
    ADD COLUMN IF NOT EXISTS exploited       LowCardinality(String) DEFAULT 'unknown' AFTER summary,
    ADD COLUMN IF NOT EXISTS exploited_since Date DEFAULT toDate(0) AFTER exploited,
    ADD COLUMN IF NOT EXISTS ransomware      Bool DEFAULT false AFTER exploited_since,
    ADD COLUMN IF NOT EXISTS epss            Float32 DEFAULT -1 AFTER ransomware,
    ADD COLUMN IF NOT EXISTS epss_percentile Float32 DEFAULT -1 AFTER epss,
    ADD COLUMN IF NOT EXISTS running         LowCardinality(String) DEFAULT 'unknown' AFTER epss_percentile,
    ADD COLUMN IF NOT EXISTS exposed         LowCardinality(String) DEFAULT 'unknown' AFTER running,
    ADD COLUMN IF NOT EXISTS evidence        String AFTER exposed;
