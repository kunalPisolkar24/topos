.DEFAULT_GOAL := run

export PYTHONDONTWRITEBYTECODE := 1

include mk/local.mk
include mk/docker.mk
include mk/migrate.mk
include mk/tests.mk
include mk/eval.mk

.PHONY: help
help: help-local help-docker help-migrate help-tests help-eval
