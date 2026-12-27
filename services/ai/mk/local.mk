.PHONY: install lock env clean run help-local

help-local:
	@echo "Local commands (mk/local.mk):"
	@echo "  install   install dependencies (poetry)"
	@echo "  lock      resolve and update poetry.lock"
	@echo "  env       create infra/environments/.env from infra/environments/.env.example if missing"
	@echo "  clean     remove caches and bytecode"
	@echo "  run       run the API locally (uvicorn --reload)"
	@echo ""

install:
	poetry install

lock:
	poetry lock

env:
	@test -f infra/environments/.env || cp infra/environments/.env.example infra/environments/.env
	@echo "infra/environments/.env ready (edit infra/environments/.env to override)"

clean:
	rm -rf .pytest_cache .ruff_cache
	find app tests -type d -name __pycache__ -prune -exec rm -rf {} +
	find app tests -name "*.py[cod]" -delete

run:
	poetry run uvicorn app.main:app --reload --host 0.0.0.0 --port 8000 --timeout-graceful-shutdown 12
