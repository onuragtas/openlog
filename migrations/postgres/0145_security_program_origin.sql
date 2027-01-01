-- openlog:phase expand
-- 0145_security_program_origin: what a CI built, what runs on the hosts, and whether the two agree (docs/contracts/program-origin.md, D-176).
--
-- Mixed versions (releases-updates.md §6): only new tables. An older openlog-alert ignores the sensor's reports about programs; the sensor sends a
-- complete one every hour, so nothing is missing for longer than that after the update.

CREATE TABLE IF NOT EXISTS security_builds (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    job          text NOT NULL CHECK (length(job) BETWEEN 1 AND 300),
    build        text NOT NULL CHECK (length(build) BETWEEN 1 AND 100),
    commit_id    text NOT NULL DEFAULT '' CHECK (length(commit_id) <= 64),
    built_at     timestamptz NOT NULL,
    received_at  timestamptz NOT NULL,
    -- Nobody built it: somebody said that what runs is right, and why (preview only).
    accepted     boolean NOT NULL DEFAULT false,
    note         text NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    -- Who sent it: the key, or the person.
    api_key_id   uuid REFERENCES api_keys (id) ON DELETE SET NULL,
    sent_by      text NOT NULL DEFAULT '' CHECK (length(sent_by) <= 320),
    UNIQUE (org_id, job, build, commit_id)
);
CREATE INDEX IF NOT EXISTS security_builds_received_idx ON security_builds (org_id, received_at DESC);

CREATE TABLE IF NOT EXISTS security_build_artifacts (
    build_id  uuid NOT NULL REFERENCES security_builds (id) ON DELETE CASCADE,
    org_id    uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    -- SHA-256 in hex: of a file, or the digest of an image. Which of the two does not matter for the comparison.
    sha256    text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    kind      text NOT NULL CHECK (kind IN ('program', 'image')),
    name      text NOT NULL DEFAULT '' CHECK (length(name) <= 1024),
    PRIMARY KEY (build_id, sha256)
);
CREATE INDEX IF NOT EXISTS security_build_artifacts_hash_idx ON security_build_artifacts (org_id, sha256);

CREATE TABLE IF NOT EXISTS security_origin_settings (
    org_id          uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    -- preview: everything is compared and shown, and nothing is reported.
    state           text NOT NULL DEFAULT 'off' CHECK (state IN ('off', 'preview', 'on')),
    paths           text[] NOT NULL DEFAULT '{}',
    image_prefixes  text[] NOT NULL DEFAULT '{}',
    updated_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_at      timestamptz NOT NULL DEFAULT now()
);

-- The last complete report about the programs, or the containers, of a host.
CREATE TABLE IF NOT EXISTS security_origin_hosts (
    org_id       uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id      text NOT NULL CHECK (octet_length(host_id) BETWEEN 1 AND 256),
    kind         text NOT NULL CHECK (kind IN ('program', 'image')),
    host_name    text NOT NULL DEFAULT '' CHECK (length(host_name) <= 300),
    reported_at  timestamptz NOT NULL,
    -- More ran than is reported.
    truncated    boolean NOT NULL DEFAULT false,
    PRIMARY KEY (org_id, host_id, kind)
);

-- What runs: the programs of services, and the images of containers. Kept as it was when a host goes silent. Two versions of one program can run
-- at once, each in a row of its own.
CREATE TABLE IF NOT EXISTS security_origin_items (
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    host_id        text NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('program', 'image')),
    -- The path of a program, or the name of an image without its tag.
    name           text NOT NULL CHECK (octet_length(name) BETWEEN 1 AND 1024),
    -- The hash of the program, or the id of the image; '' when it is not known.
    hash           text NOT NULL DEFAULT '' CHECK (length(hash) <= 100),
    -- Every hash a build may know it by: an image has an id and the digests of the registries it was pulled from.
    hashes         text[] NOT NULL DEFAULT '{}',
    -- Of an image: as the container names it.
    reference      text NOT NULL DEFAULT '' CHECK (octet_length(reference) <= 1024),
    -- The services or containers that run it.
    used_by        text[] NOT NULL DEFAULT '{}',
    size           bigint NOT NULL DEFAULT 0,
    -- Why there is no hash: interpreter, too_large, unreadable.
    skipped        text NOT NULL DEFAULT '' CHECK (length(skipped) <= 40),
    -- When it was first seen here, and since when it no longer runs.
    since          timestamptz NOT NULL,
    gone_at        timestamptz,
    -- outside: no pattern covers it. waiting: unknown, but too new to say. unchecked: there is no hash.
    verdict        text NOT NULL DEFAULT '' CHECK (verdict IN ('', 'outside', 'unchecked', 'waiting', 'match', 'unknown', 'changed')),
    -- The build it is from, and the one that what ran here before it was from.
    build_id       uuid REFERENCES security_builds (id) ON DELETE SET NULL,
    before_build   uuid REFERENCES security_builds (id) ON DELETE SET NULL,
    PRIMARY KEY (org_id, host_id, kind, name, hash)
);
CREATE INDEX IF NOT EXISTS security_origin_items_build_idx ON security_origin_items (build_id);
CREATE INDEX IF NOT EXISTS security_origin_items_before_idx ON security_origin_items (before_build);
