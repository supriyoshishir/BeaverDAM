package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type RoleRepo struct{}

func NewRoleRepo() *RoleRepo { return &RoleRepo{} }

// allPermCodes is the canonical list of permission codes seeded in migration 014.
var allPermCodes = []string{
	"asset:view", "asset:upload", "asset:edit", "asset:delete", "asset:download", "asset:share",
	"collection:view", "collection:create", "collection:edit", "collection:delete",
	"workflow:view", "workflow:create", "workflow:approve", "workflow:manage",
	"comment:view", "comment:create", "comment:delete",
	"user:view", "user:invite", "user:manage", "user:remove",
	"tenant:settings", "tenant:billing",
	"tag:view", "tag:create", "tag:edit", "tag:delete",
	"analytics:view",
	"share_link:create", "share_link:manage",
}

var editorPerms = []string{
	"asset:view", "asset:upload", "asset:edit", "asset:delete", "asset:download", "asset:share",
	"collection:view", "collection:create", "collection:edit", "collection:delete",
	"workflow:view", "workflow:create", "workflow:approve",
	"comment:view", "comment:create", "comment:delete",
	"tag:view", "tag:create", "tag:edit", "tag:delete",
	"share_link:create", "analytics:view",
}

var viewerPerms = []string{
	"asset:view", "asset:download",
	"collection:view",
	"comment:view",
	"tag:view",
}

var externalViewerPerms = []string{
	"asset:view",
	"collection:view",
}

// adminPerms = all except tenant:billing.
func adminPerms() []string {
	out := make([]string, 0, len(allPermCodes))
	for _, c := range allPermCodes {
		if c != "tenant:billing" {
			out = append(out, c)
		}
	}
	return out
}

// systemRolePerms maps role name → permission codes it receives.
var systemRolePerms = map[string][]string{
	"owner":           allPermCodes,
	"admin":           adminPerms(),
	"editor":          editorPerms,
	"viewer":          viewerPerms,
	"external_viewer": externalViewerPerms,
}

// SeedSystemRoles creates the five system roles for a newly registered tenant
// and assigns their permissions. Requires tenant RLS context to be set.
func (r *RoleRepo) SeedSystemRoles(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) (map[string]uuid.UUID, error) {
	// Load global permission codes → IDs.
	rows, err := tx.Query(ctx, "SELECT id, code FROM permissions")
	if err != nil {
		return nil, err
	}
	permIDs := make(map[string]uuid.UUID)
	for rows.Next() {
		var id uuid.UUID
		var code string
		if err := rows.Scan(&id, &code); err != nil {
			return nil, err
		}
		permIDs[code] = id
	}
	rows.Close()

	roleIDs := make(map[string]uuid.UUID, len(systemRolePerms))

	for name, codes := range systemRolePerms {
		id := uuid.New()
		_, err := tx.Exec(ctx, `
			INSERT INTO roles (id, tenant_id, name, is_system)
			VALUES ($1,$2,$3,true)
			ON CONFLICT (tenant_id, name) DO NOTHING
		`, id, tenantID, name)
		if err != nil {
			return nil, err
		}
		var actual uuid.UUID
		err = tx.QueryRow(ctx,
			"SELECT id FROM roles WHERE tenant_id=$1 AND name=$2",
			tenantID, name,
		).Scan(&actual)
		if err != nil {
			return nil, err
		}
		roleIDs[name] = actual

		for _, code := range codes {
			permID, ok := permIDs[code]
			if !ok {
				continue
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO role_permissions (role_id, permission_id)
				VALUES ($1,$2) ON CONFLICT DO NOTHING
			`, actual, permID)
			if err != nil {
				return nil, err
			}
		}
	}
	return roleIDs, nil
}

// GetPermissions returns the permission codes for a role.
func (r *RoleRepo) GetPermissions(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT p.code
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.code
	`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, nil
}

// RoleWithMeta is a role plus its permission codes and member count, for the
// roles-management UI.
type RoleWithMeta struct {
	Role        domain.Role
	Permissions []string
	MemberCount int
}

// ListRolesWithMeta returns all roles for the tenant with permissions + counts.
func (r *RoleRepo) ListRolesWithMeta(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) ([]*RoleWithMeta, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, tenant_id, name, description, is_system, created_at
		FROM roles WHERE tenant_id=$1 ORDER BY is_system DESC, name ASC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []*RoleWithMeta
	for rows.Next() {
		var role domain.Role
		if err := rows.Scan(&role.ID, &role.TenantID, &role.Name, &role.Description, &role.IsSystem, &role.CreatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, &RoleWithMeta{Role: role})
	}
	rows.Close()

	for _, rm := range roles {
		perms, err := r.GetPermissions(ctx, tx, rm.Role.ID)
		if err != nil {
			return nil, err
		}
		rm.Permissions = perms
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM tenant_memberships WHERE role_id=$1`, rm.Role.ID,
		).Scan(&rm.MemberCount); err != nil {
			return nil, err
		}
	}
	return roles, nil
}

// CreateRole inserts a custom (non-system) role.
func (r *RoleRepo) CreateRole(ctx context.Context, tx pgx.Tx, role *domain.Role) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO roles (id, tenant_id, name, description, is_system)
		VALUES ($1,$2,$3,$4,false)
	`, role.ID, role.TenantID, role.Name, role.Description)
	return err
}

// UpdateRoleMeta updates a role's name + description.
func (r *RoleRepo) UpdateRoleMeta(ctx context.Context, tx pgx.Tx, roleID uuid.UUID, name string, description *string) error {
	_, err := tx.Exec(ctx,
		`UPDATE roles SET name=$2, description=$3 WHERE id=$1`, roleID, name, description)
	return err
}

// SetPermissions replaces a role's permissions with the given codes.
func (r *RoleRepo) SetPermissions(ctx context.Context, tx pgx.Tx, roleID uuid.UUID, codes []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id=$1`, roleID); err != nil {
		return err
	}
	for _, code := range codes {
		var permID uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM permissions WHERE code=$1`, code).Scan(&permID); err != nil {
			continue // unknown code — skip
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`,
			roleID, permID); err != nil {
			return err
		}
	}
	return nil
}

// DeleteRole removes a role. Caller must ensure it is non-system and unused.
func (r *RoleRepo) DeleteRole(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM roles WHERE id=$1`, roleID)
	return err
}

// GetByID returns a role by ID.
func (r *RoleRepo) GetByID(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) (*domain.Role, error) {
	var role domain.Role
	err := tx.QueryRow(ctx, `
		SELECT id, tenant_id, name, description, is_system, created_at
		FROM roles WHERE id=$1
	`, roleID).Scan(&role.ID, &role.TenantID, &role.Name, &role.Description, &role.IsSystem, &role.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// ListPermissions returns all permission codes + categories (the catalog).
func (r *RoleRepo) ListPermissions(ctx context.Context, tx pgx.Tx) ([]domain.Permission, error) {
	rows, err := tx.Query(ctx, `SELECT id, code, description, category FROM permissions ORDER BY category, code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Permission
	for rows.Next() {
		var p domain.Permission
		var cat string
		if err := rows.Scan(&p.ID, &p.Code, &p.Description, &cat); err != nil {
			return nil, err
		}
		p.Category = domain.PermissionCategory(cat)
		out = append(out, p)
	}
	return out, nil
}

// GetName returns the name of a role by ID.
func (r *RoleRepo) GetName(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) (string, error) {
	var name string
	err := tx.QueryRow(ctx, "SELECT name FROM roles WHERE id=$1", roleID).Scan(&name)
	return name, err
}

// GetIDByName returns the role ID for a role name within the tenant.
func (r *RoleRepo) GetIDByName(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, name string) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx,
		"SELECT id FROM roles WHERE tenant_id=$1 AND name=$2", tenantID, name,
	).Scan(&id)
	return id, err
}
