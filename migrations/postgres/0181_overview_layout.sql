-- openlog:phase expand
-- 0181_overview_layout: the order of the sections of the start page and the ones a person hid (docs/contracts/api.md "Overview",
-- postgres.md, D-205).
--
-- One row per person and organization; without one the page has its usual order.

CREATE TABLE IF NOT EXISTS overview_layouts (
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    org_id         uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    section_order  text[] NOT NULL DEFAULT '{}' CHECK (cardinality(section_order) <= 32),
    hidden         text[] NOT NULL DEFAULT '{}' CHECK (cardinality(hidden) <= 32),
    updated_at     timestamptz NOT NULL,
    PRIMARY KEY (user_id, org_id)
);
CREATE INDEX IF NOT EXISTS overview_layouts_org_idx ON overview_layouts (org_id);
