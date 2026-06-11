// TypeScript types for the BeaverDAM API.
//
// IMPORTANT — wire format note:
// The Go backend serialises its `domain` structs with Go's default field names
// (PascalCase: "ID", "Filename", "CreatedAt", ...) because those structs carry
// no `json` tags. The response *envelope*, the *auth* responses, and the *JWT
// claims* DO use snake/short tags. To keep the frontend idiomatic, the domain
// interfaces below are camelCase and the PascalCase→camelCase translation lives
// in `src/lib/mappers.ts`. (Follow-up: add `json` tags to the Go domain structs
// so the API emits camelCase directly and the mappers can be dropped.)

export type UUID = string;

// ── Response envelope (matches handler.Response) ──────────────────────────────

export interface ApiResponse<T> {
  data: T;
  meta?: ResponseMeta;
  error: ApiErrorBody | null;
}

export interface ResponseMeta {
  page?: PageMeta;
  unread_count?: number;
}

export interface PageMeta {
  next_cursor?: string;
  has_more: boolean;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  details?: unknown;
}

export interface PaginatedResponse<T> {
  items: T[];
  nextCursor?: string;
  hasMore: boolean;
}

// ── Auth (matches handler.authResponse + service.Claims) ──────────────────────

export interface AuthTokenResponse {
  access_token: string;
  expires_in: number;
  token_type: string;
}

/** Decoded JWT payload. */
export interface JwtClaims {
  uid: UUID;
  email: string;
  tid: UUID;
  rid: UUID;
  rname: string;
  perms: string[];
  tenants?: TenantClaim[];
  exp: number;
  iat: number;
}

export interface TenantClaim {
  id: UUID;
  name: string;
  rid: UUID;
  rname: string;
}

// ── Identity ──────────────────────────────────────────────────────────────────

export interface User {
  id: UUID;
  email: string;
  displayName: string;
  avatarUrl: string | null;
}

export interface Tenant {
  id: UUID;
  name: string;
  slug: string;
  plan: string;
}

export interface Role {
  id: UUID;
  name: string;
  description?: string;
  isSystem: boolean;
}

export interface Permission {
  id: UUID;
  code: string;
  category: string;
  description?: string;
}

// ── Assets ────────────────────────────────────────────────────────────────────

export type AssetStatus =
  | "pending_upload"
  | "processing"
  | "scanning"
  | "clean"
  | "quarantined"
  | "archived";

export interface Asset {
  id: UUID;
  tenantId: UUID;
  uploadedBy: UUID;
  filename: string;
  originalFilename: string;
  mimeType: string;
  fileSizeBytes: number;
  blobPath: string;
  status: AssetStatus;
  currentVersion: number;
  width: number | null;
  height: number | null;
  durationSeconds: number | null;
  checksum: string | null;
  createdAt: string;
  updatedAt: string;
  aiTags: string[];
  metadata: Record<string, unknown>;
  // Enrichment from the list + detail endpoints:
  downloadUrl?: string;
  thumbnailUrls?: Record<string, string>;
  tags?: string[]; // all tag names (manual + AI), from the list endpoint
  duplicateOf?: UUID | null;
}

export interface AssetVersion {
  id: UUID;
  assetId: UUID;
  versionNumber: number;
  fileSizeBytes: number;
  uploadedBy: UUID;
  changeNote: string | null;
  createdAt: string;
}

// ── Collections / tags / comments ─────────────────────────────────────────────

export interface Collection {
  id: UUID;
  tenantId: UUID;
  parentId: UUID | null;
  name: string;
  description: string | null;
  slug: string;
  isPublic: boolean;
  coverAssetId: UUID | null;
  createdBy: UUID;
  createdAt: string;
  updatedAt: string;
  assetCount?: number;
  coverUrl?: string;
  children?: Collection[];
}

export interface Tag {
  id: UUID;
  name: string;
  category: string | null;
  usageCount?: number;
}

export interface Comment {
  id: UUID;
  assetId: UUID;
  userId: UUID;
  parentId: UUID | null;
  body: string;
  isInternal: boolean;
  createdAt: string;
  updatedAt: string;
  replies?: Comment[];
}

// ── Workflows ─────────────────────────────────────────────────────────────────

export interface WorkflowStepDef {
  name: string;
  type: string;
  assignee_role?: string;
  assignee_users?: UUID[];
  required_approvals: number;
  auto_advance?: boolean;
}

export interface WorkflowDefinition {
  id: UUID;
  name: string;
  description: string | null;
  steps: WorkflowStepDef[];
  isActive: boolean;
  createdAt: string;
}

export type WorkflowStatus =
  | "pending"
  | "in_progress"
  | "approved"
  | "rejected"
  | "cancelled";

export interface WorkflowInstance {
  id: UUID;
  definitionId: UUID;
  assetId: UUID;
  status: WorkflowStatus;
  currentStep: number;
  initiatedBy: UUID;
  completedAt: string | null;
  createdAt: string;
}

export type WorkflowActionType = "approve" | "reject" | "comment" | "reassign";

export interface WorkflowAction {
  id: UUID;
  instanceId: UUID;
  stepIndex: number;
  action: WorkflowActionType;
  actedBy: UUID;
  comment: string | null;
  createdAt: string;
}

// ── Notifications ─────────────────────────────────────────────────────────────

export interface Notification {
  id: UUID;
  userId: UUID;
  type: string;
  title: string;
  body: string | null;
  resourceType: string | null;
  resourceId: UUID | null;
  isRead: boolean;
  createdAt: string;
}

// ── Share links ───────────────────────────────────────────────────────────────

export interface ShareLink {
  id: UUID;
  token: string;
  assetId: UUID | null;
  collectionId: UUID | null;
  permissions: string[];
  expiresAt: string | null;
  maxDownloads: number | null;
  downloadCount: number;
  isActive: boolean;
  createdAt: string;
}
