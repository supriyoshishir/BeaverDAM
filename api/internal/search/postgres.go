package search

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

// PostgresSearch implements SearchService using Postgres full-text search.
type PostgresSearch struct {
	db *repository.DB
}

func NewPostgres(db *repository.DB) *PostgresSearch {
	return &PostgresSearch{db: db}
}

// IndexAsset is a no-op: the generated tsvector column is maintained automatically.
func (p *PostgresSearch) IndexAsset(_ context.Context, _ uuid.UUID, _ *domain.Asset) error {
	return nil
}

// RemoveAsset is a no-op: DELETE CASCADE removes the asset from search automatically.
func (p *PostgresSearch) RemoveAsset(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return nil
}

// SearchAssets executes a Postgres FTS query with filters and returns faceted results.
func (p *PostgresSearch) SearchAssets(ctx context.Context, tenantID uuid.UUID, q Query) (*Result, error) {
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	var result Result

	err := p.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var args []any
		add := func(v any) int { args = append(args, v); return len(args) }

		// ── WHERE conditions ──────────────────────────────────────────────
		conds := []string{"status NOT IN ('pending_upload','archived')"}
		var tsArgN int

		if q.Q != "" {
			tsArgN = add(q.Q)
			conds = append(conds, fmt.Sprintf(
				"search_vector @@ plainto_tsquery('english', $%d)", tsArgN,
			))
		}
		if q.Type != "" {
			conds = append(conds, fmt.Sprintf("mime_type LIKE $%d", add(mimePrefix(q.Type)+"%")))
		}
		if q.DateFrom != nil {
			conds = append(conds, fmt.Sprintf("created_at >= $%d", add(*q.DateFrom)))
		}
		if q.DateTo != nil {
			conds = append(conds, fmt.Sprintf("created_at <= $%d", add(*q.DateTo)))
		}
		if q.MinWidth != nil {
			conds = append(conds, fmt.Sprintf("width >= $%d", add(*q.MinWidth)))
		}
		if q.MaxFileSize != nil {
			conds = append(conds, fmt.Sprintf("file_size_bytes <= $%d", add(*q.MaxFileSize)))
		}
		switch q.Orientation {
		case "landscape":
			conds = append(conds, "width > height AND width IS NOT NULL")
		case "portrait":
			conds = append(conds, "height > width AND height IS NOT NULL")
		case "square":
			conds = append(conds, "width = height AND width IS NOT NULL")
		}
		if q.CollectionID != nil {
			conds = append(conds, fmt.Sprintf(
				"id IN (SELECT asset_id FROM collection_assets WHERE collection_id=$%d)",
				add(*q.CollectionID),
			))
		}
		for _, tag := range q.Tags {
			conds = append(conds, fmt.Sprintf(
				"id IN (SELECT at.asset_id FROM asset_tags at JOIN tags t ON t.id=at.tag_id WHERE t.name=$%d)",
				add(tag),
			))
		}
		if q.Cursor != "" {
			ca, id, err := decodeCursor(q.Cursor)
			if err == nil {
				n1, n2 := add(ca), add(id.String())
				conds = append(conds, fmt.Sprintf(
					"(created_at < $%d OR (created_at = $%d AND id::text < $%d))",
					n1, n1, n2,
				))
			}
		}

		where := strings.Join(conds, " AND ")

		// ── ORDER BY ──────────────────────────────────────────────────────
		dir := "DESC"
		if strings.EqualFold(q.SortOrder, "asc") {
			dir = "ASC"
		}
		var orderBy string
		switch q.SortBy {
		case "filename", "file_size_bytes", "created_at":
			orderBy = fmt.Sprintf("%s %s, id %s", q.SortBy, dir, dir)
		default:
			if q.Q != "" {
				orderBy = fmt.Sprintf(
					"ts_rank(search_vector, plainto_tsquery('english', $%d)) DESC, created_at DESC",
					tsArgN,
				)
			} else {
				orderBy = "created_at DESC, id DESC"
			}
		}

		// ── Optional headline column ───────────────────────────────────────
		headlineCol := ""
		if q.Q != "" {
			headlineCol = fmt.Sprintf(
				", ts_headline('english', filename, plainto_tsquery('english', $%d), 'MaxFragments=1') AS hl",
				tsArgN,
			)
		}

		// ── Main query ────────────────────────────────────────────────────
		mainArgs := append(append([]any(nil), args...), limit+1)
		mainSQL := fmt.Sprintf(`
			SELECT id,tenant_id,uploaded_by,filename,original_filename,mime_type,
			       file_size_bytes,blob_path,status,current_version,
			       width,height,duration_seconds,metadata,ai_tags,checksum,created_at,updated_at
			       %s
			FROM assets
			WHERE %s
			ORDER BY %s
			LIMIT $%d
		`, headlineCol, where, orderBy, len(mainArgs))

		rows, err := tx.Query(ctx, mainSQL, mainArgs...)
		if err != nil {
			return fmt.Errorf("search: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			a, hl, err := scanHit(rows, q.Q != "")
			if err != nil {
				return err
			}
			result.Hits = append(result.Hits, &Hit{Asset: a, Highlights: hl})
		}
		rows.Close()

		// ── Total count ───────────────────────────────────────────────────
		_ = tx.QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM assets WHERE %s`, where), args...).
			Scan(&result.Total)

		// ── Type facets ───────────────────────────────────────────────────
		typeRows, err := tx.Query(ctx, fmt.Sprintf(`
			SELECT CASE
				WHEN mime_type LIKE 'image/%%'  THEN 'image'
				WHEN mime_type LIKE 'video/%%'  THEN 'video'
				WHEN mime_type LIKE 'audio/%%'  THEN 'audio'
				ELSE 'document'
			END, COUNT(*) FROM assets WHERE %s GROUP BY 1`, where), args...)
		if err == nil {
			result.Facets.Type = make(map[string]int)
			for typeRows.Next() {
				var k string
				var v int
				if typeRows.Scan(&k, &v) == nil {
					result.Facets.Type[k] = v
				}
			}
			typeRows.Close()
		}

		// ── Tag facets ────────────────────────────────────────────────────
		tagRows, err := tx.Query(ctx, fmt.Sprintf(`
			SELECT t.name, COUNT(*) FROM assets a
			JOIN asset_tags at ON at.asset_id=a.id
			JOIN tags t ON t.id=at.tag_id
			WHERE %s GROUP BY t.name ORDER BY 2 DESC LIMIT 20`, where), args...)
		if err == nil {
			result.Facets.Tags = make(map[string]int)
			for tagRows.Next() {
				var k string
				var v int
				if tagRows.Scan(&k, &v) == nil {
					result.Facets.Tags[k] = v
				}
			}
			tagRows.Close()
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	result.HasMore = len(result.Hits) > limit
	if result.HasMore {
		result.Hits = result.Hits[:limit]
	}
	if result.HasMore && len(result.Hits) > 0 {
		last := result.Hits[len(result.Hits)-1]
		result.NextCursor = encodeCursor(last.Asset.CreatedAt, last.Asset.ID)
	}
	return &result, nil
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func scanHit(row interface{ Scan(...any) error }, withHL bool) (*domain.Asset, map[string]string, error) {
	a := &domain.Asset{}
	var status string
	dest := []any{
		&a.ID, &a.TenantID, &a.UploadedBy, &a.Filename, &a.OriginalFilename, &a.MimeType,
		&a.FileSizeBytes, &a.BlobPath, &status, &a.CurrentVersion,
		&a.Width, &a.Height, &a.DurationSeconds, &a.Metadata, &a.AITags, &a.Checksum,
		&a.CreatedAt, &a.UpdatedAt,
	}
	var hl *string
	if withHL {
		dest = append(dest, &hl)
	}
	if err := row.Scan(dest...); err != nil {
		return nil, nil, err
	}
	a.Status = domain.AssetStatus(status)
	var highlights map[string]string
	if hl != nil {
		highlights = map[string]string{"filename": *hl}
	}
	return a, highlights, nil
}

func mimePrefix(assetType string) string {
	switch assetType {
	case "image":
		return "image/"
	case "video":
		return "video/"
	case "audio":
		return "audio/"
	default:
		return "application/"
	}
}

type pCursor struct {
	CA time.Time `json:"ca"`
	ID uuid.UUID `json:"id"`
}

func encodeCursor(ca time.Time, id uuid.UUID) string {
	b, _ := json.Marshal(pCursor{CA: ca, ID: id})
	return base64.URLEncoding.EncodeToString(b)
}

func decodeCursor(s string) (time.Time, uuid.UUID, error) {
	b, err := base64.URLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	var c pCursor
	if err := json.Unmarshal(b, &c); err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return c.CA, c.ID, nil
}
