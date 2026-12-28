.PHONY: tidy vet env run help-local

help-local:
	@echo "Local commands (mk/local.mk):"
	@echo "  tidy      resolve and update go.mod/go.sum"
	@echo "  vet       go vet ./..."
	@echo "  env       create infra/environments/.env from .env.example if missing"
	@echo "  run       run service mode locally (probes + kafka consumers; env repainted to localhost)"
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
	KAFKA_BROKERS=`echo "$$KAFKA_BROKERS" | sed 's/host\.docker\.internal/localhost/g'`; \
	export KAFKA_BROKERS; \
	go run ./cmd/workers
