package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// AnalyticsRepo runs read-only aggregate queries. All queries run inside a
// tenant transaction (RLS scopes them to the current tenant).
type AnalyticsRepo struct{}

func NewAnalyticsRepo() *AnalyticsRepo { return &AnalyticsRepo{} }

type Overview struct {
	TotalAssets       int64 `json:"total_assets"`
	TotalStorageBytes int64 `json:"total_storage_bytes"`
	TotalCollections  int64 `json:"total_collections"`
	TotalUsers        int64 `json:"total_users"`
	TotalDownloads30d int64 `json:"total_downloads_30d"`
	TotalUploads30d   int64 `json:"total_uploads_30d"`
}

func (r *AnalyticsRepo) Overview(ctx context.Context, tx pgx.Tx) (*Overview, error) {
	o := &Overview{}
	err := tx.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM assets WHERE status NOT IN ('pending_upload','archived')),
			(SELECT COALESCE(SUM(file_size_bytes),0) FROM assets WHERE status <> 'archived'),
			(SELECT COUNT(*) FROM collections),
			(SELECT COUNT(*) FROM tenant_memberships WHERE is_active = true),
			(SELECT COUNT(*) FROM audit_log WHERE action = 'share.accessed' AND created_at >= now() - interval '30 days'),
			(SELECT COUNT(*) FROM assets WHERE status <> 'pending_upload' AND created_at >= now() - interval '30 days')
	`).Scan(
		&o.TotalAssets, &o.TotalStorageBytes, &o.TotalCollections,
		&o.TotalUsers, &o.TotalDownloads30d, &o.TotalUploads30d,
	)
	if err != nil {
		return nil, fmt.Errorf("analytics overview: %w", err)
	}
	return o, nil
}

type DailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// UploadsSeries returns daily upload counts for the trailing `days` window.
func (r *AnalyticsRepo) UploadsSeries(ctx context.Context, tx pgx.Tx, days int) ([]DailyCount, error) {
	rows, err := tx.Query(ctx, `
		SELECT to_char(date_trunc('day', created_at), 'YYYY-MM-DD') AS d, COUNT(*)
		FROM assets
		WHERE status <> 'pending_upload'
		  AND created_at >= now() - make_interval(days => $1)
		GROUP BY 1 ORDER BY 1
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DailyCount
	for rows.Next() {
		var p DailyCount
		if err := rows.Scan(&p.Date, &p.Count); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

type DailyBytes struct {
	Date  string `json:"date"`
	Bytes int64  `json:"bytes"`
}

// StorageSeries returns cumulative storage (bytes) per day across the window,
// starting from the baseline of all assets created before the window.
func (r *AnalyticsRepo) StorageSeries(ctx context.Context, tx pgx.Tx, days int) ([]DailyBytes, error) {
	var baseline int64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(file_size_bytes),0) FROM assets
		WHERE status <> 'archived' AND created_at < now() - make_interval(days => $1)
	`, days).Scan(&baseline); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, `
		SELECT to_char(date_trunc('day', created_at), 'YYYY-MM-DD') AS d,
		       COALESCE(SUM(file_size_bytes),0)
		FROM assets
		WHERE status <> 'archived'
		  AND created_at >= now() - make_interval(days => $1)
		GROUP BY 1 ORDER BY 1
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DailyBytes
	running := baseline
	for rows.Next() {
		var date string
		var added int64
		if err := rows.Scan(&date, &added); err != nil {
			return nil, err
		}
		running += added
		out = append(out, DailyBytes{Date: date, Bytes: running})
	}
	return out, nil
}

type TypeCount struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

func (r *AnalyticsRepo) AssetTypes(ctx context.Context, tx pgx.Tx) ([]TypeCount, error) {
	rows, err := tx.Query(ctx, `
		SELECT CASE
			WHEN mime_type LIKE 'image/%' THEN 'image'
			WHEN mime_type LIKE 'video/%' THEN 'video'
			WHEN mime_type LIKE 'audio/%' THEN 'audio'
			ELSE 'document'
		END AS t, COUNT(*)
		FROM assets WHERE status <> 'archived'
		GROUP BY 1 ORDER BY 2 DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TypeCount
	for rows.Next() {
		var t TypeCount
		if err := rows.Scan(&t.Type, &t.Count); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

type TopAsset struct {
	AssetID   uuid.UUID `json:"asset_id"`
	Filename  string    `json:"filename"`
	MimeType  string    `json:"mime_type"`
	Downloads int64     `json:"downloads"`
}

// TopAssets returns the most-accessed assets (by share.accessed audit events).
func (r *AnalyticsRepo) TopAssets(ctx context.Context, tx pgx.Tx, days, limit int) ([]TopAsset, error) {
	rows, err := tx.Query(ctx, `
		SELECT a.id, a.filename, a.mime_type, COUNT(*) AS dl
		FROM audit_log al
		JOIN assets a ON a.id = al.resource_id
		WHERE al.action = 'share.accessed'
		  AND al.resource_type = 'asset'
		  AND al.created_at >= now() - make_interval(days => $1)
		GROUP BY a.id, a.filename, a.mime_type
		ORDER BY dl DESC
		LIMIT $2
	`, days, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TopAsset
	for rows.Next() {
		var t TopAsset
		if err := rows.Scan(&t.AssetID, &t.Filename, &t.MimeType, &t.Downloads); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

type UserActivity struct {
	UserID    uuid.UUID `json:"user_id"`
	Uploads   int64     `json:"uploads"`
	Downloads int64     `json:"downloads"`
}

// UserActivity returns per-user upload and download counts for the window.
func (r *AnalyticsRepo) UserActivity(ctx context.Context, tx pgx.Tx, days int) ([]UserActivity, error) {
	rows, err := tx.Query(ctx, `
		SELECT user_id,
		       COUNT(*) FILTER (WHERE action = 'asset.uploaded')  AS uploads,
		       COUNT(*) FILTER (WHERE action = 'share.accessed')  AS downloads
		FROM audit_log
		WHERE user_id IS NOT NULL
		  AND created_at >= now() - make_interval(days => $1)
		  AND action IN ('asset.uploaded','share.accessed')
		GROUP BY user_id
		ORDER BY uploads + downloads DESC
		LIMIT 20
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserActivity
	for rows.Next() {
		var u UserActivity
		if err := rows.Scan(&u.UserID, &u.Uploads, &u.Downloads); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}
