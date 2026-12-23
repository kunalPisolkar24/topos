POSTGRES_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/postgres/.env),../../iac/infra/docker/postgres/.env,../../iac/infra/docker/postgres/.env.example)
POSTGRES_COMPOSE := docker compose --env-file $(POSTGRES_ENV_FILE) -f ../../iac/infra/docker/postgres/compose.yml
POSTGRES_PORT_FILE := $(shell sed -n 's/^POSTGRES_PORT=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_USER_FILE := $(shell sed -n 's/^POSTGRES_USER=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_DB_FILE := $(shell sed -n 's/^POSTGRES_DB=//p' $(POSTGRES_ENV_FILE) 2>/dev/null)
POSTGRES_DSN := postgresql://$(or $(POSTGRES_USER),$(POSTGRES_USER_FILE),users):<password>@localhost:$(or $(POSTGRES_PORT),$(POSTGRES_PORT_FILE),5432)/$(or $(POSTGRES_DB),$(POSTGRES_DB_FILE),users_db)?sslmode=disable
REDIS_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/redis/.env),../../iac/infra/docker/redis/.env,../../iac/infra/docker/redis/.env.example)
REDIS_COMPOSE := docker compose --env-file $(REDIS_ENV_FILE) -f ../../iac/infra/docker/redis/compose.yml
REDIS_PORT_FILE := $(shell sed -n 's/^REDIS_PORT=//p' $(REDIS_ENV_FILE) 2>/dev/null)

ENV_FILE := $(if $(wildcard infra/environments/.env),infra/environments/.env,infra/environments/.env.example)
COMPOSE := docker compose --env-file $(ENV_FILE) -f infra/compose/compose.yml
PROJECT := detectai-users

.PHONY: build migrate-up-image up down logs ps db-up db-down cache-up cache-down clean help-docker

help-docker:
	@echo "Docker commands (mk/docker.mk):"
	@echo "  build      build the Docker image ($(PROJECT))"
	@echo "  migrate-up-image  apply migrations with the built image's migrate binary (local postgres)"
	@echo "  up         db-up + cache-up + migrate-up, then compose up --build -d"
	@echo "  down       compose down; the datastores keep running under their own verbs"
	@echo "  logs       compose logs -f (users)"
	@echo "  ps         compose ps"
	@echo "  db-up      start the local postgres (a running one is left untouched; port lives in iac/infra/docker/postgres/.env)"
	@echo "  db-down    postgres compose down (the volume and its data stay)"
	@echo "  cache-up   start the local redis (a running one is left untouched; port lives in iac/infra/docker/redis/.env)"
	@echo "  cache-down redis compose down (the cache is ephemeral — its contents go with it)"
	@echo "  clean      down + db-down + cache-down + drop the postgres volume (the data goes with it)"
	@echo ""

build:
	docker build -t $(PROJECT) .

migrate-up-image: build
	@set -a; . infra/environments/.env; set +a; \
	DATABASE_URL_MIGRATE="$${DATABASE_URL_MIGRATE:-$$DATABASE_URL}"; export DATABASE_URL_MIGRATE; \
	docker run --rm --network host -e DATABASE_URL="$$DATABASE_URL_MIGRATE" $(PROJECT) \
		/app/migrate -path /migrations -database "$$DATABASE_URL_MIGRATE" up

up: db-up cache-up migrate-up
	$(COMPOSE) up --build -d
	$(COMPOSE) ps

down:
	$(COMPOSE) down --remove-orphans

logs:
	$(COMPOSE) logs -f users

ps:
	$(COMPOSE) ps

db-up:
	@if $(POSTGRES_COMPOSE) ps --services 2>/dev/null | grep -qx postgres; then \
		echo "postgres already running — left as-is"; \
	else \
		$(POSTGRES_COMPOSE) up -d --wait && echo "postgres up"; \
	fi
	@echo ""
	@echo "  addr    localhost:$(or $(POSTGRES_PORT),$(POSTGRES_PORT_FILE),5432)"
	@echo "  db      $(or $(POSTGRES_DB),$(POSTGRES_DB_FILE),users_db)"
	@echo "  user    $(or $(POSTGRES_USER),$(POSTGRES_USER_FILE),users)"
	@echo "  next    DATABASE_URL=$(POSTGRES_DSN) in infra/environments/.env"

db-down:
	$(POSTGRES_COMPOSE) down --remove-orphans

cache-up:
	@if $(REDIS_COMPOSE) ps --services 2>/dev/null | grep -qx redis; then \
		echo "redis already running — left as-is"; \
	else \
		$(REDIS_COMPOSE) up -d --wait && echo "redis up"; \
	fi
	@echo ""
	@echo "  addr    localhost:$(or $(REDIS_PORT),$(REDIS_PORT_FILE),6379)"
	@echo "  next    REDIS_ENDPOINT=redis://localhost:$(or $(REDIS_PORT),$(REDIS_PORT_FILE),6379) in infra/environments/.env"

cache-down:
	$(REDIS_COMPOSE) down --remove-orphans

clean:
	$(COMPOSE) down --remove-orphans --volumes
	$(POSTGRES_COMPOSE) down --remove-orphans --volumes
	$(REDIS_COMPOSE) down --remove-orphans --volumes
