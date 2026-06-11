-- Public share access: allow reading a single share_links row by token without a
-- tenant context, so the unauthenticated /s/{token} flow works under FORCE RLS.
-- The application sets `app.share_token` (transaction-local) before the lookup;
-- the token is a 32-byte cryptographically random value, so this is unguessable.
-- This is an additional permissive SELECT policy (OR'd with tenant_isolation);
-- writes (download_count increments) still require the tenant context, which the
-- service sets after resolving the link's tenant_id.
CREATE POLICY public_share_access ON share_links
    FOR SELECT
    USING (token = NULLIF(current_setting('app.share_token', true), ''));
