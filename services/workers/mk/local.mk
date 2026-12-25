.PHONY: tidy vet env run help-local

help-local:
	@echo "Local commands (mk/local.mk):"
	@echo "  tidy      resolve and update go.mod/go.sum"
	@echo "  vet       go vet ./..."
	@echo "  env       create infra/environments/.env from .env.example if missing"
	@echo "  run       run service mode locally (probes + pollers; env repainted to localhost)"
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
	USERS_BASE_URL=`echo "$$USERS_BASE_URL" | sed 's/host\.docker\.internal/localhost/'`; \
	PAYMENTS_QUEUE_URL=`echo "$$PAYMENTS_QUEUE_URL" | sed 's/host\.docker\.internal/localhost/'`; \
	AWS_ENDPOINT_URL_SQS=`echo "$$AWS_ENDPOINT_URL_SQS" | sed 's/host\.docker\.internal/localhost/'`; \
	go run ./cmd/workers
