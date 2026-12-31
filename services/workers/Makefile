.DEFAULT_GOAL := run

include mk/local.mk
include mk/docker.mk
include mk/tests.mk
include mk/lint.mk

.PHONY: help
help: help-local help-docker help-tests help-lint
