.PHONY: lint deadcode help-lint

help-lint:
	@echo "Lint (mk/lint.mk):"
	@echo "  lint           golangci-lint run ./... (.golangci.yaml)"
	@echo "  deadcode       production code unreachable from cmd/ entry points"
	@echo ""

lint:
	golangci-lint run ./...

deadcode:
	@out=$$(deadcode ./cmd/... ./internal/... 2>&1); \
	if [ -n "$$out" ]; then echo "$$out"; exit 1; fi
