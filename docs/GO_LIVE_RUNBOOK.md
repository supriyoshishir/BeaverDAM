# BeaverDAM Go-Live Runbook

Operational steps to take BeaverDAM to production. This complements the
**Deployment (Azure)** section in the root `README.md` and covers the P1–P3
hardening (security, functional, operational) added for go-live.

> Many backend/infra changes here were authored without a local Go/Docker/Azure
> environment. **Compile, migrate, and `terraform plan` against a staging
> subscription before production.**

---

## 1. Prerequisites (one-time)

- Go 1.25+ toolchain (CI uses 1.26), Docker, Terraform 1.7+, `az` CLI, `psql`.
- A GitHub repo + remote (`git remote add origin … && git push -u origin main`).
- Azure subscription + a service principal with federated GitHub OIDC creds.
- Terraform remote state backend (`backend.hcl`) — see README.

---

## 2. Secrets & Terraform variables

Set these as `TF_VAR_*` (CI) or in a non-committed `*.tfvars`:

| Variable | Purpose | Required |
| --- | --- | --- |
| `db_admin_password` | Postgres admin (migrations + role script only) | yes |
| `jwt_secret` | JWT signing (≥32 bytes) | yes |
| `image_tag` | Container image tag (git SHA) — prod | yes |
| `frontend_origins` | Blob CORS allow-list; **must be the real web origin(s)**, no `*` | yes (prod) |
| `alert_email` | Ops email for monitoring alerts | recommended |
| `acs_connection_string` | Azure Communication Services connection string (email). Empty ⇒ dev log sender | for email |
| `email_from_address` | Verified ACS sender, e.g. `DoNotReply@yourdomain.com` | for email |

Key Vault secrets are created by the `keyvault` module; the compute module
resolves them via the apps' user-assigned identity. `acs-connection-string` is
only created when `acs_connection_string` is non-empty.

---

## 3. Email (Azure Communication Services)

The app sends email via the ACS Email REST API (HMAC-signed; no SDK dependency).

1. Create an **Azure Communication Services** resource + an **Email
   Communication Service** with a verified sender domain (Azure-managed or your
   own DNS).
2. Copy the ACS **connection string** → `TF_VAR_acs_connection_string`.
3. Set `TF_VAR_email_from_address` to the verified sender (e.g.
   `DoNotReply@<your-domain>`).
4. Prod compute already sets `EMAIL_USE_LOG=false`; with both values present the
   API switches from the dev log sender to real delivery.

Exercised flows: forgot-password (`/auth/forgot-password` → `/auth/reset-password`)
and member invites (`/users/invite` → set-password link).

---

## 4. Malware scanning (Microsoft Defender for Storage)

Prod enables on-upload scanning (`storage` module `enable_defender = true`):

- Defender scans each blob and emits `Microsoft.Security.MalwareScanningResult`.
- An Event Grid system topic routes those to the `asset-scan-result` Service Bus
  topic (Event Grid identity granted **Service Bus Data Sender**).
- The worker (`SCAN_MODE=defender`) consumes them: malicious ⇒ asset
  **quarantined**, blob deleted, audit-logged; clean ⇒ `scanning` → `clean`.

Notes:
- Uploaded assets sit in **`scanning`** until the async verdict arrives (fail-closed).
- Defender for Storage has a per-GB cost; tune `malware_scan_cap_gb`.
- Verify the Event Grid subscription delivers (Defender event types can vary by
  region/SKU) — test by uploading the EICAR test file to a public sandbox tenant.

---

## 5. Database: least-privilege app role (CRITICAL)

In dev the app connects as a superuser, which **bypasses RLS** — tenant
isolation is NOT enforced. Production MUST use the non-superuser role.

```bash
# After migrations are applied, as the admin/migration role:
psql "<admin connection string>" \
  -v app_password="$BEAVERDAM_APP_DB_PASSWORD" \
  -v dbname=beaverdam \
  -f api/scripts/create_app_role.sql
```

Then point the app's `DATABASE_URL` (the `db-connection-string` Key Vault
secret) at **`beaverdam_app`**, keeping the admin role only for migrations.

---

## 6. Migrations

Run the migrate image as a one-time Container App job (see `deploy-dev.yml`).
New since the last release: `000019` (password reset tokens), `000020`
(asset `scanning` status), `000021` (public-portal RLS policies).

> `000021` adds public-read RLS policies for the unauthenticated portal. These
> are **unverified against a live Postgres** — test tenant isolation (a visitor
> must only see `is_public` collections of the named tenant) before relying on it.

---

## 7. Blob CORS

The `storage` module sets a CORS rule (GET/PUT/POST/HEAD/OPTIONS) for direct
browser uploads. Prod `frontend_origins` must list the real web origin(s); `*`
is rejected by a variable validation.

**Local dev (Azurite):** Azurite needs CORS set explicitly, e.g.:

```bash
az storage cors add --services b --methods GET PUT POST OPTIONS HEAD \
  --origins '*' --allowed-headers '*' --exposed-headers '*' --max-age 3600 \
  --connection-string "UseDevelopmentStorage=true"
```

---

## 8. Monitoring & alerts

The `monitoring` module provisions an action group (email receiver from
`alert_email`) and App Insights metric alerts: failed requests, server
exceptions, and >3s p-avg latency. Disabled in dev (`enable_alerts = false`).
Confirm alerts fire to the ops inbox after the first deploy.

---

## 9. Backups & restore

Prod Postgres: `backup_retention_days = 35`, `geo_redundant_backup_enabled = true`.
Blob storage: GRS + 30-day soft-delete + versioning.

**Test restore before launch:** perform a point-in-time restore of the Flexible
Server to a scratch server and confirm the data + a sample query. Document the
RPO/RTO you observe.

---

## 10. First deploy checklist

1. `cd api && go mod tidy && go build ./... && go test ./...` (needs Docker for
   the DB-backed tests).
2. Build + push all four images (api, worker, migrate, web) to ACR.
3. `terraform plan` on a **staging** subscription; review; `apply`.
4. Run the migrate job; run `create_app_role.sql`; switch `DATABASE_URL` to
   `beaverdam_app`.
5. Smoke test `GET /healthz` (api + worker) and the web `/login`.
6. Verify: email delivery, an upload → `scanning` → `clean`, alerts, a PITR restore.
7. Promote to prod via `deploy-prod.yml` (manual approval gate).
