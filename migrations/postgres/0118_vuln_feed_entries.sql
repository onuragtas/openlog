-- openlog:phase expand
-- 0118_vuln_feed_entries: reading a distribution's whole advisory export without downloading it whole every time (D-165).
--
-- OSV's per-release exports ("Debian:12/all.zip") have not been updated since October 2024; only the export of the whole
-- distribution is. Ubuntu's is a gigabyte, so the sync reads the archive's directory, compares the checksum of every
-- advisory with the one it saw last, and fetches what changed.
--
-- Mixed versions (releases-updates.md §6): older binaries keep reading the frozen exports into the same tables; the
-- next sync of a new one puts right what they wrote.

CREATE TABLE IF NOT EXISTS vulnerability_feed_entries (
    -- The export's name: "Debian", "Ubuntu".
    ecosystem text NOT NULL CHECK (length(ecosystem) BETWEEN 1 AND 128),
    id        text NOT NULL CHECK (length(id) BETWEEN 1 AND 128),
    crc       bigint NOT NULL,
    PRIMARY KEY (ecosystem, id)
);

-- What was kept of the export (releases, kernels, version of the parser). When that has to grow, the whole export is
-- read again, because an unchanged advisory can have something to say about the new release.
ALTER TABLE vulnerability_sync ADD COLUMN IF NOT EXISTS scope text NOT NULL DEFAULT '';

ALTER TABLE vulnerability_affected
    -- The subscription the fixed version needs: "Ubuntu Pro", "SUSE LTSS"; '' for everybody's repositories.
    ADD COLUMN IF NOT EXISTS subscription text NOT NULL DEFAULT '' CHECK (length(subscription) <= 64),
    -- What the distribution says about a flaw it does not fix ("unimportant", "end-of-life").
    ADD COLUMN IF NOT EXISTS urgency text NOT NULL DEFAULT '' CHECK (length(urgency) <= 64),
    -- The module stream ("nodejs:18") a modular rpm's advisory is about.
    ADD COLUMN IF NOT EXISTS module text NOT NULL DEFAULT '' CHECK (length(module) <= 128);
