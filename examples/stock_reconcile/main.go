package main

import (
	"context"
	"errors"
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
		core.WithEnvironment(core.EnvStaging),
		core.WithScopes("update:stock"),
	)

	variantID := os.Getenv("DUNIVERSE_VARIANT_ID")
	balance, err := client.Stock.Reconcile(context.Background(), variantID, api.ReconcileAdminVariantStockRequest{
		OnHand:         42,
		IdempotencyKey: "erp-nightly-sync-2026-12-11-var-1",
		Note:           core.Ptr("Nightly ERP physical inventory reconciliation"),
	})
	if err != nil {
		var apiErr *core.APIError
		if errors.Is(err, core.ErrConflict) && errors.As(err, &apiErr) && api.ErrorKey(apiErr.Key) == api.ErrorKeyStockMovementKeyConflict {
			log.Fatalf("idempotency key reused with different payload (request_id=%s): %s", apiErr.RequestID, apiErr.Message)
		}
		log.Fatalf("stock reconcile failed: %v", err)
	}

	fmt.Printf("variant=%s on_hand=%d held=%d available=%d\n",
		balance.VariantID, balance.OnHand, balance.Held, balance.Available)
}
