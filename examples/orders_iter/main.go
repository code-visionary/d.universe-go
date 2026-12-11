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
		core.WithEnvironment(core.EnvProduction),
		core.WithScopes("read:orders"),
	)

	ctx := context.Background()
	params := &api.ListOrdersParams{
		Limit:        50,
		Statuses:     []string{"completed"},
		Acknowledged: core.Ptr(false),
	}

	count := 0
	for order, err := range client.Orders.All(ctx, params) {
		if err != nil {
			log.Fatalf("iterate orders: %v", err)
		}
		fmt.Printf("order=%s status=%s total_cents=%d %s\n", order.ID, order.Status, order.TotalAmount.CentAmount, order.TotalAmount.Currency)
		count++
	}
	fmt.Printf("fetched %d unacknowledged completed orders\n", count)
}
