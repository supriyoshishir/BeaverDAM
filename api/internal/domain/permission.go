package domain

import "github.com/google/uuid"

type PermissionCategory string

const (
	PermCategoryAsset      PermissionCategory = "asset"
	PermCategoryCollection PermissionCategory = "collection"
	PermCategoryWorkflow   PermissionCategory = "workflow"
	PermCategoryUser       PermissionCategory = "user"
	PermCategoryTenant     PermissionCategory = "tenant"
)

// Well-known permission codes.
const (
	PermAssetUpload      = "asset:upload"
	PermAssetView        = "asset:view"
	PermAssetUpdate      = "asset:update"
	PermAssetDelete      = "asset:delete"
	PermAssetDownload    = "asset:download"
	PermAssetShare       = "asset:share"
	PermCollectionCreate = "collection:create"
	PermCollectionUpdate = "collection:update"
	PermCollectionDelete = "collection:delete"
	PermCollectionShare  = "collection:share"
	PermWorkflowManage   = "workflow:manage"
	PermWorkflowApprove  = "workflow:approve"
	PermUserManage       = "user:manage"
	PermUserInvite       = "user:invite"
	PermTenantSettings   = "tenant:settings"
)

type Permission struct {
	ID          uuid.UUID
	Code        string
	Description *string
	Category    PermissionCategory
}
