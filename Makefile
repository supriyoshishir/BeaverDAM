.PHONY: dev-deps dev-deps-down api worker web \
        migrate-up migrate-down seed test lint

DATABASE_URL ?= postgres://beaverdam:beaverdam@localhost:5432/beaverdam_dev?sslmode=disable
MIGRATION_DIR ?= api/migrations

# ── Dependencies ──────────────────────────────────────────────────────────────

dev-deps:
	docker compose up -d

dev-deps-down:
	docker compose down

# ── Run ───────────────────────────────────────────────────────────────────────

api:
	cd api && go run ./cmd/api

worker:
	cd api && go run ./cmd/worker

web:
	cd web && npm run dev

# ── Database ──────────────────────────────────────────────────────────────────

migrate-up:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" down 1

seed:
	cd api && go run ./cmd/seed
	@echo "Seed complete. Login: admin@demo.com / password123"

# ── Quality ───────────────────────────────────────────────────────────────────

test:
	cd api && go test ./...

lint:
	cd api && golangci-lint run ./...
	cd web && npm run lint
