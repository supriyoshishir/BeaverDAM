-- Public portal: let unauthenticated visitors read a tenant's PUBLIC collections
-- and the clean assets within them, WITHOUT a tenant context. The application
-- sets a transaction-local `app.public_tenant_id` (see repository.WithPublicTenant)
-- so a visitor only ever sees one named tenant's public content.
--
-- These are additional permissive SELECT policies; under FORCE ROW LEVEL SECURITY
-- they are OR'd with the existing tenant_isolation policy. Writes are unaffected.

-- Public collections of the named tenant.
CREATE POLICY public_portal_collections ON collections
    FOR SELECT
    USING (
        is_public = true
        AND tenant_id = NULLIF(current_setting('app.public_tenant_id', true), '')::UUID
    );

-- Membership rows linking a public collection to its assets.
CREATE POLICY public_portal_collection_assets ON collection_assets
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM collections c
            WHERE c.id = collection_assets.collection_id
              AND c.is_public = true
              AND c.tenant_id = NULLIF(current_setting('app.public_tenant_id', true), '')::UUID
        )
    );

-- Clean assets that belong to a public collection of the named tenant.
CREATE POLICY public_portal_assets ON assets
    FOR SELECT
    USING (
        status = 'clean'
        AND EXISTS (
            SELECT 1
            FROM collection_assets ca
            JOIN collections c ON c.id = ca.collection_id
            WHERE ca.asset_id = assets.id
              AND c.is_public = true
              AND c.tenant_id = NULLIF(current_setting('app.public_tenant_id', true), '')::UUID
        )
    );

-- Thumbnails for those public assets.
CREATE POLICY public_portal_thumbnails ON asset_thumbnails
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1
            FROM collection_assets ca
            JOIN collections c ON c.id = ca.collection_id
            WHERE ca.asset_id = asset_thumbnails.asset_id
              AND c.is_public = true
              AND c.tenant_id = NULLIF(current_setting('app.public_tenant_id', true), '')::UUID
        )
    );
