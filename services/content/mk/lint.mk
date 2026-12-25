.PHONY: lint deadcode help-lint

help-lint:
	@echo "Lint (mk/lint.mk):"
	@echo "  lint           golangci-lint run ./... (.golangci.yaml)"
	@echo "  deadcode       production code unreachable from cmd/ entry points"
	@echo "  tools          go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 golang.org/x/tools/cmd/deadcode@v0.54.0"
	@echo ""

lint:
	golangci-lint run ./...

deadcode:
	@out=$$(deadcode ./cmd/... ./internal/... ./graph/... 2>&1); \
	if [ -n "$$out" ]; then echo "$$out"; exit 1; fi
