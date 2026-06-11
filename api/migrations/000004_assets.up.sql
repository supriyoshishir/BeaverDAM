CREATE TABLE assets (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    uploaded_by      UUID        NOT NULL REFERENCES users(id),
    filename         TEXT        NOT NULL,
    original_filename TEXT       NOT NULL,
    mime_type        TEXT        NOT NULL,
    file_size_bytes  BIGINT      NOT NULL,
    blob_path        TEXT        NOT NULL,
    status           TEXT        NOT NULL DEFAULT 'processing',
    current_version  INTEGER     NOT NULL DEFAULT 1,
    width            INTEGER,
    height           INTEGER,
    duration_seconds NUMERIC,
    metadata         JSONB       NOT NULL DEFAULT '{}',
    ai_tags          JSONB       NOT NULL DEFAULT '[]',
    checksum         TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT assets_status_check CHECK (status IN ('processing','clean','quarantined','archived'))
);

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON assets
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE INDEX idx_assets_tenant ON assets(tenant_id);
CREATE INDEX idx_assets_tenant_status ON assets(tenant_id, status);
CREATE INDEX idx_assets_tenant_created ON assets(tenant_id, created_at DESC);
CREATE INDEX idx_assets_checksum ON assets(checksum) WHERE checksum IS NOT NULL;
CREATE INDEX idx_assets_uploaded_by ON assets(uploaded_by);

CREATE TABLE asset_versions (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    asset_id        UUID        NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    tenant_id       UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    version_number  INTEGER     NOT NULL,
    blob_path       TEXT        NOT NULL,
    file_size_bytes BIGINT      NOT NULL,
    uploaded_by     UUID        NOT NULL REFERENCES users(id),
    change_note     TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(asset_id, version_number)
);

CREATE INDEX idx_asset_versions_asset ON asset_versions(asset_id);
CREATE INDEX idx_asset_versions_tenant ON asset_versions(tenant_id);

CREATE TABLE asset_thumbnails (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    asset_id   UUID        NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    preset     TEXT        NOT NULL,
    blob_path  TEXT        NOT NULL,
    width      INTEGER     NOT NULL,
    height     INTEGER     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT asset_thumbnails_preset_check CHECK (preset IN ('small','medium','large')),
    UNIQUE(asset_id, preset)
);

CREATE INDEX idx_asset_thumbnails_asset ON asset_thumbnails(asset_id);
