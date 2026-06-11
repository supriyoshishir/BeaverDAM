# BeaverDAM

**A production-shaped, multi-tenant Digital Asset Management (DAM) SaaS** — organisations upload, organise, process, and share digital assets (images, video, documents, audio) across internal teams and external stakeholders.

Built as a full vertical slice: a Go API + background worker, a Next.js 16 app, and the Azure infrastructure to run it — with tenant isolation enforced at the database, an asynchronous media-processing pipeline, and CI/CD.

![License](https://img.shields.io/badge/license-MIT-blue)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-16-black?logo=next.js)
![Terraform](https://img.shields.io/badge/IaC-Terraform-7B42BC?logo=terraform&logoColor=white)
<!-- After pushing, add the CI badge (replace OWNER/REPO):
![CI](https://github.com/OWNER/REPO/actions/workflows/ci.yml/badge.svg) -->

## Highlights

- **Multi-tenant by design** — every tenant-scoped table is protected by PostgreSQL **Row-Level Security**; the app sets a transaction-local tenant context, so isolation can't be forgotten in application code.
- **Asynchronous ingest pipeline** — uploads go straight to blob storage via pre-signed URLs, then a worker runs scan → metadata → thumbnails → AI tagging → search-indexing off a message queue, with per-step error isolation and idempotent retries.
- **Real-world security** — JWT access + rotating refresh tokens (reuse detection), RBAC with a permission catalog, malware scanning (Defender for Storage), least-privilege DB role, and signed time-limited asset URLs.
- **Full-text search & AI** — Postgres `tsvector` search with facets; Azure Vision auto-tagging (with a deterministic mock for local dev/tests).
- **Approval workflows, collections, comments, public share links & a public portal.**
- **Infrastructure as code** — Terraform modules for Container Apps, Postgres Flexible Server, Blob, Service Bus, Key Vault, ACR, and App Insights, wired to GitHub Actions CI/CD.
- **Accessibility & i18n** — WCAG 2.2 AA patterns (focus management, keyboard nav) and EN/FR localisation.

## Screenshots

> _Add screenshots/a short GIF here — asset browser, asset detail, workflow review, analytics. (Run the stack locally per [Getting started](#getting-started) to capture them.)_

<!-- ![Asset browser](docs/screenshots/assets.png) -->

## Architecture

```mermaid
flowchart LR
    User([User / Browser])
    subgraph Edge["Azure Container Apps"]
        Web["Next.js web<br/>(SSR + React 19)"]
        API["Go API<br/>(stdlib router, pgx)"]
        Worker["Go worker<br/>(ingest pipeline)"]
    end
    subgraph Data["Managed data services"]
        PG[("PostgreSQL 16<br/>Row-Level Security")]
        Blob[("Blob Storage<br/>(SAS uploads)")]
        Bus["Service Bus<br/>(topics)"]
    end
    Vision["Azure AI Vision"]
    Defender["Defender for Storage<br/>→ Event Grid"]

    User --> Web --> API
    User -- "PUT (pre-signed URL)" --> Blob
    API --> PG
    API -- "publish asset.uploaded" --> Bus
    Bus --> Worker
    Worker --> PG
    Worker --> Blob
    Worker --> Vision
    Defender -- "scan verdict" --> Bus
```

The client requests a pre-signed URL, uploads directly to blob storage, then confirms; the API records the asset and publishes an event. The worker consumes it and processes the asset asynchronously. Malware verdicts arrive out-of-band from Defender via Event Grid and quarantine bad files.

## What this project demonstrates

- Designing **secure multi-tenancy** at the data layer (RLS) rather than trusting application filters.
- Building a **decoupled, event-driven backend** (API + queue + worker) with idempotency and graceful failure.
- **End-to-end ownership**: schema + migrations, domain/service/handler layering, a typed React data layer, and the Terraform/CI to ship it.
- Pragmatic trade-offs documented in code and in the [Go-Live Runbook](docs/GO_LIVE_RUNBOOK.md).

> **Status:** feature-complete across backend, frontend, and infra. Frontend is verified (type-check, lint, unit tests, production build); the Go API compiles and passes `go vet` + `golangci-lint` + its non-DB unit tests. Database-backed integration tests and a live Azure deploy are the remaining steps — see the runbook.

## Tech stack

| Layer | Technology |
|---|---|
| API | Go 1.25, `net/http` (stdlib router), `pgx/v5` |
| Frontend | Next.js 16, React 19, TypeScript, Tailwind CSS v4 |
| UI components | shadcn/ui (hand-rolled on `@base-ui`) |
| State | Zustand (client), TanStack Query (server) |
| Database | PostgreSQL 16 (Row-Level Security) |
| Blob storage | Azure Blob Storage (Azurite locally) |
| Message queue | Azure Service Bus (topics) |
| AI / scanning | Azure AI Vision, Defender for Storage |
| Auth | JWT (HS256) + rotating refresh tokens, RBAC, OIDC SSO |
| Migrations | `golang-migrate` |
| Logging | `zerolog` |
| IaC / CI | Terraform (Azure RM) + GitHub Actions |

## Prerequisites

- **Go 1.25+** — [go.dev/dl](https://go.dev/dl)
- **Node 20+** — [nodejs.org](https://nodejs.org)
- **Docker Desktop** (includes Compose v2) — [docker.com](https://www.docker.com/products/docker-desktop)
- **golang-migrate CLI** (for running migrations) — `go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest`
- **golangci-lint** (for Go linting) — [golangci-lint.run/usage/install](https://golangci-lint.run/usage/install)

> **Windows users:** The `Makefile` targets use Unix syntax. Run them via Git Bash, WSL, or install GNU Make via Chocolatey (`choco install make`).

## Getting started

### 1. Clone and configure environment

```bash
git clone <repo-url>
cd beaverdam
cp .env.example .env
# Edit .env if needed — defaults work out of the box for local dev
```

### 2. Start infrastructure dependencies

```bash
make dev-deps
# Starts: PostgreSQL 16 on :5432, Azurite on :10000-10002
```

Wait for the postgres healthcheck to pass:

```bash
docker compose ps   # STATUS should show "healthy" for postgres
```

### 3. Run database migrations

```bash
make migrate-up
```

### 4. Start the API

```bash
make api
# Go API runs on http://localhost:8080
# Health check: curl http://localhost:8080/healthz
```

### 5. Start the frontend

In a separate terminal:

```bash
make web
# Next.js dev server on http://localhost:3000
```

---

## Common commands

| Command | Description |
|---|---|
| `make dev-deps` | Start Postgres + Azurite via Docker Compose |
| `make dev-deps-down` | Stop and remove containers |
| `make api` | Run Go API server (hot-reloadable via `air`) |
| `make worker` | Run Go background worker |
| `make web` | Run Next.js dev server |
| `make migrate-up` | Apply pending SQL migrations |
| `make migrate-down` | Roll back the last migration |
| `make seed` | Seed the database with test data |
| `make test` | Run all Go tests |
| `make lint` | Run golangci-lint + ESLint |

## Project structure

```
beaverdam/
├── api/                    Go backend
│   ├── cmd/api/            API server entrypoint
│   ├── cmd/worker/         Background worker entrypoint
│   ├── internal/
│   │   ├── domain/         Core types — no external dependencies
│   │   ├── handler/        HTTP handlers (thin layer)
│   │   ├── service/        Business logic
│   │   ├── repository/     Database access (interfaces + pgx implementations)
│   │   ├── middleware/      Auth, RBAC, tenant resolution, logging
│   │   ├── storage/        Blob storage (Azure Blob)
│   │   ├── search/         Search (interface + implementations)
│   │   ├── queue/          Message queue (Azure Service Bus)
│   │   ├── ai/             AI services (Azure AI)
│   │   └── config/         Environment-based configuration
│   └── migrations/         SQL migration files
├── web/                    Next.js 15 frontend
│   └── src/
│       ├── app/
│       │   ├── (auth)/     Login / register / forgot-password
│       │   ├── (internal)/ Staff-facing authenticated pages
│       │   └── (portal)/   Public / external-user pages
│       ├── components/
│       │   ├── ui/         shadcn/ui primitives
│       │   ├── assets/     Asset-specific components
│       │   ├── layout/     Shell, sidebar, nav
│       │   └── shared/     Reusable pieces
│       ├── lib/            API client, auth store, utilities
│       ├── hooks/          Custom React hooks
│       └── types/          TypeScript types (mirrors Go domain)
└── infra/                  Terraform IaC
    ├── modules/
    └── environments/
        ├── dev/
        └── prod/
```

## Multi-tenancy

Every request carries a tenant context resolved from the JWT `tenant_id` claim. All repository queries are scoped by `tenant_id`. Tenant isolation is enforced at the middleware layer before any business logic runs.

### PostgreSQL Row-Level Security

All tenant-scoped tables have RLS enabled with `FORCE ROW LEVEL SECURITY`. The application must call `set_config('app.current_tenant_id', '<uuid>', true)` (transaction-local) before any query on these tables. `repository.DB.WithTenant` does this automatically.

**Tables with RLS:** `roles`, `tenant_memberships`, `assets`, `asset_versions`, `asset_thumbnails`, `collections`, `collection_assets`, `tags`, `asset_tags`, `comments`, `workflow_definitions`, `workflow_instances`, `workflow_actions`, `share_links`, `audit_log`.

**Tables without RLS** (global): `tenants`, `users`, `permissions`, `role_permissions`, `refresh_tokens`.

### Verifying RLS manually with psql

```sql
-- Connect as the app user (NOT the superuser)
psql "postgres://beaverdam:beaverdam@localhost:5432/beaverdam_dev"

-- Without tenant context: should return 0 rows
SELECT count(*) FROM assets;            -- returns 0

-- With correct tenant context: rows are visible
SELECT set_config('app.current_tenant_id',
    (SELECT id::text FROM tenants WHERE slug = 'demo'), true);
SELECT count(*) FROM assets;            -- returns assets for demo tenant

-- Cross-tenant isolation: set a fake tenant ID
SELECT set_config('app.current_tenant_id', gen_random_uuid()::text, true);
SELECT count(*) FROM assets;            -- returns 0 (not your tenant)

-- Note: the beaverdam user created by Docker is a superuser and bypasses RLS.
-- To test enforcement, create a non-superuser role:
CREATE ROLE app_user LOGIN PASSWORD 'test' NOINHERIT;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_user;
-- Then connect as app_user and repeat the test above.
```

## Database schema

12 migrations in `api/migrations/`, numbered `000001`–`000012`:

| # | Migration | Key tables |
|---|---|---|
| 001 | tenants | `tenants`, `trigger_set_updated_at()` |
| 002 | users | `users` |
| 003 | roles & permissions | `roles`, `permissions`, `role_permissions`, `tenant_memberships` |
| 004 | assets | `assets`, `asset_versions`, `asset_thumbnails` |
| 005 | collections | `collections`, `collection_assets` |
| 006 | tags | `tags`, `asset_tags` |
| 007 | comments | `comments` |
| 008 | workflows | `workflow_definitions`, `workflow_instances`, `workflow_actions` |
| 009 | share links | `share_links` |
| 010 | audit log | `audit_log` |
| 011 | refresh tokens | `refresh_tokens` |
| 012 | RLS | Policies on all tenant-scoped tables |

### Seed data (`make seed`)

| Resource | Value |
|---|---|
| Tenant | Demo Organization (`slug: demo`) |
| Admin user | `admin@demo.com` / `password123` |
| System roles | `owner`, `admin`, `editor`, `viewer`, `external_viewer` |
| Permissions | 15 codes across 5 categories |
| Sample tags | 6 tags (content-type, placement, status) |
| Collection | "Brand Assets" |

## Background worker

The worker (`cmd/worker`) subscribes to queue topics and runs the asset pipeline.

```bash
make worker          # runs the worker; health at http://localhost:8081/healthz
```

### Pipeline (topic `asset.uploaded`)

1. **Virus scan** — `AllowAll` locally; Microsoft Defender for Storage (via Event Grid) in production. A malicious verdict sets status `quarantined` and stops the pipeline.
2. **Metadata extraction** — image dimensions + EXIF into `assets.metadata`.
3. **Thumbnails** — `small` (150×150 crop), `medium` (600w), `large` (1200w), uploaded to blob storage with upserted `asset_thumbnails` rows.
4. **AI tagging** — Azure AI Vision (or the deterministic mock); writes `assets.ai_tags` and `asset_tags` rows with `source='ai'`. Skipped if the tenant sets `{"ai_tagging": false}`.
5. **Search indexing** — refreshes the FTS index (no-op for the Postgres generated column).
6. **Finalize** — status `clean`.

Steps are idempotent (thumbnails upsert by preset; AI links use `ON CONFLICT DO NOTHING`). A failed content step (e.g. AI) is recorded under `metadata.processing_errors` and does not block the others; only infrastructure failures return an error to the queue, which retries up to 3 times before dead-lettering. Other topics: `asset.transcode` (image conversion via the imaging processor) and `workflow.step_completed` (acknowledged; full logic in Phase 6).

### Image processing backend

| Build | Processor | Thumbnail format | Native deps |
|---|---|---|---|
| default | pure-Go (`image/draw`) | PNG | none |
| `-tags vips` | govips / libvips | WebP/AVIF | libvips + `go get github.com/davidbyttow/govips/v2@v2.15.0` |

```bash
# Production build with real WebP thumbnails:
cd api && go get github.com/davidbyttow/govips/v2@v2.15.0
go build -tags vips ./cmd/worker
```

### Queue backends

- **Memory** (default when no Service Bus connection string) — in-process only; fine for tests and a single combined process, but **does not deliver across separate API and worker processes**.
- **Azure Service Bus** (`AZURE_SERVICE_BUS_CONNECTION_STRING`) — one topic per queue topic, one subscription (`SERVICE_BUS_SUBSCRIPTION`); native dead-lettering after `MaxDeliveryCount`.

## Approval workflows

Configurable, multi-step approval pipelines stored as JSONB step definitions:

```jsonc
{ "steps": [
  { "name": "Manager Review", "type": "approval", "assignee_role": "admin",  "required_approvals": 1, "auto_advance": true },
  { "name": "Legal Review",   "type": "approval", "assignee_users": ["<uuid>"], "required_approvals": 1 },
  { "name": "Final Sign-off", "type": "approval", "assignee_role": "owner",  "required_approvals": 1 }
]}
```

- `POST /api/v1/workflows/definitions` (`workflow:manage`) — create a definition
- `POST /api/v1/assets/{id}/workflows` (`workflow:create`) — start an instance; notifies the first step's assignees
- `POST /api/v1/workflows/{instance_id}/action` (`workflow:approve`) — `approve` / `reject` / `comment`; eligibility is by role **or** explicit user list; a step advances once its `required_approvals` are met; the last approval sets `approved`, any reject sets `rejected`
- `GET /api/v1/workflows/inbox` (`workflow:view`) — instances awaiting the caller's approval
- `GET /api/v1/workflows/{instance_id}` (`workflow:view`) — definition + action timeline

Notifications are written to a `notifications` table (email delivery is future): `GET /api/v1/notifications` (with `unread_count` in `meta`), `PUT /api/v1/notifications/{id}/read`, `PUT /api/v1/notifications/read-all`.

## Share links

Tenant members create tokenized public links to assets or collections:

- `POST /api/v1/share-links` (`share_link:create`) — body: `asset_id` *or* `collection_id`, `permissions` (`["view"]` / `["view","download"]`), optional `password`, `expires_at`, `max_downloads`. Returns `{token}` and the URL `{APP_BASE_URL}/s/{token}`. The token is 32 random bytes (base64url); passwords are bcrypt-hashed.
- `GET /api/v1/share-links` / `DELETE /api/v1/share-links/{id}` (`share_link:manage`)

Public, unauthenticated access:

- `GET /s/{token}` — link metadata; returns `401 PASSWORD_REQUIRED` for password-protected links
- `POST /s/{token}/verify` — `{ password }` pre-check
- `GET /s/{token}/assets` — shared asset(s) with a view URL always and a **download** SAS URL only when the link grants `download`; password is passed via the `X-Share-Password` header. Downloads increment `download_count` (enforcing `max_downloads`) and write an audit-log entry with the client IP.

Under FORCE row-level security the public token lookup is permitted by a dedicated `public_share_access` policy keyed on a transaction-local `app.share_token` (see [migration 000018](api/migrations/000018_share_public_policy.up.sql)); once the link's tenant is known the service sets the normal tenant context for asset reads and the `download_count` update.

## Environment variables

See [.env.example](.env.example) for the full list with descriptions.

## Deployment (Azure)

Production runs on **Azure Container Apps** with PostgreSQL Flexible Server, Blob
Storage, Service Bus, Key Vault, ACR, and Application Insights — all provisioned
by Terraform ([infra/](infra/)) and shipped by GitHub Actions
([.github/workflows/](.github/workflows/)).

> **Going live?** Follow the [Go-Live Runbook](docs/GO_LIVE_RUNBOOK.md) for the
> security/operational steps: ACS email, Defender malware scanning, the
> non-superuser DB role, blob CORS, monitoring alerts, and backup/restore.

### Architecture

```
                       Azure Container Apps Environment (VNet-injected)
  Internet ──► web (Next.js)  ──►  api (Go)  ──►  PostgreSQL Flexible (private)
                                     │   └────►  Blob Storage      (private endpoint)
                                     └────────►  Service Bus topics(private endpoint)
                                                    │
                                     worker (Go) ◄──┘  (KEDA scales on backlog)
  Secrets: Key Vault (referenced by Container Apps via a user-assigned identity)
```

| Component | Azure resource | Module |
|---|---|---|
| API / Worker / Web | Container Apps | `compute` |
| Database | PostgreSQL Flexible Server | `database` |
| Asset blobs | Storage Account (StorageV2) | `storage` |
| Async events | Service Bus (topics + subscriptions) | `messaging` |
| Images | Container Registry | `registry` |
| Secrets | Key Vault | `keyvault` |
| AI tagging | Azure AI Vision | `ai` |
| Telemetry | App Insights + Log Analytics | `monitoring` |
| Network | VNet, subnets, private DNS/endpoints | `networking` |

> **Note on Service Bus:** the worker uses **topics + subscriptions** (not queues),
> which require the **Standard** SKU — Basic has no topics. For a cheap dev setup,
> leave `AZURE_SERVICE_BUS_CONNECTION_STRING` empty so the app uses its in-process
> queue instead.
>
> **Note on the worker image:** the worker needs **libvips + ffmpeg** and is built
> with `-tags vips`, so it uses [`api/Dockerfile.worker`](api/Dockerfile.worker)
> (Ubuntu base) while the API uses the tiny distroless
> [`api/Dockerfile.api`](api/Dockerfile.api).

### Prerequisites

- An Azure subscription and the **Azure CLI** (`az`) logged in as an Owner.
- **Terraform** ≥ 1.7.
- A GitHub repository with **Actions enabled**.

### 1. Bootstrap Terraform state storage (one-time)

```bash
az group create -n beaverdam-tfstate-rg -l eastus
az storage account create -n beaverdamtfstate -g beaverdam-tfstate-rg \
  -l eastus --sku Standard_LRS --kind StorageV2
az storage container create -n tfstate --account-name beaverdamtfstate
```

### 2. Create a deploy identity with GitHub OIDC (no stored credentials)

```bash
# App registration + service principal
appId=$(az ad app create --display-name beaverdam-github --query appId -o tsv)
az ad sp create --id "$appId"
az role assignment create --assignee "$appId" --role Owner \
  --scope /subscriptions/<SUBSCRIPTION_ID>

# Federated credentials so GitHub Actions can log in without a secret
az ad app federated-credential create --id "$appId" --parameters '{
  "name":"gh-main","issuer":"https://token.actions.githubusercontent.com",
  "subject":"repo:<ORG>/<REPO>:ref:refs/heads/main","audiences":["api://AzureADTokenExchange"]}'
az ad app federated-credential create --id "$appId" --parameters '{
  "name":"gh-env-prod","issuer":"https://token.actions.githubusercontent.com",
  "subject":"repo:<ORG>/<REPO>:environment:prod","audiences":["api://AzureADTokenExchange"]}'
```

### 3. Configure GitHub secrets

| Secret | Purpose |
|---|---|
| `AZURE_CLIENT_ID` | the app registration's appId (OIDC login) |
| `AZURE_TENANT_ID` / `AZURE_SUBSCRIPTION_ID` | Azure tenant / subscription |
| `TFSTATE_RG` / `TFSTATE_SA` / `TFSTATE_CONTAINER` | Terraform state backend |
| `DB_ADMIN_PASSWORD` | PostgreSQL admin password (→ `TF_VAR_db_admin_password`) |
| `JWT_SECRET` | JWT signing secret (→ `TF_VAR_jwt_secret`) |
| `ACR_NAME` / `ACR_LOGIN_SERVER` | registry for the CI push step |
| `NEXT_PUBLIC_API_URL` | API URL baked into the web image at build time |

### 4. First deploy

Push to `main`. **CI** (`ci.yml`) lints + tests both apps, then builds and pushes
the API, Worker, Web, and Migrator images to ACR tagged with the git SHA.
**Deploy Dev** (`deploy-dev.yml`) then runs `terraform apply` for
[`infra/environments/dev`](infra/environments/dev), runs migrations as a one-time
Container Apps Job, and smoke-tests `GET /healthz`.

For **production**, run the **Deploy Prod** workflow manually (`workflow_dispatch`)
with the image tag to promote; the `prod` GitHub Environment's required reviewers
gate the apply.

To run Terraform locally instead:

```bash
cd infra/environments/dev
cp backend.hcl.example backend.hcl   # edit values
terraform init -backend-config=backend.hcl
export TF_VAR_subscription_id=<SUBSCRIPTION_ID>
export TF_VAR_db_admin_password=...   TF_VAR_jwt_secret=...
terraform apply
```

### Running migrations manually

Migrations normally run in the deploy workflow. To run them by hand against a
deployed (private) database, start the migrator job inside the Container Apps
environment:

```bash
az containerapp job start -g beaverdam-dev-rg -n beaverdam-dev-migrate
# logs:
az containerapp job execution list -g beaverdam-dev-rg -n beaverdam-dev-migrate -o table
```

Locally (against the docker-compose database): `make migrate-up`.

### Accessing logs

```bash
# Live container logs
az containerapp logs show -g beaverdam-dev-rg -n beaverdam-dev-api --follow
az containerapp logs show -g beaverdam-dev-rg -n beaverdam-dev-worker --follow

# Structured queries across all apps (Log Analytics / KQL)
az monitor log-analytics query -w <workspace-id> \
  --analytics-query "ContainerAppConsoleLogs_CL | where ContainerAppName_s == 'beaverdam-dev-api' | order by TimeGenerated desc | take 100"
```

Application Insights (`*-appi`) collects request traces and metrics for dashboards
and alerts.

### Deployment env-var reference (injected into Container Apps)

| Variable | Source | Apps |
|---|---|---|
| `DATABASE_URL` | Key Vault `db-connection-string` | api, worker |
| `JWT_SECRET` | Key Vault `jwt-secret` | api, worker |
| `AZURE_STORAGE_ACCOUNT` | storage module output | api, worker |
| `AZURE_STORAGE_KEY` | Key Vault `storage-account-key` | api, worker |
| `AZURE_STORAGE_CONTAINER` / `AZURE_STORAGE_EMULATOR=false` | static | api, worker |
| `AZURE_SERVICE_BUS_CONNECTION_STRING` | Key Vault `servicebus-connection-string` | api, worker |
| `SERVICE_BUS_SUBSCRIPTION=worker` | static | api, worker |
| `AZURE_VISION_ENDPOINT` / `AZURE_VISION_KEY` | ai module / Key Vault `ai-services-key` | worker (prod) |
| `AI_USE_MOCK` | `true` dev / `false` prod | worker |
| `APP_BASE_URL` | web Container App URL | api |
| `PORT=8080` / `WORKER_HEALTH_PORT=8081` / web `PORT=3000` | static | per app |
