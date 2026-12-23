# Load rig: infra/environments/.env.load is the single lever; its SCENARIO line picks the script
# and its DOWNSTREAM_SERVICES line decides whether the chats/inference profile joins the rig.

LOAD_ENV_FILE := infra/environments/.env.load
LOAD_ENV_EXAMPLE := infra/environments/.env.load.example
COMPOSE_K6 := docker compose -f infra/compose/compose.k6.yml
LOAD_PROJECT := users-load
LOAD_E2E_PROJECT := e2e-users

MONGO_ENV_FILE := $(if $(wildcard ../../iac/infra/docker/mongo/.env),../../iac/infra/docker/mongo/.env,../../iac/infra/docker/mongo/.env.example)
MONGO_COMPOSE := docker compose --env-file $(MONGO_ENV_FILE) -f ../../iac/infra/docker/mongo/compose.yml

# SCENARIO comes only from the file; missing or bare -> smoke.
LOAD_FILE_SCENARIO := $(shell test -f $(LOAD_ENV_FILE) && sed -n 's/^SCENARIO=[[:space:]]*//p' $(LOAD_ENV_FILE) | head -n1 | tr -d ' \r')
SCENARIO := $(if $(LOAD_FILE_SCENARIO),$(LOAD_FILE_SCENARIO),smoke)

# Unknown scenario -> empty; load-check rejects with the valid list.
K6_SCRIPT := $(if $(filter $(SCENARIO),smoke load),scenarios/$(SCENARIO).js,)

# DOWNSTREAM_SERVICES comes only from the file; anything but true -> off.
LOAD_FILE_DOWNSTREAM := $(shell test -f $(LOAD_ENV_FILE) && sed -n 's/^DOWNSTREAM_SERVICES=[[:space:]]*//p' $(LOAD_ENV_FILE) | head -n1 | tr -d ' \r' | tr '[:upper:]' '[:lower:]')
DOWNSTREAM_SERVICES := $(if $(LOAD_FILE_DOWNSTREAM),$(LOAD_FILE_DOWNSTREAM),false)

# The downstream profile joins the rig only when the file says so.
COMPOSE_DOWNSTREAM_FLAGS := $(if $(filter true,$(DOWNSTREAM_SERVICES)),-f infra/compose/compose.load.downstream.yml --profile downstream,)
COMPOSE_LOAD := docker compose -f infra/compose/compose.load.yml $(COMPOSE_DOWNSTREAM_FLAGS)

.PHONY: load-env load-test load-e2e load-down load-down-remote help-load
.PHONY: load-check mongo-up

load-check:
	@test -f $(LOAD_ENV_FILE) || { echo "no $(LOAD_ENV_FILE) - create it once: make load-env"; exit 1; }
	@test -f infra/environments/.env || { echo "no infra/environments/.env - create it once: make env"; exit 1; }
	@test -n "$(K6_SCRIPT)" || { echo "Invalid SCENARIO '$(SCENARIO)' in $(LOAD_ENV_FILE). Use: smoke|load"; exit 1; }
	@test "$(DOWNSTREAM_SERVICES)" = "true" -o "$(DOWNSTREAM_SERVICES)" = "false" || { echo "Invalid DOWNSTREAM_SERVICES '$(DOWNSTREAM_SERVICES)' in $(LOAD_ENV_FILE). Use: true|false"; exit 1; }

help-load:
	@echo "Load + e2e (mk/load.mk): everything is configured in infra/environments/.env.load"
	@echo "  load-env     create infra/environments/.env.load from infra/environments/.env.load.example if missing"
	@echo "  load-test    container rig: users + k6 on an isolated network (postgres and redis are the running local stacks; mongo joins when DOWNSTREAM_SERVICES=true)"
	@echo "  load-e2e     k6 only, against whatever the file's API_URL names"
	@echo "  load-down    remove the rig and the e2e-run leftovers"
	@echo "  the file's SCENARIO line picks the script; DOWNSTREAM_SERVICES=true adds the chats/inference facades"
	@echo ""

load-env:
	@test -f $(LOAD_ENV_FILE) || cp $(LOAD_ENV_EXAMPLE) $(LOAD_ENV_FILE)
	@echo "$(LOAD_ENV_FILE) ready (edit it to configure load + e2e runs)"

mongo-up:
	@if $(MONGO_COMPOSE) ps --services 2>/dev/null | grep -qx mongo; then \
		echo "mongo already running — left as-is"; \
	else \
		$(MONGO_COMPOSE) up -d --wait && echo "mongo up"; \
	fi

# The datastores ride their own verbs; k6's exit code survives the teardown.
load-test: | load-check db-up cache-up migrate-up
	@if [ "$(DOWNSTREAM_SERVICES)" = "true" ]; then $(MAKE) mongo-up; fi
	@echo "Load test SCENARIO=$(SCENARIO) script=$(K6_SCRIPT) downstream=$(DOWNSTREAM_SERVICES) rig=$(LOAD_PROJECT)"; \
	$(COMPOSE_LOAD) run --build --rm k6 run /load/$(K6_SCRIPT); \
	rc=$$?; \
	$(COMPOSE_LOAD) down -v --remove-orphans || true; \
	exit $$rc

# k6 alone, against whatever the file's API_URL names.
load-e2e: | load-check
	@echo "Load e2e SCENARIO=$(SCENARIO) script=$(K6_SCRIPT) downstream=$(DOWNSTREAM_SERVICES) target=$(LOAD_ENV_FILE)"; \
	$(COMPOSE_K6) -p $(LOAD_E2E_PROJECT) run --rm --no-deps k6 run /load/$(K6_SCRIPT)

load-down: load-down-remote
	$(COMPOSE_LOAD) -p $(LOAD_PROJECT) down -v --remove-orphans

# Only the remote project; load-down delegates before tearing the rig down.
load-down-remote:
	$(COMPOSE_LOAD) -p $(LOAD_E2E_PROJECT) down -v --remove-orphans
