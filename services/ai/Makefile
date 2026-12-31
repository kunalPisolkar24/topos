.DEFAULT_GOAL := run

export PYTHONDONTWRITEBYTECODE := 1

include mk/local.mk
include mk/docker.mk
include mk/migrate.mk
include mk/tests.mk
include mk/load.mk
include mk/eval.mk
include mk/lint.mk

.PHONY: help
help: help-local help-docker help-migrate help-tests help-load help-eval help-lint
