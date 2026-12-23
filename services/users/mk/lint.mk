# lint runs golangci-lint over the module (config in .golangci.yaml);
# deadcode reports production code unreachable from the cmd/ entry
# points. deadcode prints findings but always exits 0, so the target
# fails on any output. Both tools are expected on PATH (CI installs
# pinned versions; locally: go install
# github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 and
# go install golang.org/x/tools/cmd/deadcode@v0.54.0).

.PHONY: lint deadcode help-lint

help-lint:
	@echo "Lint (mk/lint.mk):"
	@echo "  lint           golangci-lint run ./... (.golangci.yaml)"
	@echo "  deadcode       production code unreachable from cmd/ entry points"
	@echo ""

lint:
	golangci-lint run ./...

deadcode:
	@out=$$(deadcode ./cmd/... ./internal/... ./graph/... 2>&1); \
	if [ -n "$$out" ]; then echo "$$out"; exit 1; fi
