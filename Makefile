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
	tmp_dir="$$(mktemp -d)"; \
	trap 'rm -rf "$${tmp_dir}"' EXIT; \
	if [ -n "$(SPEC_DIR)" ]; then \
		cp "$(SPEC_DIR)/dapp-api-universe.yml" "$${tmp_dir}/dapp-api-universe.yml"; \
		cp "$(SPEC_DIR)/dapp-api-universe-webhooks.json" "$${tmp_dir}/dapp-api-universe-webhooks.json"; \
	else \
		ref="$(SPEC_REF)"; \
		if [[ ! "$${ref}" =~ ^[A-Za-z0-9][A-Za-z0-9._/-]*$$ ]] || [[ "$${ref}" == *".."* ]] || [[ "$${ref}" == *"//"* ]]; then \
			echo "ERROR: invalid SPEC_REF '$${ref}'" >&2; \
			exit 1; \
		fi; \
		fetch() { \
			local url="$$1" dst="$$2"; \
			if [ -n "$${DAPP_API_TOKEN:-}" ]; then \
				printf 'header = "Authorization: Bearer %s"\n' "$${DAPP_API_TOKEN}" | \
					curl -fsSL --path-as-is --connect-timeout 10 --max-time 30 -K - "$${url}" -o "$${dst}"; \
			else \
				curl -fsSL --path-as-is --connect-timeout 10 --max-time 30 "$${url}" -o "$${dst}"; \
			fi; \
		}; \
		fetch "$(DAPP_API_RAW_URL)/dapp-api-universe.yml" "$${tmp_dir}/dapp-api-universe.yml"; \
		fetch "$(DAPP_API_RAW_URL)/dapp-api-universe-webhooks.json" "$${tmp_dir}/dapp-api-universe-webhooks.json"; \
	fi; \
	mv "$${tmp_dir}/dapp-api-universe.yml" spec/dapp-api-universe.yml; \
	mv "$${tmp_dir}/dapp-api-universe-webhooks.json" spec/dapp-api-universe-webhooks.json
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
