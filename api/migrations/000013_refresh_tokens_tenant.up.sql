-- Add tenant and role context to refresh tokens so rotation can reconstruct claims.
ALTER TABLE refresh_tokens ADD COLUMN tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE;
ALTER TABLE refresh_tokens ADD COLUMN role_id   UUID REFERENCES roles(id) ON DELETE SET NULL;

CREATE INDEX idx_refresh_tokens_tenant ON refresh_tokens(tenant_id) WHERE tenant_id IS NOT NULL;
