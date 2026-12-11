package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateOpenAPITypesDeterministicAndValidGo(t *testing.T) {
	specPath := filepath.Join("..", "..", "spec", "dapp-api-universe.yml")

	first, err := generateOpenAPITypes(specPath)
	if err != nil {
		t.Fatalf("first generateOpenAPITypes failed: %v", err)
	}
	second, err := generateOpenAPITypes(specPath)
	if err != nil {
		t.Fatalf("second generateOpenAPITypes failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("generateOpenAPITypes is not deterministic across runs")
	}

	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "types_gen.go", first, parser.ParseComments); err != nil {
		t.Fatalf("generated types_gen.go failed Go parsing: %v", err)
	}

	src := string(first)
	for _, want := range []string{
		"type ErrorKey string",
		"ErrorKeyStockMovementKeyConflict",
		`"STOCK_MOVEMENT_KEY_CONFLICT"`,
		"type AdminOrder struct",
		"type PaginationMetadata struct",
		"type ReconcileAdminVariantStockRequest struct",
		"type OAuthJWKSResponse struct",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated types_gen.go missing expected declaration %q", want)
		}
	}
}

func TestGenerateWebhookEventsDeterministicAndValidGo(t *testing.T) {
	contractPath := filepath.Join("..", "..", "spec", "dapp-api-universe-webhooks.json")

	first, err := generateWebhookEvents(contractPath)
	if err != nil {
		t.Fatalf("first generateWebhookEvents failed: %v", err)
	}
	second, err := generateWebhookEvents(contractPath)
	if err != nil {
		t.Fatalf("second generateWebhookEvents failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("generateWebhookEvents is not deterministic across runs")
	}

	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "events_gen.go", first, parser.ParseComments); err != nil {
		t.Fatalf("generated events_gen.go failed Go parsing: %v", err)
	}

	src := string(first)
	for _, want := range []string{
		`EventOrderPaid EventType = "order.paid"`,
		`EventWebhookTest EventType = "webhook.test"`,
		"type OrderPaidData struct",
		"type StockUpdatedData struct",
		"type WebhookTestData struct",
		"func UnmarshalEventData(",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated events_gen.go missing expected declaration %q", want)
		}
	}
}
