SHELL := /bin/sh

GO ?= go
ENV_FILE ?= .env
CONTENT_DIR ?= ../content

.PHONY: run migration seed seed-dry-run

define with_env
	set -a; \
	if [ -f "$(ENV_FILE)" ]; then . "$(ENV_FILE)"; fi; \
	set +a; \
	$(1)
endef

run:
	$(call with_env,$(GO) run ./cmd/app)

migration:
	$(call with_env,$(GO) run ./cmd/migration)

seed:
	$(call with_env,$(GO) run ./cmd/seed -content "$(CONTENT_DIR)" -apply)

seed-dry-run:
	$(call with_env,$(GO) run ./cmd/seed -content "$(CONTENT_DIR)")
