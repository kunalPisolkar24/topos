.PHONY: lint format deadcode help-lint

help-lint:
	@echo "Lint (mk/lint.mk):"
	@echo "  lint           ruff check + format check over app, tests, scripts"
	@echo "  format         ruff format app, tests, scripts"
	@echo "  deadcode       vulture over app, tests, scripts (confidence 80)"
	@echo ""

lint:
	poetry run ruff check app tests scripts
	poetry run ruff format --check app tests scripts

format:
	poetry run ruff format app tests scripts

deadcode:
	@out=$$(poetry run vulture app tests scripts whitelist.py --min-confidence 80 2>&1); \
	if [ -n "$$out" ]; then echo "$$out"; exit 1; fi
