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
		core.WithEnvironment(core.EnvStaging),
	)

	ctx := context.Background()
	refs, err := client.ExternalRefs.UpsertBatch(ctx, api.UpsertIntegrationExternalRefsRequest{
		Items: []api.UpsertIntegrationExternalRefItem{
			{
				EntityType: "variant",
				InternalID: os.Getenv("DUNIVERSE_VARIANT_ID"),
				ExternalID: "ERP-SKU-001",
			},
		},
	})
	if err != nil {
		log.Fatalf("upsert external refs: %v", err)
	}

	for _, ref := range refs {
		fmt.Printf("mapped %s %s <-> external_id=%s\n", ref.EntityType, ref.InternalID, ref.ExternalID)
	}
}
