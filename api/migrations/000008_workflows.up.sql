CREATE TABLE workflow_definitions (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        TEXT        NOT NULL,
    description TEXT,
    steps       JSONB       NOT NULL DEFAULT '[]',
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_by  UUID        NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON workflow_definitions
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE INDEX idx_workflow_defs_tenant ON workflow_definitions(tenant_id);

CREATE TABLE workflow_instances (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    definition_id UUID        NOT NULL REFERENCES workflow_definitions(id),
    asset_id      UUID        NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    status        TEXT        NOT NULL DEFAULT 'pending',
    current_step  INTEGER     NOT NULL DEFAULT 0,
    initiated_by  UUID        NOT NULL REFERENCES users(id),
    completed_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT workflow_instances_status_check
        CHECK (status IN ('pending','in_progress','approved','rejected','cancelled'))
);

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON workflow_instances
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE INDEX idx_workflow_instances_tenant ON workflow_instances(tenant_id);
CREATE INDEX idx_workflow_instances_asset ON workflow_instances(asset_id);
CREATE INDEX idx_workflow_instances_status ON workflow_instances(tenant_id, status);

CREATE TABLE workflow_actions (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    instance_id UUID        NOT NULL REFERENCES workflow_instances(id) ON DELETE CASCADE,
    tenant_id   UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    step_index  INTEGER     NOT NULL,
    action      TEXT        NOT NULL,
    acted_by    UUID        NOT NULL REFERENCES users(id),
    comment     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT workflow_actions_action_check
        CHECK (action IN ('approve','reject','comment','reassign'))
);

CREATE INDEX idx_workflow_actions_instance ON workflow_actions(instance_id);
