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
# Format handler annotations and generate Swagger docs in cmd/app/docs.
SWAG_VERSION := v1.16.6
.PHONY: swagger
swagger:
	$(GO) run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) fmt -d ./cmd/app,./internal
	$(GO) run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) init \
		-g cmd/app/main.go -o cmd/app/docs --outputTypes go,json,yaml

# Build a smaller production binary without embedded Swagger UI assets.
.PHONY: build-noswagger
build-noswagger:
	$(GO) build -tags noswagger ./cmd/app

