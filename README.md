# d.universe-go

[![Go Reference](https://pkg.go.dev/badge/github.com/code-visionary/d.universe-go.svg)](https://pkg.go.dev/github.com/code-visionary/d.universe-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official open-source Go 1.23+ SDK for **d. Universe** — the public organization-scoped machine-to-machine integration platform for **d.App**.

- **Zero third-party runtime dependencies** — standard library only across `core`, `webhooks`, and `api` (`go.mod` has zero external `require` lines).
- **100% OpenAPI coverage (123/123 operations)** — ergonomic typed services synced automatically from `dapp-api-universe.yml`, plus a raw HTTP escape hatch (`client.DoRaw`).
- **Production-hardened runtime** — concurrency-safe single-flight OAuth 2.0 `client_credentials` token caching, proactive 60s refresh, single transparent `401` retry on key/credential rotation, jittered exponential backoff honoring `Retry-After`, and strict idempotency retry safety.
- **Native Go 1.23+ ergonomics** — lazy `iter.Seq2[T, error]` pagination, sentinel `*core.APIError` (`errors.Is` / `errors.As`), and constant-time Standard Webhooks (`whsec_`) verification for all 20 curated events.

> Looking for the official `duniverse` CLI? It lives exclusively in Rust at [`code-visionary/d.universe-rs`](https://github.com/code-visionary/d.universe-rs).

## Packages

| Package | Import Path | Purpose |
| --- | --- | --- |
| **`api`** | `github.com/code-visionary/d.universe-go/api` | Full 123-operation typed client (`Orders`, `Stock`, `ExternalRefs`, `Catalog`, `Fulfillments`, `Agendas`, `Hubs`, `Settings`, `Clients`, `Finance`, `OAuth`), generated OpenAPI models, and `ErrorKey` constants |
| **`webhooks`** | `github.com/code-visionary/d.universe-go/webhooks` | Standalone Standard Webhooks (`whsec_`) constant-time HMAC-SHA256 verifier, ±5m replay protection, 24h dual-signature rotation support, and typed payloads for all 20 curated events |
| **`core`** | `github.com/code-visionary/d.universe-go/core` | Shareable runtime primitives: environment presets, single-flight OAuth 2.0 token manager, retry-safe HTTP transport, `*core.APIError` sentinels, Huma query/multipart helpers, and `Page[T]` / `iter.Seq2` pagination |

## Install

```bash
go get github.com/code-visionary/d.universe-go@latest
```

Requires **Go 1.23+**.

## 5-Minute Quickstart

### 1. Create a client and iterate orders (`iter.Seq2`)

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/code-visionary/d.universe-go/api"
	"github.com/code-visionary/d.universe-go/core"
)

func main() {
	client := api.NewClient(
		os.Getenv("DUNIVERSE_CLIENT_ID"),
		os.Getenv("DUNIVERSE_CLIENT_SECRET"),
		core.WithEnvironment(core.EnvProduction), // or core.EnvStaging / core.WithBaseURL(...)
		core.WithScopes("read:orders", "update:stock"),
	)

	ctx := context.Background()
	for order, err := range client.Orders.All(ctx, &api.ListOrdersParams{
		Limit:        50,
		Statuses:     []string{"completed"},
		Acknowledged: core.Ptr(false),
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("order=%s total_cents=%d %s\n", order.ID, order.TotalAmount.CentAmount, order.TotalAmount.Currency)
	}
}
```

### 2. Reconcile ERP inventory safely (automatic idempotent retries)

`Stock.Reconcile`, `Stock.Adjust`, and `Stock.Receive` automatically enable safe retries on `429`, `5xx`, and transient network errors whenever `IdempotencyKey` is populated — while non-idempotent writes are never retried blindly.

```go
balance, err := client.Stock.Reconcile(ctx, variantID, api.ReconcileAdminVariantStockRequest{
	OnHand:         42,
	IdempotencyKey: "erp-sync-2026-12-11-var-1",
	Note:           core.Ptr("Nightly ERP count"),
})
if err != nil {
	var apiErr *core.APIError
	if errors.Is(err, core.ErrConflict) && errors.As(err, &apiErr) &&
		api.ErrorKey(apiErr.Key) == api.ErrorKeyStockMovementKeyConflict {
		// Handle conflicting reuse of an idempotency key.
	}
	return err
}
fmt.Printf("available=%d\n", balance.Available)
```

### 3. Verify Standard Webhooks in an `http.Handler`

Import only `github.com/code-visionary/d.universe-go/webhooks` for lightweight webhook receivers:

```go
func handleWebhook(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		event, err := webhooks.Verify(body, r.Header, secret)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		data, err := event.ParseData()
		if err != nil && !errors.Is(err, webhooks.ErrUnknownEventType) {
			http.Error(w, "invalid event data", http.StatusBadRequest)
			return
		}

		switch payload := data.(type) {
		case *webhooks.OrderPaidData:
			log.Printf("paid order=%s total=%d %s", payload.OrderID, payload.TotalCentAmount, payload.CurrencyCode)
		case *webhooks.StockLowData:
			log.Printf("low stock variant=%s available=%d", payload.VariantID, payload.Available)
		}
		w.WriteHeader(http.StatusOK)
	}
}
```

### 4. Typed error handling & raw escape hatch

```go
order, err := client.Orders.Get(ctx, orderID, &api.GetOrderParams{Include: []string{"status_history"}})
if errors.Is(err, core.ErrNotFound) {
	// Sentinel matching works for ErrUnauthorized, ErrForbidden, ErrNotFound,
	// ErrValidation, ErrConflict, ErrRateLimited, and ErrServer.
}

// Call any newly released endpoint immediately via the authenticated escape hatch:
resp, err := client.DoRaw(ctx, core.Request{
	Method: http.MethodGet,
	Path:   "/api/v1/hubs",
})
```

## Environments & Options

| Environment | Base URL |
| --- | --- |
| `core.EnvProduction` (default) | `https://management.vaidapp.com.br` |
| `core.EnvStaging` | `https://management.dgas.app` |
| Custom | `core.WithBaseURL("http://localhost:8080")` |

Functional options: `WithEnvironment`, `WithBaseURL`, `WithHTTPClient`, `WithMaxRetries`, `WithScopes`, `WithUserAgent`, `WithTimeout`, `WithClock`, `WithBaseBackoff`, `WithMaxBackoff`.

## Service Surface (123 Operations)

- `client.Orders` (6 ops + `All`)
- `client.Stock` (6 ops + `AllLowStock`, `AllMovements`)
- `client.ExternalRefs` (4 ops + `All`)
- `client.Catalog` (60 ops across `Categories`, `ContentCategories`, `Properties`, `Templates`, `OrgUnits`, `Units`, `UnitFulfillmentSettings`, `Variants`, `Prices`, and `Media` including 3-step presigned `UploadFile` and `UploadBytes`)
- `client.Fulfillments` (14 ops + `All`, `AllRescheduleSlots`)
- `client.Agendas` (5 ops + `AllForHub`)
- `client.Hubs` (3 ops + `All`)
- `client.Settings` (17 ops)
- `client.Clients` (3 ops + `All`, `AllCustomers`)
- `client.Finance` (3 ops + `AllStatement`, `ExportStatementCSV`)
- `client.OAuth` (2 ops: `IssueToken`, `GetJWKS`)

## Runnable Examples

See [`examples/`](examples/):

- [`examples/stock_reconcile`](examples/stock_reconcile/main.go) — Idempotent ERP stock reconciliation with typed conflict handling.
- [`examples/orders_iter`](examples/orders_iter/main.go) — Lazy Go 1.23 `iter.Seq2` order pagination.
- [`examples/external_refs_batch`](examples/external_refs_batch/main.go) — Batch external reference mapping.
- [`examples/webhook_http_handler`](examples/webhook_http_handler/main.go) — Standard Webhooks `net/http` receiver.

## Development

```bash
make check-zero-deps  # Enforce zero third-party dependencies in root go.mod
make generate         # Regenerate api/types_gen.go & webhooks/events_gen.go from spec/
make test             # Run go test -race (incl. 100% OpenAPI coverage & 8 webhook vectors)
make build-examples   # Verify all examples compile
make check            # Run all local verification gates
```

## License

[MIT](LICENSE) © 2026 Code Visionary
