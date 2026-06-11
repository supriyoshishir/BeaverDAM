CREATE TABLE collections (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    parent_id      UUID        REFERENCES collections(id) ON DELETE CASCADE,
    name           TEXT        NOT NULL,
    description    TEXT,
    slug           TEXT        NOT NULL,
    is_public      BOOLEAN     NOT NULL DEFAULT false,
    cover_asset_id UUID        REFERENCES assets(id) ON DELETE SET NULL,
    created_by     UUID        NOT NULL REFERENCES users(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
);

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON collections
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE INDEX idx_collections_tenant ON collections(tenant_id);
CREATE INDEX idx_collections_parent ON collections(parent_id) WHERE parent_id IS NOT NULL;

-- Two partial indexes implement the slug-uniqueness constraint cleanly for
-- nullable parent_id (plain UNIQUE would treat every NULL as distinct).
CREATE UNIQUE INDEX idx_collections_slug_root
    ON collections(tenant_id, slug) WHERE parent_id IS NULL;
CREATE UNIQUE INDEX idx_collections_slug_nested
    ON collections(tenant_id, parent_id, slug) WHERE parent_id IS NOT NULL;

CREATE TABLE collection_assets (
    collection_id UUID        NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    asset_id      UUID        NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    sort_order    INTEGER     NOT NULL DEFAULT 0,
    added_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (collection_id, asset_id)
);

CREATE INDEX idx_collection_assets_asset ON collection_assets(asset_id);
