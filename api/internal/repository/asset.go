package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type AssetRepo struct{}

func NewAssetRepo() *AssetRepo { return &AssetRepo{} }

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (r *AssetRepo) Create(ctx context.Context, tx pgx.Tx, a *domain.Asset) error {
	if a.Metadata == nil {
		a.Metadata = json.RawMessage(`{}`)
	}
	if a.AITags == nil {
		a.AITags = json.RawMessage(`[]`)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO assets
			(id,tenant_id,uploaded_by,filename,original_filename,mime_type,
			 file_size_bytes,blob_path,status,current_version,
			 width,height,duration_seconds,metadata,ai_tags,checksum)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`, a.ID, a.TenantID, a.UploadedBy, a.Filename, a.OriginalFilename, a.MimeType,
		a.FileSizeBytes, a.BlobPath, string(a.Status), a.CurrentVersion,
		a.Width, a.Height, a.DurationSeconds, a.Metadata, a.AITags, a.Checksum)
	return err
}

func (r *AssetRepo) GetByID(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) (*domain.Asset, error) {
	return scanAsset(tx.QueryRow(ctx, `
		SELECT id,tenant_id,uploaded_by,filename,original_filename,mime_type,
		       file_size_bytes,blob_path,status,current_version,
		       width,height,duration_seconds,metadata,ai_tags,checksum,created_at,updated_at
		FROM assets WHERE id=$1
	`, assetID))
}

func (r *AssetRepo) Update(ctx context.Context, tx pgx.Tx, a *domain.Asset) error {
	_, err := tx.Exec(ctx, `
		UPDATE assets SET
			filename=$2, status=$3, current_version=$4,
			width=$5, height=$6, duration_seconds=$7,
			metadata=$8, ai_tags=$9, checksum=$10
		WHERE id=$1
	`, a.ID, a.Filename, string(a.Status), a.CurrentVersion,
		a.Width, a.Height, a.DurationSeconds, a.Metadata, a.AITags, a.Checksum)
	return err
}

func (r *AssetRepo) SoftDelete(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE assets SET status='archived' WHERE id=$1`, assetID)
	return err
}

func (r *AssetRepo) Delete(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM assets WHERE id=$1`, assetID)
	return err
}

// ── Listing ───────────────────────────────────────────────────────────────────

// AssetFilter controls which assets are returned by List.
type AssetFilter struct {
	MIMEPrefix      string
	Status          string // empty = all except pending_upload
	CollectionID    *uuid.UUID
	TagName         string
	UploadedBy      *uuid.UUID
	From            *time.Time
	To              *time.Time
	SortBy          string // "created_at" | "filename" | "file_size_bytes"
	SortOrder       string // "desc" | "asc"
	CursorCreatedAt *time.Time
	CursorID        *uuid.UUID
}

// List returns assets matching the filter, limited to limit+1 rows so the caller
// can detect whether a next page exists.
func (r *AssetRepo) List(ctx context.Context, tx pgx.Tx, f AssetFilter, limit int) ([]*domain.Asset, error) {
	var args []any
	add := func(v any) int {
		args = append(args, v)
		return len(args)
	}

	conds := []string{}

	if f.Status != "" {
		conds = append(conds, fmt.Sprintf("status = $%d", add(f.Status)))
	} else {
		conds = append(conds, "status != 'pending_upload'")
	}
	if f.MIMEPrefix != "" {
		conds = append(conds, fmt.Sprintf("mime_type LIKE $%d", add(f.MIMEPrefix+"%")))
	}
	if f.UploadedBy != nil {
		conds = append(conds, fmt.Sprintf("uploaded_by = $%d", add(*f.UploadedBy)))
	}
	if f.From != nil {
		conds = append(conds, fmt.Sprintf("created_at >= $%d", add(*f.From)))
	}
	if f.To != nil {
		conds = append(conds, fmt.Sprintf("created_at <= $%d", add(*f.To)))
	}
	if f.CollectionID != nil {
		conds = append(conds, fmt.Sprintf(
			"id IN (SELECT asset_id FROM collection_assets WHERE collection_id=$%d)",
			add(*f.CollectionID),
		))
	}
	if f.TagName != "" {
		conds = append(conds, fmt.Sprintf(
			"id IN (SELECT at.asset_id FROM asset_tags at JOIN tags t ON t.id=at.tag_id WHERE t.name=$%d)",
			add(f.TagName),
		))
	}
	// Cursor for keyset pagination (newest-first default).
	if f.CursorCreatedAt != nil && f.CursorID != nil {
		ca := add(*f.CursorCreatedAt)
		id := add(f.CursorID.String())
		conds = append(conds, fmt.Sprintf(
			"(created_at < $%d OR (created_at = $%d AND id::text < $%d))",
			ca, ca, id,
		))
	}

	whereClause := "TRUE"
	if len(conds) > 0 {
		whereClause = strings.Join(conds, " AND ")
	}

	sortCol := "created_at"
	switch f.SortBy {
	case "filename", "file_size_bytes":
		sortCol = f.SortBy
	}
	sortDir := "DESC"
	if strings.EqualFold(f.SortOrder, "asc") {
		sortDir = "ASC"
	}

	q := fmt.Sprintf(`
		SELECT id,tenant_id,uploaded_by,filename,original_filename,mime_type,
		       file_size_bytes,blob_path,status,current_version,
		       width,height,duration_seconds,metadata,ai_tags,checksum,created_at,updated_at
		FROM assets
		WHERE %s
		ORDER BY %s %s, id %s
		LIMIT $%d
	`, whereClause, sortCol, sortDir, sortDir, add(limit+1))

	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*domain.Asset
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		assets = append(assets, a)
	}
	return assets, nil
}

// FindByChecksum returns existing assets with the same checksum (duplicate detection).
func (r *AssetRepo) FindByChecksum(ctx context.Context, tx pgx.Tx, checksum string) ([]*domain.Asset, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,uploaded_by,filename,original_filename,mime_type,
		       file_size_bytes,blob_path,status,current_version,
		       width,height,duration_seconds,metadata,ai_tags,checksum,created_at,updated_at
		FROM assets
		WHERE checksum=$1 AND status NOT IN ('pending_upload','archived')
		ORDER BY created_at ASC
	`, checksum)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*domain.Asset
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		assets = append(assets, a)
	}
	return assets, nil
}

// ── Versions ──────────────────────────────────────────────────────────────────

func (r *AssetRepo) CreateVersion(ctx context.Context, tx pgx.Tx, v *domain.AssetVersion) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO asset_versions
			(id,asset_id,tenant_id,version_number,blob_path,file_size_bytes,uploaded_by,change_note)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, v.ID, v.AssetID, v.TenantID, v.VersionNumber, v.BlobPath, v.FileSizeBytes, v.UploadedBy, v.ChangeNote)
	return err
}

func (r *AssetRepo) GetVersions(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) ([]*domain.AssetVersion, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,asset_id,tenant_id,version_number,blob_path,file_size_bytes,
		       uploaded_by,change_note,created_at
		FROM asset_versions WHERE asset_id=$1
		ORDER BY version_number DESC
	`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vs []*domain.AssetVersion
	for rows.Next() {
		v := &domain.AssetVersion{}
		if err := rows.Scan(
			&v.ID, &v.AssetID, &v.TenantID, &v.VersionNumber, &v.BlobPath,
			&v.FileSizeBytes, &v.UploadedBy, &v.ChangeNote, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		vs = append(vs, v)
	}
	return vs, nil
}

func (r *AssetRepo) GetVersion(ctx context.Context, tx pgx.Tx, assetID uuid.UUID, versionNum int) (*domain.AssetVersion, error) {
	v := &domain.AssetVersion{}
	err := tx.QueryRow(ctx, `
		SELECT id,asset_id,tenant_id,version_number,blob_path,file_size_bytes,
		       uploaded_by,change_note,created_at
		FROM asset_versions WHERE asset_id=$1 AND version_number=$2
	`, assetID, versionNum).Scan(
		&v.ID, &v.AssetID, &v.TenantID, &v.VersionNumber, &v.BlobPath,
		&v.FileSizeBytes, &v.UploadedBy, &v.ChangeNote, &v.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}
	return v, nil
}

func (r *AssetRepo) MaxVersionNumber(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) (int, error) {
	var max int
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(MAX(version_number),0) FROM asset_versions WHERE asset_id=$1`, assetID,
	).Scan(&max)
	return max, err
}

// ── Thumbnails ────────────────────────────────────────────────────────────────

// UpsertThumbnail inserts or replaces the thumbnail record for (asset, preset).
// Idempotent: re-running the pipeline updates the same row rather than duplicating.
func (r *AssetRepo) UpsertThumbnail(ctx context.Context, tx pgx.Tx, t *domain.AssetThumbnail) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO asset_thumbnails (id,asset_id,tenant_id,preset,blob_path,width,height)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (asset_id,preset) DO UPDATE
			SET blob_path=EXCLUDED.blob_path, width=EXCLUDED.width, height=EXCLUDED.height
	`, t.ID, t.AssetID, t.TenantID, string(t.Preset), t.BlobPath, t.Width, t.Height)
	return err
}

// GetThumbnailsForAssets batch-loads thumbnails for many assets, keyed by asset ID.
func (r *AssetRepo) GetThumbnailsForAssets(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) (map[uuid.UUID][]*domain.AssetThumbnail, error) {
	out := make(map[uuid.UUID][]*domain.AssetThumbnail)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `
		SELECT id,asset_id,tenant_id,preset,blob_path,width,height,created_at
		FROM asset_thumbnails WHERE asset_id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		t := &domain.AssetThumbnail{}
		var preset string
		if err := rows.Scan(&t.ID, &t.AssetID, &t.TenantID, &preset, &t.BlobPath, &t.Width, &t.Height, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Preset = domain.ThumbnailPreset(preset)
		out[t.AssetID] = append(out[t.AssetID], t)
	}
	return out, nil
}

func (r *AssetRepo) GetThumbnails(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) ([]*domain.AssetThumbnail, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,asset_id,tenant_id,preset,blob_path,width,height,created_at
		FROM asset_thumbnails WHERE asset_id=$1
	`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ts []*domain.AssetThumbnail
	for rows.Next() {
		t := &domain.AssetThumbnail{}
		var preset string
		if err := rows.Scan(&t.ID, &t.AssetID, &t.TenantID, &preset, &t.BlobPath, &t.Width, &t.Height, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Preset = domain.ThumbnailPreset(preset)
		ts = append(ts, t)
	}
	return ts, nil
}

// ── Storage quota ─────────────────────────────────────────────────────────────

func (r *AssetRepo) AddStorageUsed(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, delta int64) error {
	_, err := tx.Exec(ctx,
		`UPDATE tenants SET storage_used_bytes = storage_used_bytes + $1 WHERE id=$2`,
		delta, tenantID)
	return err
}

func (r *AssetRepo) GetTenantStorageStats(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) (limit, used int64, err error) {
	err = tx.QueryRow(ctx,
		`SELECT storage_limit_bytes, storage_used_bytes FROM tenants WHERE id=$1`, tenantID,
	).Scan(&limit, &used)
	return
}

// ── Audit ─────────────────────────────────────────────────────────────────────

func (r *AssetRepo) InsertAuditLog(ctx context.Context, tx pgx.Tx, l *domain.AuditLog) error {
	details := l.Details
	if details == nil {
		details = json.RawMessage(`{}`)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO audit_log
			(id,tenant_id,user_id,action,resource_type,resource_id,details,ip_address,user_agent)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, l.ID, l.TenantID, l.UserID, l.Action, l.ResourceType, l.ResourceID, details, l.IPAddress, l.UserAgent)
	return err
}

// ── Scanner ───────────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanAsset(row scannable) (*domain.Asset, error) {
	a := &domain.Asset{}
	var status string
	err := row.Scan(
		&a.ID, &a.TenantID, &a.UploadedBy, &a.Filename, &a.OriginalFilename, &a.MimeType,
		&a.FileSizeBytes, &a.BlobPath, &status, &a.CurrentVersion,
		&a.Width, &a.Height, &a.DurationSeconds, &a.Metadata, &a.AITags, &a.Checksum,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan asset: %w", err)
	}
	a.Status = domain.AssetStatus(status)
	return a, nil
}
