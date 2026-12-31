POSTGRES_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/postgres/.env),../../iac/infra/docker/postgres/.env,../../iac/infra/docker/postgres/.env.example)
POSTGRES_COMPOSE := docker compose --env-file $(POSTGRES_ENV_FILE) -f ../../iac/infra/docker/postgres/compose.yml
POSTGRES_USER_FILE := $(shell sed -n 's/^POSTGRES_USER=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_PASSWORD_FILE := $(shell sed -n 's/^POSTGRES_PASSWORD=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_SUPERUSER := $(or $(POSTGRES_USER),$(POSTGRES_USER_FILE),users)
POSTGRES_SUPERPASSWORD := $(or $(POSTGRES_PASSWORD),$(POSTGRES_PASSWORD_FILE),local-dev-password-16-chars)
AI_POSTGRES_USER := ai
AI_POSTGRES_DB := ai_db

ENV_FILE := $(if $(wildcard infra/environments/.env),infra/environments/.env,infra/environments/.env.example)
COMPOSE := docker compose --env-file $(ENV_FILE) -f infra/compose/compose.yml
PROJECT := topos-ai

QDRANT_COMPOSE := docker compose -f ../../iac/infra/docker/qdrant/compose.yml

.PHONY: build migrate-up-image up down logs ps db-up db-down vector-up vector-down help-docker

help-docker:
	@echo "Docker commands (mk/docker.mk):"
	@echo "  build           build the Docker image ($(PROJECT))"
	@echo "  migrate-up-image  apply migrations with the built image's dbmate (local postgres)"
	@echo "  up              db-up + migrate-up, then compose up --build -d (shell PORT=... wins over env file)"
	@echo "  down            compose down"
	@echo "  logs            compose logs -f"
	@echo "  ps              compose ps"
	@echo "  db-up           start the shared local postgres and ensure the ai_db database and ai role"
	@echo "  db-down         shared postgres compose down (the volume and its data stay)"
	@echo "  vector-up       start the shared local qdrant (iac stack) and wait until healthy"
	@echo "  vector-down     shared qdrant compose down (the volume and its data stay)"
	@echo ""

build:
	docker build -t $(PROJECT) .

migrate-up-image: build
	@set -a; . infra/environments/.env; set +a; \
	DATABASE_URL_MIGRATE="$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}"; export DATABASE_URL_MIGRATE; \
	docker run --rm --network host -e DATABASE_URL="$$DATABASE_URL_MIGRATE" $(PROJECT) \
		/app/dbmate --migrations-dir /migrations --no-dump-schema --migration-lock \
			--url "$$DATABASE_URL_MIGRATE" up

up: db-up migrate-up
	mkdir -p .cache/fastembed && chmod 777 .cache/fastembed
	$(COMPOSE) up --build -d
	$(COMPOSE) ps

down:
	$(COMPOSE) down --remove-orphans

logs:
	$(COMPOSE) logs -f ai

ps:
	$(COMPOSE) ps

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

vector-up:
	$(QDRANT_COMPOSE) up -d --wait
	@echo ""
	@echo "  qdrant  http://localhost:6333 (ensured)"

vector-down:
	$(QDRANT_COMPOSE) down --remove-orphans
