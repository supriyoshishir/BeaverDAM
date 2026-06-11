// Seed populates the database with a demo tenant, admin user, system roles,
// and sample data. Safe to run multiple times (ON CONFLICT DO NOTHING / WHERE NOT EXISTS).
// Runs as the database superuser, which bypasses FORCE ROW LEVEL SECURITY.
//
// Usage:
//
//	DATABASE_URL=postgres://... go run ./cmd/seed
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://beaverdam:beaverdam@localhost:5432/beaverdam_dev?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect")
	}
	defer pool.Close()

	if err := run(ctx, pool); err != nil {
		log.Fatal().Err(err).Msg("seed failed")
	}
	log.Info().Msg("seed complete — admin@demo.com / password123")
}

func run(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tenantID, err := seedTenant(ctx, tx)
	if err != nil {
		return fmt.Errorf("tenant: %w", err)
	}
	log.Info().Str("id", tenantID.String()).Msg("tenant ready")

	userID, err := seedAdminUser(ctx, tx)
	if err != nil {
		return fmt.Errorf("user: %w", err)
	}
	log.Info().Str("id", userID.String()).Msg("user ready")

	// Permissions are seeded via migration 014; just load their IDs here.
	permIDs, err := loadPermissionIDs(ctx, tx)
	if err != nil {
		return fmt.Errorf("load permissions: %w", err)
	}
	log.Info().Int("count", len(permIDs)).Msg("permissions loaded")

	roleIDs, err := seedRoles(ctx, tx, tenantID, permIDs)
	if err != nil {
		return fmt.Errorf("roles: %w", err)
	}
	log.Info().Int("count", len(roleIDs)).Msg("roles ready")

	if err := seedMembership(ctx, tx, tenantID, userID, roleIDs["owner"]); err != nil {
		return fmt.Errorf("membership: %w", err)
	}
	log.Info().Msg("membership ready")

	if err := seedSampleData(ctx, tx, tenantID, userID); err != nil {
		return fmt.Errorf("sample data: %w", err)
	}
	log.Info().Msg("sample data ready")

	return tx.Commit(ctx)
}

// ── Tenant ────────────────────────────────────────────────────────────────────

func seedTenant(ctx context.Context, tx pgx.Tx) (uuid.UUID, error) {
	id := uuid.New()
	_, err := tx.Exec(ctx, `
		INSERT INTO tenants (id,name,slug,plan,storage_limit_bytes)
		VALUES ($1,'Demo Organization','demo','pro',10737418240)
		ON CONFLICT (slug) DO NOTHING
	`, id)
	if err != nil {
		return uuid.Nil, err
	}
	var actual uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM tenants WHERE slug='demo'`).Scan(&actual)
	return actual, err
}

// ── Admin user ────────────────────────────────────────────────────────────────

func seedAdminUser(ctx context.Context, tx pgx.Tx) (uuid.UUID, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil, err
	}
	id := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id,email,password_hash,display_name,email_verified,is_active)
		VALUES ($1,'admin@demo.com',$2,'Demo Admin',true,true)
		ON CONFLICT (email) DO NOTHING
	`, id, string(hash))
	if err != nil {
		return uuid.Nil, err
	}
	var actual uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email='admin@demo.com'`).Scan(&actual)
	return actual, err
}

// ── Permissions (seeded by migration 014) ────────────────────────────────────

func loadPermissionIDs(ctx context.Context, tx pgx.Tx) (map[string]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT id, code FROM permissions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make(map[string]uuid.UUID)
	for rows.Next() {
		var id uuid.UUID
		var code string
		if err := rows.Scan(&id, &code); err != nil {
			return nil, err
		}
		ids[code] = id
	}
	return ids, nil
}

// ── System roles ──────────────────────────────────────────────────────────────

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

var rolePerms = map[string][]string{
	"owner": allPermCodes,
	"admin": without(allPermCodes, "tenant:billing"),
	"editor": {
		"asset:view", "asset:upload", "asset:edit", "asset:delete", "asset:download", "asset:share",
		"collection:view", "collection:create", "collection:edit", "collection:delete",
		"workflow:view", "workflow:create", "workflow:approve",
		"comment:view", "comment:create", "comment:delete",
		"tag:view", "tag:create", "tag:edit", "tag:delete",
		"share_link:create", "analytics:view",
	},
	"viewer": {
		"asset:view", "asset:download",
		"collection:view",
		"comment:view",
		"tag:view",
	},
	"external_viewer": {
		"asset:view",
		"collection:view",
	},
}

func seedRoles(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, permIDs map[string]uuid.UUID) (map[string]uuid.UUID, error) {
	roleIDs := make(map[string]uuid.UUID, len(rolePerms))
	for name, codes := range rolePerms {
		id := uuid.New()
		_, err := tx.Exec(ctx, `
			INSERT INTO roles (id,tenant_id,name,is_system)
			VALUES ($1,$2,$3,true)
			ON CONFLICT (tenant_id,name) DO NOTHING
		`, id, tenantID, name)
		if err != nil {
			return nil, fmt.Errorf("role %s: %w", name, err)
		}
		var actual uuid.UUID
		if err := tx.QueryRow(ctx,
			`SELECT id FROM roles WHERE tenant_id=$1 AND name=$2`, tenantID, name,
		).Scan(&actual); err != nil {
			return nil, err
		}
		roleIDs[name] = actual

		for _, code := range codes {
			pID, ok := permIDs[code]
			if !ok {
				continue
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO role_permissions (role_id,permission_id)
				VALUES ($1,$2) ON CONFLICT DO NOTHING
			`, actual, pID)
			if err != nil {
				return nil, fmt.Errorf("role_permission %s→%s: %w", name, code, err)
			}
		}
	}
	return roleIDs, nil
}

// ── Membership ────────────────────────────────────────────────────────────────

func seedMembership(ctx context.Context, tx pgx.Tx, tenantID, userID, roleID uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO tenant_memberships (id,tenant_id,user_id,role_id,is_active)
		VALUES ($1,$2,$3,$4,true)
		ON CONFLICT (tenant_id,user_id) DO NOTHING
	`, uuid.New(), tenantID, userID, roleID)
	return err
}

// ── Sample data ───────────────────────────────────────────────────────────────

func seedSampleData(ctx context.Context, tx pgx.Tx, tenantID, createdBy uuid.UUID) error {
	tags := []struct{ name, category string }{
		{"product-photo", "content-type"},
		{"brand", "content-type"},
		{"hero", "placement"},
		{"social-media", "placement"},
		{"approved", "status"},
		{"needs-review", "status"},
	}
	for _, t := range tags {
		if _, err := tx.Exec(ctx, `
			INSERT INTO tags (id,tenant_id,name,category)
			VALUES ($1,$2,$3,$4) ON CONFLICT (tenant_id,name) DO NOTHING
		`, uuid.New(), tenantID, t.name, t.category); err != nil {
			return fmt.Errorf("tag %s: %w", t.name, err)
		}
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO collections (id,tenant_id,name,slug,is_public,created_by)
		SELECT $1,$2,'Brand Assets','brand-assets',false,$3
		WHERE NOT EXISTS (
			SELECT 1 FROM collections
			WHERE tenant_id=$2 AND slug='brand-assets' AND parent_id IS NULL
		)
	`, uuid.New(), tenantID, createdBy)
	return err
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func without(codes []string, exclude ...string) []string {
	ex := make(map[string]bool, len(exclude))
	for _, e := range exclude {
		ex[e] = true
	}
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if !ex[c] {
			out = append(out, c)
		}
	}
	return out
}
