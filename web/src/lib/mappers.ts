// Wire→domain mappers. The Go API emits PascalCase keys for `domain` structs
// (no json tags). These functions translate to the idiomatic camelCase types in
// `src/types`. Keep all casing knowledge here so a future backend change (adding
// json tags) is a one-file edit.

import type {
  Asset,
  AssetVersion,
  Collection,
  Comment,
  Notification,
  ShareLink,
  Tag,
  WorkflowAction,
  WorkflowDefinition,
  WorkflowInstance,
} from "@/types";

type Raw = Record<string, unknown>;

const str = (v: unknown): string => (typeof v === "string" ? v : "");
const numOrNull = (v: unknown): number | null =>
  typeof v === "number" ? v : null;
const strArr = (v: unknown): string[] =>
  Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];
const asObj = (v: unknown): Record<string, unknown> =>
  v && typeof v === "object" && !Array.isArray(v)
    ? (v as Record<string, unknown>)
    : {};

export function mapAsset(raw: Raw): Asset {
  return {
    id: str(raw.ID),
    tenantId: str(raw.TenantID),
    uploadedBy: str(raw.UploadedBy),
    filename: str(raw.Filename),
    originalFilename: str(raw.OriginalFilename),
    mimeType: str(raw.MimeType),
    fileSizeBytes: typeof raw.FileSizeBytes === "number" ? raw.FileSizeBytes : 0,
    blobPath: str(raw.BlobPath),
    status: str(raw.Status) as Asset["status"],
    currentVersion:
      typeof raw.CurrentVersion === "number" ? raw.CurrentVersion : 1,
    width: numOrNull(raw.Width),
    height: numOrNull(raw.Height),
    durationSeconds: numOrNull(raw.DurationSeconds),
    checksum: typeof raw.Checksum === "string" ? raw.Checksum : null,
    createdAt: str(raw.CreatedAt),
    updatedAt: str(raw.UpdatedAt),
    aiTags: strArr(raw.AITags),
    metadata: asObj(raw.Metadata),
    // Detail-endpoint enrichment (these DO carry json tags on the wire).
    downloadUrl: typeof raw.download_url === "string" ? raw.download_url : undefined,
    thumbnailUrls:
      raw.thumbnail_urls && typeof raw.thumbnail_urls === "object"
        ? (raw.thumbnail_urls as Record<string, string>)
        : undefined,
    tags: Array.isArray(raw.tags) ? (raw.tags as string[]) : undefined,
    duplicateOf: typeof raw.duplicate_of === "string" ? raw.duplicate_of : null,
  };
}

export function mapAssetVersion(raw: Raw): AssetVersion {
  return {
    id: str(raw.ID),
    assetId: str(raw.AssetID),
    versionNumber: typeof raw.VersionNumber === "number" ? raw.VersionNumber : 0,
    fileSizeBytes: typeof raw.FileSizeBytes === "number" ? raw.FileSizeBytes : 0,
    uploadedBy: str(raw.UploadedBy),
    changeNote: typeof raw.ChangeNote === "string" ? raw.ChangeNote : null,
    createdAt: str(raw.CreatedAt),
  };
}

/** Handles both GET /tags ({id,name,category,usage_count}) and the
 * attach endpoint (PascalCase domain.Tag). */
export function mapTag(raw: Raw): Tag {
  return {
    id: str(raw.id ?? raw.ID),
    name: str(raw.name ?? raw.Name),
    category:
      typeof raw.category === "string"
        ? raw.category
        : typeof raw.Category === "string"
          ? raw.Category
          : null,
    usageCount:
      typeof raw.usage_count === "number" ? raw.usage_count : undefined,
  };
}

export function mapComment(raw: Raw): Comment {
  return {
    id: str(raw.ID),
    assetId: str(raw.AssetID),
    userId: str(raw.UserID),
    parentId: typeof raw.ParentID === "string" ? raw.ParentID : null,
    body: str(raw.Body),
    isInternal: raw.IsInternal === true,
    createdAt: str(raw.CreatedAt),
    updatedAt: str(raw.UpdatedAt),
    replies: Array.isArray(raw.replies)
      ? (raw.replies as Raw[]).map(mapComment)
      : [],
  };
}

export function mapWorkflowDefinition(raw: Raw): WorkflowDefinition {
  return {
    id: str(raw.ID),
    name: str(raw.Name),
    description: typeof raw.Description === "string" ? raw.Description : null,
    steps: Array.isArray(raw.Steps)
      ? (raw.Steps as WorkflowDefinition["steps"])
      : [],
    isActive: raw.IsActive === true,
    createdAt: str(raw.CreatedAt),
  };
}

export function mapShareLink(raw: Raw): ShareLink {
  return {
    id: str(raw.ID),
    token: str(raw.Token),
    assetId: typeof raw.AssetID === "string" ? raw.AssetID : null,
    collectionId: typeof raw.CollectionID === "string" ? raw.CollectionID : null,
    permissions: strArr(raw.Permissions),
    expiresAt: typeof raw.ExpiresAt === "string" ? raw.ExpiresAt : null,
    maxDownloads: numOrNull(raw.MaxDownloads),
    downloadCount: typeof raw.DownloadCount === "number" ? raw.DownloadCount : 0,
    isActive: raw.IsActive === true,
    createdAt: str(raw.CreatedAt),
  };
}

export function mapCollection(raw: Raw): Collection {
  return {
    id: str(raw.ID),
    tenantId: str(raw.TenantID),
    parentId: typeof raw.ParentID === "string" ? raw.ParentID : null,
    name: str(raw.Name),
    description: typeof raw.Description === "string" ? raw.Description : null,
    slug: str(raw.Slug),
    isPublic: raw.IsPublic === true,
    coverAssetId: typeof raw.CoverAssetID === "string" ? raw.CoverAssetID : null,
    createdBy: str(raw.CreatedBy),
    createdAt: str(raw.CreatedAt),
    updatedAt: str(raw.UpdatedAt),
    // CollectionNode enrichment (json-tagged on the wire).
    assetCount: typeof raw.asset_count === "number" ? raw.asset_count : undefined,
    coverUrl: typeof raw.cover_url === "string" ? raw.cover_url : undefined,
    children: Array.isArray(raw.children)
      ? (raw.children as Raw[]).map(mapCollection)
      : undefined,
  };
}

export function mapWorkflowAction(raw: Raw): WorkflowAction {
  return {
    id: str(raw.ID),
    instanceId: str(raw.InstanceID),
    stepIndex: typeof raw.StepIndex === "number" ? raw.StepIndex : 0,
    action: str(raw.Action) as WorkflowAction["action"],
    actedBy: str(raw.ActedBy),
    comment: typeof raw.Comment === "string" ? raw.Comment : null,
    createdAt: str(raw.CreatedAt),
  };
}

export function mapWorkflowInstance(raw: Raw): WorkflowInstance {
  return {
    id: str(raw.ID),
    definitionId: str(raw.DefinitionID),
    assetId: str(raw.AssetID),
    status: str(raw.Status) as WorkflowInstance["status"],
    currentStep: typeof raw.CurrentStep === "number" ? raw.CurrentStep : 0,
    initiatedBy: str(raw.InitiatedBy),
    completedAt: typeof raw.CompletedAt === "string" ? raw.CompletedAt : null,
    createdAt: str(raw.CreatedAt),
  };
}

export function mapNotification(raw: Raw): Notification {
  return {
    id: str(raw.ID),
    userId: str(raw.UserID),
    type: str(raw.Type),
    title: str(raw.Title),
    body: typeof raw.Body === "string" ? raw.Body : null,
    resourceType: typeof raw.ResourceType === "string" ? raw.ResourceType : null,
    resourceId: typeof raw.ResourceID === "string" ? raw.ResourceID : null,
    isRead: raw.IsRead === true,
    createdAt: str(raw.CreatedAt),
  };
}
