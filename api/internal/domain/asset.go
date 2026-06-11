package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AssetStatus string

const (
	AssetStatusPending     AssetStatus = "pending_upload"
	AssetStatusProcessing  AssetStatus = "processing"
	AssetStatusScanning    AssetStatus = "scanning" // processed, awaiting async malware verdict
	AssetStatusClean       AssetStatus = "clean"
	AssetStatusQuarantined AssetStatus = "quarantined"
	AssetStatusArchived    AssetStatus = "archived"
)

type ThumbnailPreset string

const (
	ThumbnailPresetSmall  ThumbnailPreset = "small"
	ThumbnailPresetMedium ThumbnailPreset = "medium"
	ThumbnailPresetLarge  ThumbnailPreset = "large"
)

type Asset struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	UploadedBy       uuid.UUID
	Filename         string
	OriginalFilename string
	MimeType         string
	FileSizeBytes    int64
	BlobPath         string
	Status           AssetStatus
	CurrentVersion   int
	Width            *int
	Height           *int
	DurationSeconds  *float64
	Metadata         json.RawMessage // arbitrary JSONB
	AITags           json.RawMessage // []string stored as JSONB
	Checksum         *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type AssetVersion struct {
	ID            uuid.UUID
	AssetID       uuid.UUID
	TenantID      uuid.UUID
	VersionNumber int
	BlobPath      string
	FileSizeBytes int64
	UploadedBy    uuid.UUID
	ChangeNote    *string
	CreatedAt     time.Time
}

type AssetThumbnail struct {
	ID        uuid.UUID
	AssetID   uuid.UUID
	TenantID  uuid.UUID
	Preset    ThumbnailPreset
	BlobPath  string
	Width     int
	Height    int
	CreatedAt time.Time
}
