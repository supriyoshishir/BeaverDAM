// Static RBAC catalog mirroring the backend seed (migration 000014 + seeded
// system roles). Used by the read-only Roles view. There is no role-management
// API yet; when one lands this can be replaced with a fetched catalog.

export interface PermissionDef {
  code: string;
  label: string;
}

export interface PermissionCategory {
  key: string;
  label: string;
  permissions: PermissionDef[];
}

export const PERMISSION_CATALOG: PermissionCategory[] = [
  {
    key: "asset",
    label: "Assets",
    permissions: [
      { code: "asset:view", label: "View" },
      { code: "asset:upload", label: "Upload" },
      { code: "asset:edit", label: "Edit" },
      { code: "asset:delete", label: "Delete" },
      { code: "asset:download", label: "Download" },
      { code: "asset:share", label: "Share" },
    ],
  },
  {
    key: "collection",
    label: "Collections",
    permissions: [
      { code: "collection:view", label: "View" },
      { code: "collection:create", label: "Create" },
      { code: "collection:edit", label: "Edit" },
      { code: "collection:delete", label: "Delete" },
    ],
  },
  {
    key: "workflow",
    label: "Workflows",
    permissions: [
      { code: "workflow:view", label: "View" },
      { code: "workflow:create", label: "Create" },
      { code: "workflow:approve", label: "Approve" },
      { code: "workflow:manage", label: "Manage definitions" },
    ],
  },
  {
    key: "comment",
    label: "Comments",
    permissions: [
      { code: "comment:view", label: "View" },
      { code: "comment:create", label: "Create" },
      { code: "comment:delete", label: "Delete" },
    ],
  },
  {
    key: "user",
    label: "Users",
    permissions: [
      { code: "user:view", label: "View" },
      { code: "user:invite", label: "Invite" },
      { code: "user:manage", label: "Manage" },
      { code: "user:remove", label: "Remove" },
    ],
  },
  {
    key: "tenant",
    label: "Tenant",
    permissions: [
      { code: "tenant:settings", label: "Settings" },
      { code: "tenant:billing", label: "Billing" },
    ],
  },
  {
    key: "tag",
    label: "Tags",
    permissions: [
      { code: "tag:view", label: "View" },
      { code: "tag:create", label: "Create" },
      { code: "tag:edit", label: "Edit" },
      { code: "tag:delete", label: "Delete" },
    ],
  },
  {
    key: "analytics",
    label: "Analytics",
    permissions: [{ code: "analytics:view", label: "View" }],
  },
  {
    key: "share_link",
    label: "Share links",
    permissions: [
      { code: "share_link:create", label: "Create" },
      { code: "share_link:manage", label: "Manage" },
    ],
  },
];

export const ALL_PERMISSION_CODES = PERMISSION_CATALOG.flatMap((c) =>
  c.permissions.map((p) => p.code),
);

export const SYSTEM_ROLES = [
  "owner",
  "admin",
  "editor",
  "viewer",
  "external_viewer",
] as const;

export type SystemRole = (typeof SYSTEM_ROLES)[number];

const EDITOR_PERMS = [
  "asset:view", "asset:upload", "asset:edit", "asset:delete", "asset:download", "asset:share",
  "collection:view", "collection:create", "collection:edit", "collection:delete",
  "workflow:view", "workflow:create", "workflow:approve",
  "comment:view", "comment:create", "comment:delete",
  "tag:view", "tag:create", "tag:edit", "tag:delete",
  "share_link:create", "analytics:view",
];

export const SYSTEM_ROLE_PERMISSIONS: Record<SystemRole, string[]> = {
  owner: ALL_PERMISSION_CODES,
  admin: ALL_PERMISSION_CODES.filter((c) => c !== "tenant:billing"),
  editor: EDITOR_PERMS,
  viewer: ["asset:view", "asset:download", "collection:view", "comment:view", "tag:view"],
  external_viewer: ["asset:view", "collection:view"],
};

export const ROLE_DESCRIPTIONS: Record<SystemRole, string> = {
  owner: "Full access including billing.",
  admin: "Full access except billing.",
  editor: "Create and manage content; cannot manage users or settings.",
  viewer: "Read-only access to assets and collections.",
  external_viewer: "Limited external access — view only.",
};
