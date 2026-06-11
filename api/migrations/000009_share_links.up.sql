CREATE TABLE share_links (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    token          TEXT        UNIQUE NOT NULL,
    asset_id       UUID        REFERENCES assets(id) ON DELETE CASCADE,
    collection_id  UUID        REFERENCES collections(id) ON DELETE CASCADE,
    created_by     UUID        NOT NULL REFERENCES users(id),
    permissions    TEXT[]      NOT NULL DEFAULT '{view}',
    password_hash  TEXT,
    expires_at     TIMESTAMPTZ,
    max_downloads  INTEGER,
    download_count INTEGER     NOT NULL DEFAULT 0,
    is_active      BOOLEAN     NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT share_links_target_check
        CHECK (asset_id IS NOT NULL OR collection_id IS NOT NULL)
);

CREATE INDEX idx_share_links_tenant ON share_links(tenant_id);
CREATE INDEX idx_share_links_token ON share_links(token);
CREATE INDEX idx_share_links_asset ON share_links(asset_id) WHERE asset_id IS NOT NULL;
CREATE INDEX idx_share_links_collection ON share_links(collection_id) WHERE collection_id IS NOT NULL;
