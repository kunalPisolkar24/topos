DBMATE_VERSION := v2.39.0
DBMATE_BIN := .bin/dbmate
MIGRATIONS_PATH := database/migrations
DBMATE_ARGS := --migrations-dir $(MIGRATIONS_PATH) --url "$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}"

.PHONY: dbmate-install dbmate-check migrate-up migrate-down migrate-status migrate-create help-migrate

help-migrate:
	@echo "Migration commands (mk/migrate.mk):"
	@echo "  dbmate-install  download the pinned dbmate CLI ($(DBMATE_VERSION)) into .bin/"
	@echo "  dbmate-check    verify the pinned dbmate CLI is installed (prerequisite of the migrate targets below)"
	@echo "  migrate-up      apply all pending migrations (DATABASE_URL_MIGRATE, direct endpoint)"
	@echo "  migrate-down    roll back the most recent migration"
	@echo "  migrate-status  list applied and pending migrations"
	@echo "  migrate-create  create a migration file: make migrate-create name=add_x"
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

migrate-up: dbmate-check
	@set -a; . infra/environments/.env; set +a; \
	$(DBMATE_BIN) $(DBMATE_ARGS) --no-dump-schema --migration-lock up

migrate-down: dbmate-check
	@set -a; . infra/environments/.env; set +a; \
	$(DBMATE_BIN) $(DBMATE_ARGS) --no-dump-schema --migration-lock down

migrate-status: dbmate-check
	@set -a; . infra/environments/.env; set +a; \
	$(DBMATE_BIN) $(DBMATE_ARGS) status

migrate-create: dbmate-check
	@test -n "$(name)" || (echo "usage: make migrate-create name=<name>" && exit 1)
	$(DBMATE_BIN) --migrations-dir $(MIGRATIONS_PATH) new $(name)
