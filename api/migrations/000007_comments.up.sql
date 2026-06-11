CREATE TABLE comments (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_id    UUID        NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    user_id     UUID        NOT NULL REFERENCES users(id),
    parent_id   UUID        REFERENCES comments(id) ON DELETE CASCADE,
    body        TEXT        NOT NULL,
    is_internal BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON comments
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE INDEX idx_comments_tenant ON comments(tenant_id);
CREATE INDEX idx_comments_asset ON comments(asset_id);
CREATE INDEX idx_comments_parent ON comments(parent_id) WHERE parent_id IS NOT NULL;
