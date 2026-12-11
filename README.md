# d.universe-go

Official open-source Go SDK monorepo for **d. Universe** (`github.com/code-visionary/d.universe-go`).

- **Go 1.23+**, **MIT licensed**, **zero third-party runtime dependencies** (standard library only in the root `go.mod`).
- **Packages:**
  - `github.com/code-visionary/d.universe-go/core` — OAuth 2.0 `client_credentials` single-flight token manager, environment presets, resilient HTTP transport, sentinel `*core.APIError`, and generic `Page[T]` / `iter.Seq2` pagination.
  - `github.com/code-visionary/d.universe-go/webhooks` — Constant-time Standard Webhooks (`whsec_`) verifier and typed payloads for all 20 curated d. Universe webhook events.
  - `github.com/code-visionary/d.universe-go/api` — OpenAPI-synced models and full d. Universe API client (API resource services arriving in `COD-1268`).

> Looking for the official `duniverse` CLI? It lives exclusively in Rust at [`code-visionary/d.universe-rs`](https://github.com/code-visionary/d.universe-rs).
