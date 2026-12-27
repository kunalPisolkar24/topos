ENV_FILE := $(if $(wildcard infra/environments/.env),infra/environments/.env,infra/environments/.env.example)
COMPOSE := docker compose --env-file $(ENV_FILE) -f infra/compose/compose.yml
PROJECT := topos-ai

.PHONY: build up down logs ps help-docker

help-docker:
	@echo "Docker commands (mk/docker.mk):"
	@echo "  build     build the Docker image ($(PROJECT))"
	@echo "  up        compose up --build -d (shell PORT=... wins over env file)"
	@echo "  down      compose down"
	@echo "  logs      compose logs -f"
	@echo "  ps        compose ps"
	@echo ""

build:
	docker build -t $(PROJECT) .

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
