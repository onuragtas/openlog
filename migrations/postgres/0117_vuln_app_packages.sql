-- openlog:phase expand
-- 0117_vuln_app_packages: which application libraries the stored advisories were looked up for (D-164).
--
-- The exports of the language ecosystems are large (npm's has hundreds of thousands of advisories), so only those about libraries
-- that some application uses are kept in `vulnerabilities`, under the source 'osv-apps'. This is the list of those libraries. One that is
-- missing here was not checked yet, which is a different answer from "nothing known". Names only, and like the catalog they
-- belong to the installation and not to an organization; nothing says who uses a library.
--
-- Mixed versions (releases-updates.md §6): a new table, which an older api neither reads nor writes.

CREATE TABLE IF NOT EXISTS vulnerability_app_packages (
    ecosystem   text NOT NULL CHECK (length(ecosystem) BETWEEN 1 AND 64),
    -- As the ecosystem compares names (PyPI: lower case, one dash).
    package     text NOT NULL CHECK (length(package) BETWEEN 1 AND 256),
    checked_at  timestamptz NOT NULL,
    PRIMARY KEY (ecosystem, package)
);
