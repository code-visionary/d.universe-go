# Changelog

All notable changes to `github.com/code-visionary/d.universe-go` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Zero-dependency `api` package (`github.com/code-visionary/d.universe-go/api`): full typed client (`api.NewClient`) covering all 122 d. Universe public operations across `Orders`, `Stock` (automatic idempotent retries when `IdempotencyKey` is set), `ExternalRefs`, `Catalog` (`Categories`, `ContentCategories`, `Properties`, `Templates`, `OrgUnits`, `Units`, `UnitFulfillmentSettings`, `Variants`, `Prices`, `Media` including 3-step presigned `UploadFile` and `UploadMultipart`), `Fulfillments`, `Agendas`, `Hubs`, `Settings`, `Clients`, `Finance` (including CSV statement export), `OAuth`, and `DoRaw`/`DoRawJSON` escape hatches.
- Automated 122/122 OpenAPI operation coverage test (`api/coverage_test.go`), `httptest.Server` contract suite, testable GoDoc `Example*` tests, runnable `/examples`, and Stripe-grade `README.md`.
- Automated spec sync workflow (`.github/workflows/sync-spec.yml` for `repository_dispatch: universe-spec-updated` and `workflow_dispatch`) and SemVer release workflow (`.github/workflows/release.yml` for `pkg.go.dev`).
- Zero-dependency `core` package (`github.com/code-visionary/d.universe-go/core`): environment presets (`production`, `staging`, custom `BaseURL`), single-flight OAuth 2.0 `client_credentials` token manager with proactive 60s refresh and 1x `401` retry, resilient HTTP transport with jittered exponential backoff and strict idempotency retry safety, sentinel `*core.APIError` parsing both `dapp-api` envelopes and RFC 6749 OAuth errors, Huma query builder, multipart upload helper, and generic `Page[T]` + Go 1.23 `iter.Seq2` pagination.
- Zero-dependency `webhooks` package (`github.com/code-visionary/d.universe-go/webhooks`): constant-time Standard Webhooks HMAC-SHA256 verifier supporting `whsec_` secrets, 24h multi-signature rotation overlap, ±5-minute replay protection, and all 20 curated d. Universe webhook event types.
- Deterministic Go codegen module (`tools/gen`) generating `api/types_gen.go` (OpenAPI 3.1 models and typed `ErrorKey` constants) and `webhooks/events_gen.go` (20 curated event constants and typed payload structs).
