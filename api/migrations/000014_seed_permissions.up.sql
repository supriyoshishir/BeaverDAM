-- Global permission definitions (system-wide, not per-tenant).
-- Seeded here so they exist before any tenant registration happens.
INSERT INTO permissions (id, code, description, category) VALUES
    -- asset
    (gen_random_uuid(), 'asset:view',      'View asset details and previews',  'asset'),
    (gen_random_uuid(), 'asset:upload',    'Upload new assets',                'asset'),
    (gen_random_uuid(), 'asset:edit',      'Edit asset metadata',              'asset'),
    (gen_random_uuid(), 'asset:delete',    'Delete assets',                    'asset'),
    (gen_random_uuid(), 'asset:download',  'Download original files',          'asset'),
    (gen_random_uuid(), 'asset:share',     'Create share links for assets',    'asset'),
    -- collection
    (gen_random_uuid(), 'collection:view',   'View collections',               'collection'),
    (gen_random_uuid(), 'collection:create', 'Create collections',             'collection'),
    (gen_random_uuid(), 'collection:edit',   'Edit collection metadata',       'collection'),
    (gen_random_uuid(), 'collection:delete', 'Delete collections',             'collection'),
    -- workflow
    (gen_random_uuid(), 'workflow:view',    'View workflows',                  'workflow'),
    (gen_random_uuid(), 'workflow:create',  'Create workflow instances',       'workflow'),
    (gen_random_uuid(), 'workflow:approve', 'Approve or reject workflow steps','workflow'),
    (gen_random_uuid(), 'workflow:manage',  'Manage workflow definitions',     'workflow'),
    -- comment
    (gen_random_uuid(), 'comment:view',   'View comments',                    'comment'),
    (gen_random_uuid(), 'comment:create', 'Post comments',                    'comment'),
    (gen_random_uuid(), 'comment:delete', 'Delete comments',                  'comment'),
    -- user
    (gen_random_uuid(), 'user:view',   'View user profiles',                  'user'),
    (gen_random_uuid(), 'user:invite', 'Invite new users',                    'user'),
    (gen_random_uuid(), 'user:manage', 'Manage user accounts and roles',      'user'),
    (gen_random_uuid(), 'user:remove', 'Remove users from the tenant',        'user'),
    -- tenant
    (gen_random_uuid(), 'tenant:settings', 'Edit tenant settings',            'tenant'),
    (gen_random_uuid(), 'tenant:billing',  'Access billing and plan info',     'tenant'),
    -- tag
    (gen_random_uuid(), 'tag:view',   'View tags',                            'tag'),
    (gen_random_uuid(), 'tag:create', 'Create tags',                          'tag'),
    (gen_random_uuid(), 'tag:edit',   'Edit tags',                            'tag'),
    (gen_random_uuid(), 'tag:delete', 'Delete tags',                          'tag'),
    -- analytics
    (gen_random_uuid(), 'analytics:view', 'View analytics dashboards',        'analytics'),
    -- share_link
    (gen_random_uuid(), 'share_link:create', 'Create share links',            'share_link'),
    (gen_random_uuid(), 'share_link:manage', 'Manage all share links',        'share_link')
ON CONFLICT (code) DO NOTHING;
