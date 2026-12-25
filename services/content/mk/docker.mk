MONGO_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/mongo/.env),../../iac/infra/docker/mongo/.env,../../iac/infra/docker/mongo/.env.example)
MONGO_COMPOSE := docker compose --env-file $(MONGO_ENV_FILE) -f ../../iac/infra/docker/mongo/compose.yml
MONGO_PORT_FILE := $(shell sed -n 's/^MONGO_PORT=//p' $(MONGO_ENV_FILE) 2>/dev/null)
REDIS_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/redis/.env),../../iac/infra/docker/redis/.env,../../iac/infra/docker/redis/.env.example)
REDIS_COMPOSE := docker compose --env-file $(REDIS_ENV_FILE) -f ../../iac/infra/docker/redis/compose.yml
REDIS_PORT_FILE := $(shell sed -n 's/^REDIS_PORT=//p' $(REDIS_ENV_FILE) 2>/dev/null)

ENV_FILE := $(if $(wildcard infra/environments/.env),infra/environments/.env,infra/environments/.env.example)
COMPOSE := docker compose --env-file $(ENV_FILE) -f infra/compose/compose.yml
PROJECT := topos-content

.PHONY: build up down stop-all logs ps db-up db-down cache-up cache-down clean help-docker

help-docker:
	@echo "Docker commands (mk/docker.mk):"
	@echo "  build      build the Docker image ($(PROJECT))"
	@echo "  up         db-up + cache-up, then compose up --build -d (the flick rides infra/environments/.env; compose run -e for one-offs)"
	@echo "  down       compose down; the datastores keep running under their own verbs"
	@echo "  stop-all   down + cache-down + db-down (volumes stay; mongo data kept)"
	@echo "  logs       compose logs -f (content)"
	@echo "  ps         compose ps"
	@echo "  db-up      start the local mongo (a running one is left untouched; port lives in iac/infra/docker/mongo/.env)"
	@echo "  db-down    mongo compose down (the volume and its data stay)"
	@echo "  cache-up   start the local redis (a running one is left untouched; port lives in iac/infra/docker/redis/.env)"
	@echo "  cache-down redis compose down (the cache is ephemeral — its contents go with it)"
	@echo "  clean      down + db-down + cache-down, dropping their volumes (the mongo data goes with it)"
	@echo ""

build:
	docker build -t $(PROJECT) .

up: db-up cache-up
	$(COMPOSE) up --build -d
	$(COMPOSE) ps

down:
	$(COMPOSE) down --remove-orphans

stop-all: down cache-down db-down

logs:
	$(COMPOSE) logs -f content

ps:
	$(COMPOSE) ps

db-up:
	@if $(MONGO_COMPOSE) ps --services 2>/dev/null | grep -qx mongo; then \
		echo "mongo already running — left as-is (run 'make db-down && make db-up' once to pick up the replica-set config)"; \
	else \
		$(MONGO_COMPOSE) up -d --wait mongo && $(MONGO_COMPOSE) run --rm mongo-init && echo "mongo up (replica set PRIMARY)"; \
	fi
	@echo ""
	@echo "  uri     mongodb://localhost:$(or $(MONGO_PORT),$(MONGO_PORT_FILE),27017)"
	@echo "  next    MONGO_URI=mongodb://host.docker.internal:$(or $(MONGO_PORT),$(MONGO_PORT_FILE),27017) MONGO_DATABASE=content_db in infra/environments/.env, then make run"

db-down:
	$(MONGO_COMPOSE) down --remove-orphans

cache-up:
	@if $(REDIS_COMPOSE) ps --services 2>/dev/null | grep -qx redis; then \
		echo "redis already running — left as-is"; \
	else \
		$(REDIS_COMPOSE) up -d --wait && echo "redis up"; \
	fi
	@echo ""
	@echo "  addr    localhost:$(or $(REDIS_PORT),$(REDIS_PORT_FILE),6379)"
	@echo "  next    REDIS_ENDPOINT=redis://host.docker.internal:$(or $(REDIS_PORT),$(REDIS_PORT_FILE),6379) in infra/environments/.env, then make run"

cache-down:
	$(REDIS_COMPOSE) down --remove-orphans

clean:
	$(COMPOSE) down --remove-orphans --volumes
	$(MONGO_COMPOSE) down --remove-orphans --volumes
	$(REDIS_COMPOSE) down --remove-orphans --volumes
