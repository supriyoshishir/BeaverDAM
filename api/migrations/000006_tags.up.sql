CREATE TABLE tags (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    category   TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(tenant_id, name)
);

CREATE INDEX idx_tags_tenant ON tags(tenant_id);
CREATE INDEX idx_tags_tenant_category ON tags(tenant_id, category) WHERE category IS NOT NULL;

CREATE TABLE asset_tags (
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    tag_id   UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    source   TEXT NOT NULL DEFAULT 'manual',
    PRIMARY KEY (asset_id, tag_id),
    CONSTRAINT asset_tags_source_check CHECK (source IN ('manual','ai'))
);

CREATE INDEX idx_asset_tags_tag ON asset_tags(tag_id);
