SHELL := /usr/bin/env bash

.PHONY: generate check-generated sync-spec test vet lint build-examples check-zero-deps check

SPEC_DIR ?=
SPEC_REF ?= main
DAPP_API_RAW_URL ?= https://raw.githubusercontent.com/code-visionary/dapp-api/$(SPEC_REF)/docs/openapi

generate:
	go generate ./...

check-generated: generate
	git diff --exit-code api/types_gen.go webhooks/events_gen.go

sync-spec:
	@set -euo pipefail; \
	if [ -n "$(SPEC_DIR)" ]; then \
		cp "$(SPEC_DIR)/dapp-api-universe.yml" spec/dapp-api-universe.yml; \
		cp "$(SPEC_DIR)/dapp-api-universe-webhooks.json" spec/dapp-api-universe-webhooks.json; \
	else \
		AUTH_ARGS=(); \
		if [ -n "$${DAPP_API_TOKEN:-}" ]; then AUTH_ARGS=(-H "Authorization: Bearer $$DAPP_API_TOKEN"); fi; \
		curl -fsSL --connect-timeout 10 --max-time 30 "$${AUTH_ARGS[@]}" "$(DAPP_API_RAW_URL)/dapp-api-universe.yml" -o spec/dapp-api-universe.yml; \
		curl -fsSL --connect-timeout 10 --max-time 30 "$${AUTH_ARGS[@]}" "$(DAPP_API_RAW_URL)/dapp-api-universe-webhooks.json" -o spec/dapp-api-universe-webhooks.json; \
	fi
	$(MAKE) generate

test:
	go test -race -count=1 ./...
	cd tools/gen && go test -race -count=1 ./...

vet:
	go vet ./...
	cd tools/gen && go vet ./...

lint:
	golangci-lint run ./...
	cd tools/gen && golangci-lint run --config ../../.golangci.yml ./...

build-examples:
	go build ./examples/...

check-zero-deps:
	@set -euo pipefail; \
	if grep -Eq '^[[:space:]]*require\b' go.mod; then \
		echo "ERROR: root go.mod must have ZERO third-party require directives"; \
		exit 1; \
	fi; \
	MODS="$$(go list -m all)"; \
	if [ "$$MODS" != "github.com/code-visionary/d.universe-go" ]; then \
		echo "ERROR: root module has unexpected dependencies:"; \
		echo "$$MODS"; \
		exit 1; \
	fi; \
	echo "OK: zero third-party runtime dependencies in root go.mod"

check: check-zero-deps vet test build-examples check-generated
