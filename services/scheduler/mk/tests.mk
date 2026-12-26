COVERAGE_PKG := ./internal/...
COVERAGE_PROFILE := coverage.out

.PHONY: test test-unit test-race test-integration coverage coverage-unit coverage-html coverage-check help-tests

help-tests:
	@echo "  Tests (mk/tests.mk):"
	@echo "    test            full suite module-wide"
	@echo "    test-unit       the black-box unit tree (tests/unit)"
	@echo "    test-race       full suite under the race detector"
	@echo "    test-integration integration suites against testcontainers (needs Docker)"
	@echo "    coverage        unit coverage of ./internal/..."
	@echo "    coverage-unit   alias of coverage"
	@echo "    coverage-html   write coverage.html from the unit run"
	@echo "    coverage-check  fail when unit coverage is below 95%"
	@echo ""

test:
	go test ./...

test-unit:
	go test ./tests/unit/...

test-race:
	go test -race -count=1 ./...

test-integration:
	go vet -tags integration ./tests/integration/...
	go test -tags integration -count=1 -timeout 10m ./tests/integration/...

coverage:
	go test -coverpkg=$(COVERAGE_PKG) -coverprofile=$(COVERAGE_PROFILE) ./tests/unit/...
	go tool cover -func=$(COVERAGE_PROFILE) | tail -1

coverage-unit: coverage

coverage-html: coverage
	go tool cover -html=$(COVERAGE_PROFILE) -o coverage.html

coverage-check: coverage
	@total=$$(go tool cover -func=$(COVERAGE_PROFILE) | awk '/^total:/ {gsub("%", "", $$3); print $$3}'); \
	if awk -v t="$$total" 'BEGIN {exit !(t+0 < 95)}'; then \
		echo "coverage $$total% is below 95%"; exit 1; \
	fi; \
	echo "coverage $$total% meets 95%"
