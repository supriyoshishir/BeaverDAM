package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type MembershipRepo struct{}

func NewMembershipRepo() *MembershipRepo { return &MembershipRepo{} }

func (r *MembershipRepo) Create(ctx context.Context, tx pgx.Tx, m *domain.TenantMembership) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO tenant_memberships (id,tenant_id,user_id,role_id,is_active)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (tenant_id, user_id) DO NOTHING
	`, m.ID, m.TenantID, m.UserID, m.RoleID, m.IsActive)
	return err
}

// ListByUser returns all memberships for a user across all tenants.
// NOTE: runs without tenant RLS context (superuser in dev; use security-definer function in prod).
func (r *MembershipRepo) ListByUser(ctx context.Context, tx pgx.Tx, userID uuid.UUID) ([]*domain.TenantMembership, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,user_id,role_id,is_active,joined_at
		FROM tenant_memberships
		WHERE user_id=$1
		ORDER BY joined_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ms []*domain.TenantMembership
	for rows.Next() {
		m, err := scanMembership(rows)
		if err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, nil
}

// GetByUserAndTenant fetches a single membership.
func (r *MembershipRepo) GetByUserAndTenant(ctx context.Context, tx pgx.Tx, userID, tenantID uuid.UUID) (*domain.TenantMembership, error) {
	return scanMembership(tx.QueryRow(ctx, `
		SELECT id,tenant_id,user_id,role_id,is_active,joined_at
		FROM tenant_memberships
		WHERE user_id=$1 AND tenant_id=$2
	`, userID, tenantID))
}

// ListUserIDsByRoleName returns the active members holding the named role.
// Requires tenant RLS context to be set.
func (r *MembershipRepo) ListUserIDsByRoleName(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, roleName string) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `
		SELECT m.user_id
		FROM tenant_memberships m
		JOIN roles r ON r.id = m.role_id
		WHERE m.tenant_id = $1 AND r.name = $2 AND m.is_active = true
	`, tenantID, roleName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// RoleNameForUser returns the user's role name within the tenant ("" if none).
func (r *MembershipRepo) RoleNameForUser(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (string, error) {
	var name string
	err := tx.QueryRow(ctx, `
		SELECT r.name
		FROM tenant_memberships m
		JOIN roles r ON r.id = m.role_id
		WHERE m.tenant_id = $1 AND m.user_id = $2 AND m.is_active = true
	`, tenantID, userID).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

// Member is a tenant member joined with their user + role for list views.
type Member struct {
	UserID      uuid.UUID
	Email       string
	DisplayName string
	RoleID      uuid.UUID
	RoleName    string
	IsActive    bool
	JoinedAt    time.Time
}

// ListMembers returns every membership in the tenant with user + role details.
func (r *MembershipRepo) ListMembers(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) ([]*Member, error) {
	rows, err := tx.Query(ctx, `
		SELECT m.user_id, u.email, u.display_name, m.role_id, ro.name, m.is_active, m.joined_at
		FROM tenant_memberships m
		JOIN users u ON u.id = m.user_id
		JOIN roles ro ON ro.id = m.role_id
		WHERE m.tenant_id = $1
		ORDER BY m.joined_at ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Member
	for rows.Next() {
		m := &Member{}
		if err := rows.Scan(&m.UserID, &m.Email, &m.DisplayName, &m.RoleID, &m.RoleName, &m.IsActive, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// UpdateRole changes a member's role within the tenant.
func (r *MembershipRepo) UpdateRole(ctx context.Context, tx pgx.Tx, tenantID, userID, roleID uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`UPDATE tenant_memberships SET role_id=$3 WHERE tenant_id=$1 AND user_id=$2`,
		tenantID, userID, roleID)
	return err
}

// SetActive activates or deactivates a member.
func (r *MembershipRepo) SetActive(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID, active bool) error {
	_, err := tx.Exec(ctx,
		`UPDATE tenant_memberships SET is_active=$3 WHERE tenant_id=$1 AND user_id=$2`,
		tenantID, userID, active)
	return err
}

// CountByRole returns how many memberships reference a role (active or not).
func (r *MembershipRepo) CountByRole(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM tenant_memberships WHERE role_id=$1`, roleID).Scan(&n)
	return n, err
}

func scanMembership(row interface {
	Scan(dest ...any) error
}) (*domain.TenantMembership, error) {
	m := &domain.TenantMembership{}
	err := row.Scan(&m.ID, &m.TenantID, &m.UserID, &m.RoleID, &m.IsActive, &m.JoinedAt)
	if err != nil {
		return nil, fmt.Errorf("scan membership: %w", err)
	}
	return m, nil
}
