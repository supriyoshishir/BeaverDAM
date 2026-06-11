package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// AuditRepo reads the append-only audit log. (Writes use AssetRepo.InsertAuditLog.)
type AuditRepo struct{}

func NewAuditRepo() *AuditRepo { return &AuditRepo{} }

// AuditEntry is a read DTO with stable json tags for the API.
type AuditEntry struct {
	ID           uuid.UUID       `json:"id"`
	UserID       *uuid.UUID      `json:"user_id"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resource_type"`
	ResourceID   *uuid.UUID      `json:"resource_id"`
	IPAddress    *string         `json:"ip_address"`
	Details      json.RawMessage `json:"details"`
	CreatedAt    time.Time       `json:"created_at"`
}

// AuditFilter narrows the audit query.
type AuditFilter struct {
	Action       string
	UserID       *uuid.UUID
	ResourceType string
	From         *time.Time
	To           *time.Time
	// Cursor (created_at, id) for keyset pagination (newest-first).
	CursorCreatedAt *time.Time
	CursorID        *uuid.UUID
}

func (f AuditFilter) where(start int) (string, []any) {
	var conds []string
	var args []any
	add := func(v any) int { args = append(args, v); return start + len(args) - 1 }

	if f.Action != "" {
		conds = append(conds, fmt.Sprintf("action = $%d", add(f.Action)))
	}
	if f.UserID != nil {
		conds = append(conds, fmt.Sprintf("user_id = $%d", add(*f.UserID)))
	}
	if f.ResourceType != "" {
		conds = append(conds, fmt.Sprintf("resource_type = $%d", add(f.ResourceType)))
	}
	if f.From != nil {
		conds = append(conds, fmt.Sprintf("created_at >= $%d", add(*f.From)))
	}
	if f.To != nil {
		conds = append(conds, fmt.Sprintf("created_at <= $%d", add(*f.To)))
	}
	if f.CursorCreatedAt != nil && f.CursorID != nil {
		ca := add(*f.CursorCreatedAt)
		id := add(f.CursorID.String())
		conds = append(conds, fmt.Sprintf(
			"(created_at < $%d OR (created_at = $%d AND id::text < $%d))", ca, ca, id,
		))
	}
	if len(conds) == 0 {
		return "TRUE", args
	}
	return strings.Join(conds, " AND "), args
}

// List returns up to limit+1 entries (caller detects has-more).
func (r *AuditRepo) List(ctx context.Context, tx pgx.Tx, f AuditFilter, limit int) ([]*AuditEntry, error) {
	where, args := f.where(1)
	args = append(args, limit+1)
	q := fmt.Sprintf(`
		SELECT id, user_id, action, resource_type, resource_id, ip_address::text, details, created_at
		FROM audit_log
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d
	`, where, len(args))
	return scanAuditRows(ctx, tx, q, args)
}

// All returns every matching entry (no pagination) for CSV export.
func (r *AuditRepo) All(ctx context.Context, tx pgx.Tx, f AuditFilter) ([]*AuditEntry, error) {
	where, args := f.where(1)
	q := fmt.Sprintf(`
		SELECT id, user_id, action, resource_type, resource_id, ip_address::text, details, created_at
		FROM audit_log
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT 10000
	`, where)
	return scanAuditRows(ctx, tx, q, args)
}

func scanAuditRows(ctx context.Context, tx pgx.Tx, q string, args []any) ([]*AuditEntry, error) {
	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*AuditEntry
	for rows.Next() {
		e := &AuditEntry{}
		if err := rows.Scan(&e.ID, &e.UserID, &e.Action, &e.ResourceType,
			&e.ResourceID, &e.IPAddress, &e.Details, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}
