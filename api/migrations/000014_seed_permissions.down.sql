DELETE FROM permissions WHERE code IN (
    'asset:view','asset:upload','asset:edit','asset:delete','asset:download','asset:share',
    'collection:view','collection:create','collection:edit','collection:delete',
    'workflow:view','workflow:create','workflow:approve','workflow:manage',
    'comment:view','comment:create','comment:delete',
    'user:view','user:invite','user:manage','user:remove',
    'tenant:settings','tenant:billing',
    'tag:view','tag:create','tag:edit','tag:delete',
    'analytics:view',
    'share_link:create','share_link:manage'
);
