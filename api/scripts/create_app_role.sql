-- Least-privilege application database role for production.
--
-- WHY: in dev the app connects as the database superuser, which BYPASSES row
-- level security — so the multi-tenant RLS policies (migration 000012, FORCE
-- ROW LEVEL SECURITY) are NOT actually enforced. Production MUST connect as a
-- non-superuser role without BYPASSRLS so tenant isolation is real.
--
-- This is a one-time operational script (roles are server-level, not part of the
-- versioned schema migrations). Run it AS THE ADMIN/MIGRATION ROLE, AFTER the
-- migrations have been applied, so the GRANTs cover existing tables. The
-- ALTER DEFAULT PRIVILEGES lines ensure tables created by future migrations
-- (run as this same admin role) are granted automatically.
--
-- Usage:
--   psql "<admin connection string>" \
--        -v app_password="$BEAVERDAM_APP_DB_PASSWORD" \
--        -v dbname=beaverdam \
--        -f create_app_role.sql
--
-- Then point the api/worker DATABASE_URL at the beaverdam_app role; keep the
-- admin role only for migrations and this script.

\set ON_ERROR_STOP on

\if :{?dbname}
\else
  \set dbname beaverdam
\endif

-- Create the role if it doesn't exist (idempotent).
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'beaverdam_app') THEN
    CREATE ROLE beaverdam_app LOGIN;
  END IF;
END
$$;

-- Enforce least privilege + (re)set the password every run.
ALTER ROLE beaverdam_app WITH
  LOGIN
  NOSUPERUSER
  NOCREATEDB
  NOCREATEROLE
  NOBYPASSRLS
  PASSWORD :'app_password';

-- Connect + schema usage.
GRANT CONNECT ON DATABASE :"dbname" TO beaverdam_app;
GRANT USAGE ON SCHEMA public TO beaverdam_app;

-- DML on all current application tables + sequences (no DDL, no TRUNCATE).
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO beaverdam_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO beaverdam_app;

-- Future tables/sequences created by the current (admin) role in later migrations.
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO beaverdam_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO beaverdam_app;
