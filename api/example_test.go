package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/code-visionary/d.universe-go/api"
	"github.com/code-visionary/d.universe-go/core"
)

func ExampleOrdersService_All() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "demo", "token_type": "Bearer", "expires_in": 900})
			return
		}
		_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"ord-100","status":"completed"}],"metadata":{"total":1,"limit":50,"offset":0,"has_more":false}}`))
	}))
	defer srv.Close()

	client := api.NewClient("client-id", "client-secret", core.WithBaseURL(srv.URL))
	for order, err := range client.Orders.All(context.Background(), &api.ListOrdersParams{Limit: 50}) {
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s:%s\n", order.ID, order.Status)
	}
	// Output:
	// ord-100:completed
}

func ExampleStockService_Reconcile() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "demo", "token_type": "Bearer", "expires_in": 900})
			return
		}
		_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{"variant_id":"var-1","on_hand":25,"held":3,"available":22}}`))
	}))
	defer srv.Close()

	client := api.NewClient("client-id", "client-secret", core.WithBaseURL(srv.URL))
	balance, err := client.Stock.Reconcile(context.Background(), "var-1", api.ReconcileAdminVariantStockRequest{
		OnHand:         25,
		IdempotencyKey: "erp-reconcile-001",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("on_hand=%d available=%d\n", balance.OnHand, balance.Available)
	// Output:
	// on_hand=25 available=22
}
