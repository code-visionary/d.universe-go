package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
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

func TestOpenAPISpecHas122UniqueOperations(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "spec", "dapp-api-universe.yml"))
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var doc struct {
		Paths map[string]map[string]struct {
			OperationID string `yaml:"operationId"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal spec: %v", err)
	}

	seen := make(map[string]string)
	for path, methods := range doc.Paths {
		for method, op := range methods {
			switch strings.ToLower(method) {
			case "get", "post", "put", "patch", "delete", "head", "options":
				if op.OperationID == "" {
					t.Errorf("%s %s missing operationId", strings.ToUpper(method), path)
				}
				if prev, dup := seen[op.OperationID]; dup {
					t.Errorf("duplicate operationId %q on %s and %s %s", op.OperationID, prev, strings.ToUpper(method), path)
				}
				seen[op.OperationID] = strings.ToUpper(method) + " " + path
			}
		}
	}
	if len(seen) != 122 {
		t.Fatalf("expected 122 operations in spec/dapp-api-universe.yml, got %d", len(seen))
	}
}
