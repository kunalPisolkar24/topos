DBMATE_VERSION := v2.39.0
DBMATE_BIN := .bin/dbmate
SQLC_VERSION := v1.31.1
SQLC_BIN := $(if $(wildcard .bin/sqlc),.bin/sqlc,$(shell command -v sqlc 2>/dev/null))
MIGRATIONS_PATH := database/migrations
POSTGRES_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/postgres/.env),../../iac/infra/docker/postgres/.env,../../iac/infra/docker/postgres/.env.example)
POSTGRES_COMPOSE := docker compose --env-file $(POSTGRES_ENV_FILE) -f ../../iac/infra/docker/postgres/compose.yml
POSTGRES_USER_FILE := $(shell sed -n 's/^POSTGRES_USER=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_PASSWORD_FILE := $(shell sed -n 's/^POSTGRES_PASSWORD=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_SUPERUSER := $(or $(POSTGRES_USER),$(POSTGRES_USER_FILE),users)
POSTGRES_SUPERPASSWORD := $(or $(POSTGRES_PASSWORD),$(POSTGRES_PASSWORD_FILE),local-dev-password-16-chars)
AI_POSTGRES_USER := ai
AI_POSTGRES_DB := ai_db

.PHONY: help-db dbmate-install dbmate-check sqlc-install sqlc-generate sqlc-check migrate-up migrate-down migrate-status migrate-create migrate-up-image db-up db-down

help-db:
	@echo "Postgres commands (mk/db.mk):"
	@echo "  dbmate-install    download the pinned dbmate CLI ($(DBMATE_VERSION)) into .bin/"
	@echo "  sqlc-install      download the pinned sqlc CLI ($(SQLC_VERSION)) into .bin/"
	@echo "  sqlc-generate     regenerate app/platform/postgres/adapters/sqlc from database/"
	@echo "  sqlc-check        regenerate and fail if the committed output drifts"
	@echo "  migrate-up        apply all pending migrations (DATABASE_URL_MIGRATE, direct endpoint)"
	@echo "  migrate-down      roll back the most recent migration"
	@echo "  migrate-status    list applied and pending migrations"
	@echo "  migrate-create    create a migration file: make migrate-create name=add_x"
	@echo "  migrate-up-image  apply migrations with the built image's dbmate (local postgres)"
	@echo "  db-up             start the shared local postgres and ensure the ai_db database and ai role"
	@echo "  db-down           shared postgres compose down (volume and data stay)"
	@echo ""

dbmate-install:
	@mkdir -p .bin
	@os=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
	arch=$$(uname -m); \
	case $$os in darwin) os=macos ;; esac; \
	case $$arch in x86_64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; esac; \
	curl -fsSL -o $(DBMATE_BIN) https://github.com/amacneil/dbmate/releases/download/$(DBMATE_VERSION)/dbmate-$$os-$$arch \
		&& chmod +x $(DBMATE_BIN) && echo "dbmate $(DBMATE_VERSION) installed to $(DBMATE_BIN)"

dbmate-check:
	@test -x $(DBMATE_BIN) || (echo "dbmate CLI not installed; run make dbmate-install" && exit 1)

sqlc-install:
	@mkdir -p .bin
	@os=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
	arch=$$(uname -m); \
	case $$os in darwin) os=darwin ;; esac; \
	case $$arch in x86_64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; esac; \
	curl -fsSL https://github.com/sqlc-dev/sqlc/releases/download/$(SQLC_VERSION)/sqlc_$(SQLC_VERSION:v%=%)_$${os}_$${arch}.tar.gz \
		| tar xz -C .bin sqlc && chmod +x .bin/sqlc && echo "sqlc $(SQLC_VERSION) installed to .bin/sqlc"

sqlc-generate:
	@test -n "$(SQLC_BIN)" && test -x "$(SQLC_BIN)" || (echo "sqlc CLI not found; run make sqlc-install" && exit 1)
	$(SQLC_BIN) generate -f database/sqlc.yaml

sqlc-check:
	@test -n "$(SQLC_BIN)" && test -x "$(SQLC_BIN)" || (echo "sqlc CLI not found; run make sqlc-install" && exit 1)
	@tmp=$$(mktemp -d); \
	cp -r app/platform/postgres/adapters/sqlc $$tmp/expected; \
	$(SQLC_BIN) generate -f database/sqlc.yaml; \
	diff -r $$tmp/expected app/platform/postgres/adapters/sqlc; status=$$?; \
	rm -rf $$tmp; \
	if [ $$status -ne 0 ]; then echo "generated sqlc output is stale; run make sqlc-generate"; exit 1; fi

migrate-up: dbmate-check
	@set -a; . infra/environments/.env; set +a; \
	$(DBMATE_BIN) --migrations-dir $(MIGRATIONS_PATH) --no-dump-schema --migration-lock \
		--url "$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}" up

migrate-down: dbmate-check
	@set -a; . infra/environments/.env; set +a; \
	$(DBMATE_BIN) --migrations-dir $(MIGRATIONS_PATH) --no-dump-schema --migration-lock \
		--url "$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}" down

migrate-status: dbmate-check
	@set -a; . infra/environments/.env; set +a; \
	$(DBMATE_BIN) --migrations-dir $(MIGRATIONS_PATH) \
		--url "$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}" status

migrate-create: dbmate-check
	@test -n "$(name)" || (echo "usage: make migrate-create name=<name>" && exit 1)
	$(DBMATE_BIN) --migrations-dir $(MIGRATIONS_PATH) new $(name)

migrate-up-image: build
	@set -a; . infra/environments/.env; set +a; \
	DATABASE_URL_MIGRATE="$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}"; export DATABASE_URL_MIGRATE; \
	docker run --rm --network host -e DATABASE_URL="$$DATABASE_URL_MIGRATE" $(PROJECT) \
		/app/dbmate --migrations-dir /migrations --no-dump-schema --migration-lock \
			--url "$$DATABASE_URL_MIGRATE" up

db-up:
	@if $(POSTGRES_COMPOSE) ps --services 2>/dev/null | grep -qx postgres; then \
		echo "postgres already running — left as-is"; \
	else \
		$(POSTGRES_COMPOSE) up -d --wait && echo "postgres up"; \
	fi
	@$(POSTGRES_COMPOSE) exec -T postgres psql -U "$(POSTGRES_SUPERUSER)" -d postgres -tAc \
		"SELECT 1 FROM pg_database WHERE datname = '$(AI_POSTGRES_DB)'" | grep -q 1 \
		|| $(POSTGRES_COMPOSE) exec -T postgres createdb -U "$(POSTGRES_SUPERUSER)" "$(AI_POSTGRES_DB)"
	@$(POSTGRES_COMPOSE) exec -T postgres psql -U "$(POSTGRES_SUPERUSER)" -d postgres -c \
		'ALTER DATABASE $(AI_POSTGRES_DB) OWNER TO $(AI_POSTGRES_USER);'
	@$(POSTGRES_COMPOSE) exec -T postgres psql -U "$(POSTGRES_SUPERUSER)" -d postgres -c \
		'DO $$$$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '\''$(AI_POSTGRES_USER)'\'') THEN CREATE ROLE $(AI_POSTGRES_USER) LOGIN PASSWORD '\''$(POSTGRES_SUPERPASSWORD)'\''; END IF; END $$$$;'
	@echo ""
	@echo "  db      $(AI_POSTGRES_DB) (ensured)"
	@echo "  user    $(AI_POSTGRES_USER) (ensured)"
	@echo "  next    DATABASE_URL=postgresql://$(AI_POSTGRES_USER):<password>@localhost:5432/$(AI_POSTGRES_DB)?sslmode=disable in infra/environments/.env"

db-down:
	$(POSTGRES_COMPOSE) down --remove-orphans
