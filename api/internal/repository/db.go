package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps pgxpool and enforces tenant RLS context on all tenant-scoped transactions.
type DB struct {
	pool *pgxpool.Pool
}

func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

// WithTenant executes fn inside a transaction with the RLS tenant context set.
// Every query against a tenant-scoped table must go through this wrapper.
// SET LOCAL is transaction-scoped: cleared on commit/rollback.
func (db *DB) WithTenant(ctx context.Context, tenantID uuid.UUID, fn func(pgx.Tx) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := SetTenantContext(ctx, tx, tenantID); err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// WithNoTenant executes fn in a plain transaction without RLS context.
// Use for global tables (tenants, users, permissions, refresh_tokens)
// and for auth flows that span multiple tenants.
func (db *DB) WithNoTenant(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// WithShareToken executes fn in a transaction with `app.share_token` set, which
// allows the public_share_access RLS policy to expose the single matching
// share_links row without a tenant context. The service is expected to resolve
// the link's tenant and then call SetTenantContext for any tenant-scoped writes.
func (db *DB) WithShareToken(ctx context.Context, token string, fn func(pgx.Tx) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.share_token', $1, true)", token,
	); err != nil {
		return fmt.Errorf("set share token: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// WithPublicTenant executes fn with `app.public_tenant_id` set, which enables the
// public-portal RLS policies to expose only the tenant's PUBLIC collections (and
// the clean assets within them) to unauthenticated visitors. It does NOT set the
// normal tenant context, so private rows remain invisible.
func (db *DB) WithPublicTenant(ctx context.Context, tenantID uuid.UUID, fn func(pgx.Tx) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx,
		"SELECT set_config('app.public_tenant_id', $1, true)", tenantID.String(),
	); err != nil {
		return fmt.Errorf("set public tenant: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SetTenantContext sets the RLS tenant_id on an existing transaction.
// Call this mid-transaction when you need to switch to tenant-scoped writes
// (e.g. during registration: create user+tenant first, then create roles).
func SetTenantContext(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) error {
	_, err := tx.Exec(ctx,
		"SELECT set_config('app.current_tenant_id', $1, true)",
		tenantID.String(),
	)
	if err != nil {
		return fmt.Errorf("set tenant RLS context: %w", err)
	}
	return nil
}

// Pool returns the underlying connection pool.
func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

// ── Context helpers ───────────────────────────────────────────────────────────

type contextKey string

const (
	tenantIDKey    contextKey = "tenant_id"
	userIDKey      contextKey = "user_id"
	roleNameKey    contextKey = "role_name"
	permissionsKey contextKey = "permissions"
)

func WithTenantID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, tenantIDKey, id)
}

func TenantIDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(tenantIDKey).(uuid.UUID)
	return id, ok
}

func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

func UserIDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}

func WithRoleName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, roleNameKey, name)
}

func RoleNameFrom(ctx context.Context) string {
	name, _ := ctx.Value(roleNameKey).(string)
	return name
}

func WithPermissions(ctx context.Context, perms []string) context.Context {
	return context.WithValue(ctx, permissionsKey, perms)
}

func PermissionsFrom(ctx context.Context) []string {
	perms, _ := ctx.Value(permissionsKey).([]string)
	return perms
}

// HasPermission reports whether the permission set in context includes perm.
func HasPermission(ctx context.Context, perm string) bool {
	for _, p := range PermissionsFrom(ctx) {
		if p == perm {
			return true
		}
	}
	return false
}
