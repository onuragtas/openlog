-- openlog:phase expand
-- 0161_security_outside_view: the images that run in containers, and which ports of the own public addresses the internet reaches
-- (docs/contracts/security.md §15 and §16, D-187).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older binary neither fills nor reads them.

-- One row per image of an organization that runs somewhere, replaced by every match of the vulnerability matcher (internal/vuln/images.go).
CREATE TABLE IF NOT EXISTS container_images (
    tenant_id    text NOT NULL,
    image_id     text NOT NULL CHECK (length(image_id) BETWEEN 1 AND 200),
    refs         text[] NOT NULL DEFAULT '{}',
    -- [{"host_id": …, "host_name": …, "containers": […]}]
    hosts        jsonb NOT NULL DEFAULT '[]'::jsonb,
    os_id        text NOT NULL DEFAULT '',
    os_version   text NOT NULL DEFAULT '',
    os_name      text NOT NULL DEFAULT '',
    versions     jsonb NOT NULL DEFAULT '{}'::jsonb,
    go_version   text NOT NULL DEFAULT '',
    packages     integer NOT NULL DEFAULT 0,
    -- covered, partial or none, with the reason; as for hosts.
    coverage     text NOT NULL DEFAULT '',
    reason       text NOT NULL DEFAULT '',
    -- The packages with known vulnerabilities, worst first: [{"package", "version", "fixed_in", "severity", "cves", "exploited"}]
    vulnerable   jsonb NOT NULL DEFAULT '[]'::jsonb,
    matched_at   timestamptz NOT NULL,
    PRIMARY KEY (tenant_id, image_id)
);

CREATE TABLE IF NOT EXISTS security_exposure_settings (
    org_id         uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    -- Off: an address goes to somebody else only when a person decided so.
    enabled        boolean NOT NULL DEFAULT false,
    -- Addresses that no host reports, such as the one of a router in front of them.
    addresses      text[] NOT NULL DEFAULT '{}' CHECK (cardinality(addresses) <= 50),
    -- Ports that are meant to be open.
    allowed_ports  integer[] NOT NULL DEFAULT '{22,80,443}' CHECK (cardinality(allowed_ports) <= 100),
    updated_by     uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS security_exposure (
    org_id        uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    address       inet NOT NULL,
    -- '' = entered by a person.
    host_id       text NOT NULL DEFAULT '',
    source        text NOT NULL CHECK (source IN ('host', 'manual')),
    name          text NOT NULL DEFAULT '' CHECK (length(name) <= 300),
    listed_at     timestamptz NOT NULL,
    asked_at      timestamptz,
    -- The last answer; NULL = there was none yet. known is false when the index has nothing about the address.
    answered_at   timestamptz,
    known         boolean NOT NULL DEFAULT false,
    ports         integer[] NOT NULL DEFAULT '{}',
    cves          text[] NOT NULL DEFAULT '{}',
    tags          text[] NOT NULL DEFAULT '{}',
    error         text NOT NULL DEFAULT '' CHECK (length(error) <= 300),
    PRIMARY KEY (org_id, address)
);
CREATE INDEX IF NOT EXISTS security_exposure_due_idx ON security_exposure (asked_at);
