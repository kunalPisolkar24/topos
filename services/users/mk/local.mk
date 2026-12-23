SQLC_VERSION := v1.31.1
SQLC_BIN := $(shell go env GOPATH)/bin/sqlc

.PHONY: tidy vet env run sqlc-install sqlc-generate generate help-local

help-local:
	@echo "Local commands (mk/local.mk):"
	@echo "  tidy          resolve and update go.mod/go.sum"
	@echo "  vet           go vet ./..."
	@echo "  env           create infra/environments/.env from infra/environments/.env.example if missing"
	@echo "  run           run the API locally on the selected plane (infra/environments/.env seeds the shell)"
	@echo "  sqlc-install  install the pinned sqlc CLI"
	@echo "  sqlc-generate generate Go code from migrations and queries"
	@echo "  generate      regenerate the gqlgen server from graph/schema.graphqls"
	@echo ""

tidy:
	go mod tidy

vet:
	go vet ./...

env:
	@test -f infra/environments/.env || cp infra/environments/.env.example infra/environments/.env
	@echo "infra/environments/.env ready (edit infra/environments/.env to override)"

run:
	@set -a; if [ -f infra/environments/.env ]; then . infra/environments/.env; fi; set +a; \
	go run ./cmd/api

sqlc-install:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

sqlc-generate:
	$(SQLC_BIN) generate -f database/sqlc.yaml

generate:
	go run github.com/99designs/gqlgen generate
