.PHONY: docker-up docker-down docker-build help-docker

help-docker:
	@echo "Docker commands (mk/docker.mk):"
	@echo "  docker-build  build the dev container image"
	@echo "  docker-up     start the dev scheduler container"
	@echo "  docker-down   stop the dev scheduler container"
	@echo ""

docker-build:
	docker compose -f infra/compose/compose.yml build

docker-up:
	docker compose -f infra/compose/compose.yml up -d --wait

docker-down:
	docker compose -f infra/compose/compose.yml down --remove-orphans
