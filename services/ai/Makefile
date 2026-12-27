.DEFAULT_GOAL := run

export PYTHONDONTWRITEBYTECODE := 1

include mk/local.mk
include mk/docker.mk
include mk/tests.mk
include mk/db.mk

.PHONY: help
help: help-local help-docker help-tests help-db
