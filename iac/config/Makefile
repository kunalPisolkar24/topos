.DEFAULT_GOAL := help

.PHONY: fmt init validate test help

TF_DIR := terraform

help:
	@echo "  Config stack (Makefile):"
	@echo "    fmt        terraform fmt -check -recursive -diff"
	@echo "    init       terraform init -backend=false (offline, for validate/test)"
	@echo "    validate   terraform validate"
	@echo "    test       terraform test (mocked, no network, no plane)"
	@echo ""

fmt:
	terraform -chdir=$(TF_DIR) fmt -check -recursive -diff

# init clears the recorded backend first: a plane run leaves an S3 record in
# .terraform/ that -backend=false init would still consult.
init:
	rm -f $(TF_DIR)/.terraform/terraform.tfstate
	terraform -chdir=$(TF_DIR) init -backend=false -input=false

validate:
	terraform -chdir=$(TF_DIR) validate

test:
	terraform -chdir=$(TF_DIR) test
