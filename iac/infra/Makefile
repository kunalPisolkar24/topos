.DEFAULT_GOAL := help

.PHONY: env fmt init validate test help help-tests

TF_DIR := terraform

help: help-tests

help-tests:
	@echo "  Tests (Makefile):"
	@echo "    env        create envs/.env and docker/*/.env from examples if missing"
	@echo "    fmt        terraform fmt -check -recursive -diff"
	@echo "    init       terraform init -backend=false (offline, for validate/test)"
	@echo "    validate   terraform validate"
	@echo "    test       terraform test (mocked, no network, no plane)"
	@echo ""

env:
	@test -f envs/.env || cp envs/.env.example envs/.env
	@echo "envs/.env ready (edit AWS_REGION, CACHE_SUBNET_IDS, DB_* and Atlas values as wanted)"
	@for example in docker/*/.env.example; do \
		env_file="$${example%.example}"; \
		if [ -f "$$env_file" ]; then \
			echo "$$env_file present, left untouched"; \
		else \
			cp "$$example" "$$env_file"; \
			echo "created $$env_file"; \
		fi; \
	done

fmt:
	terraform -chdir=$(TF_DIR) fmt -check -recursive -diff

init:
	rm -f $(TF_DIR)/.terraform/terraform.tfstate
	terraform -chdir=$(TF_DIR) init -backend=false -input=false

validate:
	terraform -chdir=$(TF_DIR) validate

test:
	terraform -chdir=$(TF_DIR) test
