-- Disable RLS on all tenant-scoped tables (reverse of 000012_rls.up.sql).

ALTER TABLE role_permissions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON role_permissions;

ALTER TABLE asset_tags DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON asset_tags;

ALTER TABLE collection_assets DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON collection_assets;

ALTER TABLE audit_log DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON audit_log;

ALTER TABLE share_links DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON share_links;

ALTER TABLE workflow_actions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON workflow_actions;

ALTER TABLE workflow_instances DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON workflow_instances;

ALTER TABLE workflow_definitions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON workflow_definitions;

ALTER TABLE comments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON comments;

ALTER TABLE tags DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tags;

ALTER TABLE collections DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON collections;

ALTER TABLE asset_thumbnails DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON asset_thumbnails;

ALTER TABLE asset_versions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON asset_versions;

ALTER TABLE assets DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets;

ALTER TABLE tenant_memberships DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tenant_memberships;

ALTER TABLE roles DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON roles;
