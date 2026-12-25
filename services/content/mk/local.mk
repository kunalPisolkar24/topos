.PHONY: tidy vet env run generate help-local

help-local:
	@echo "Local commands (mk/local.mk):"
	@echo "  tidy      resolve and update go.mod/go.sum"
	@echo "  vet       go vet ./..."
	@echo "  env       create infra/environments/.env from infra/environments/.env.example if missing"
	@echo "  run       run the API locally on the dev plane (infra/environments/.env seeds the shell; the datastore and AWS endpoints are repainted to localhost for the host)"
	@echo "  generate  regenerate the gqlgen server from graph/schema.graphqls"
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
	MONGO_URI=`echo "$$MONGO_URI" | sed -e 's/host\.docker\.internal/localhost/' -e 's|mongodb://mongo:|mongodb://localhost:|'`; \
	REDIS_ENDPOINT=`echo "$$REDIS_ENDPOINT" | sed 's/host\.docker\.internal/localhost/'`; \
	AWS_ENDPOINT_URL_SECRETS_MANAGER=`echo "$$AWS_ENDPOINT_URL_SECRETS_MANAGER" | sed 's/host\.docker\.internal/localhost/'`; \
	AWS_ENDPOINT_URL_SSM=`echo "$$AWS_ENDPOINT_URL_SSM" | sed 's/host\.docker\.internal/localhost/'`; \
	go run ./cmd/api

generate:
	go run github.com/99designs/gqlgen generate
