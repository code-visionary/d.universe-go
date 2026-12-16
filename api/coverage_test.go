package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/code-visionary/d.universe-go/api"
	"github.com/code-visionary/d.universe-go/core"
)

type specOperation struct {
	Method      string
	Path        string
	OperationID string
}

// parseSpecOperations parses all (method, path, operationId) entries directly from
// spec/dapp-api-universe.yml using only the Go standard library (zero external deps).
func parseSpecOperations(t *testing.T, specPath string) []specOperation {
	t.Helper()
	f, err := os.Open(specPath)
	if err != nil {
		t.Fatalf("open OpenAPI spec %s: %v", specPath, err)
	}
	defer f.Close()

	var ops []specOperation
	inPaths := false
	currentPath := ""
	currentMethod := ""

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		trimmed := strings.TrimSpace(line)

		if indent == 0 {
			inPaths = trimmed == "paths:"
			currentPath = ""
			currentMethod = ""
			continue
		}
		if !inPaths {
			continue
		}

		if indent == 2 && strings.HasSuffix(trimmed, ":") {
			p := strings.TrimSuffix(trimmed, ":")
			p = strings.Trim(p, `"'`)
			if strings.HasPrefix(p, "/") {
				currentPath = p
				currentMethod = ""
			}
			continue
		}

		if indent == 4 && currentPath != "" && strings.HasSuffix(trimmed, ":") {
			m := strings.ToLower(strings.TrimSuffix(trimmed, ":"))
			switch m {
			case "get", "post", "put", "patch", "delete", "head", "options":
				currentMethod = strings.ToUpper(m)
			default:
				currentMethod = ""
			}
			continue
		}

		if indent == 6 && currentPath != "" && currentMethod != "" && strings.HasPrefix(trimmed, "operationId:") {
			opID := strings.TrimSpace(strings.TrimPrefix(trimmed, "operationId:"))
			opID = strings.Trim(opID, `"'`)
			ops = append(ops, specOperation{
				Method:      currentMethod,
				Path:        currentPath,
				OperationID: opID,
			})
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan OpenAPI spec: %v", err)
	}
	return ops
}

func matchSpecTemplate(reqPath string, templates []string) (string, bool) {
	// Prefer exact static matches before parameterized templates (e.g. /units/promote vs /units/{id}).
	for _, tmpl := range templates {
		if tmpl == reqPath {
			return tmpl, true
		}
	}
	reqSegs := strings.Split(strings.Trim(reqPath, "/"), "/")
	var best string
	bestStatic := -1
	for _, tmpl := range templates {
		tmplSegs := strings.Split(strings.Trim(tmpl, "/"), "/")
		if len(tmplSegs) != len(reqSegs) {
			continue
		}
		matched := true
		staticCount := 0
		for i := range tmplSegs {
			if strings.HasPrefix(tmplSegs[i], "{") && strings.HasSuffix(tmplSegs[i], "}") {
				continue
			}
			if tmplSegs[i] != reqSegs[i] {
				matched = false
				break
			}
			staticCount++
		}
		if matched && staticCount > bestStatic {
			best = tmpl
			bestStatic = staticCount
		}
	}
	return best, best != ""
}

// TestOpenAPIOperationCoverage parses spec/dapp-api-universe.yml and invokes
// every single typed service method on api.Client against a recording httptest.Server,
// guaranteeing 100% live HTTP method + path coverage with zero drift.
func TestOpenAPIOperationCoverage(t *testing.T) {
	specPath := filepath.Join("..", "spec", "dapp-api-universe.yml")
	specOps := parseSpecOperations(t, specPath)
	if len(specOps) == 0 {
		t.Fatalf("parsed 0 operations from %s", specPath)
	}

	templatesByMethod := make(map[string][]string)
	expectedOps := make(map[string]string, len(specOps))
	for _, op := range specOps {
		key := op.Method + " " + op.Path
		if prev, dup := expectedOps[key]; dup {
			t.Fatalf("duplicate spec route %s (%s and %s)", key, prev, op.OperationID)
		}
		expectedOps[key] = op.OperationID
		templatesByMethod[op.Method] = append(templatesByMethod[op.Method], op.Path)
	}

	var mu sync.Mutex
	covered := make(map[string]int, len(specOps))
	var unmatched []string
	var explicitOAuthIssueTokenHit bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tmpl, ok := matchSpecTemplate(r.URL.Path, templatesByMethod[r.Method])
		mu.Lock()
		if ok {
			covered[r.Method+" "+tmpl]++
		} else {
			unmatched = append(unmatched, r.Method+" "+r.URL.Path)
		}
		mu.Unlock()

		// Return appropriate valid JSON/CSV payloads per endpoint shape.
		switch {
		case r.URL.Path == "/oauth/token":
			_ = r.ParseForm()
			if r.PostForm.Get("client_id") == "explicit_oauth_issue_token" {
				mu.Lock()
				explicitOAuthIssueTokenHit = true
				mu.Unlock()
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok_coverage",
				"token_type":   "Bearer",
				"expires_in":   900,
			})
		case r.URL.Path == "/.well-known/jwks.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"keys":[]}`))
		case strings.HasSuffix(r.URL.Path, "/statement.csv"):
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			_, _ = w.Write([]byte("\xef\xbb\xbfdate;amount\r\n"))
		case r.Method == http.MethodDelete && (strings.HasPrefix(r.URL.Path, "/api/v1/integrations/current/external-refs/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/units/") && !strings.Contains(r.URL.Path, "/fulfillment-settings") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/variants/") ||
			strings.HasPrefix(r.URL.Path, "/api/v1/organizations/") && !strings.Contains(r.URL.Path, "/hubs/")):
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Header().Set("Content-Type", "application/json")
			// Polymorphic envelope: data is null (decodes cleanly into any struct or slice).
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":null,"metadata":{"total":0,"limit":20,"offset":0,"has_more":false}}`))
		}
	}))
	defer srv.Close()

	client := api.NewClient("cid_cov", "csec_cov", core.WithBaseURL(srv.URL))
	if err := client.Err(); err != nil {
		t.Fatalf("NewClient error: %v", err)
	}
	ctx := context.Background()

	mustOK := func(label string, err error) {
		t.Helper()
		if err != nil {
			t.Errorf("%s failed: %v", label, err)
		}
	}

	// 1. OAuth 2.0 (2 ops)
	_, err := client.OAuth.GetJWKS(ctx)
	mustOK("OAuth.GetJWKS", err)
	_, err = client.OAuth.IssueToken(ctx, api.IssueOAuthTokenRequest{ClientID: "explicit_oauth_issue_token", ClientSecret: "csec"})
	mustOK("OAuth.IssueToken", err)

	// 2. Orders (6 ops)
	_, err = client.Orders.List(ctx, &api.ListOrdersParams{Limit: 10})
	mustOK("Orders.List", err)
	_, err = client.Orders.Get(ctx, "ord-1", &api.GetOrderParams{Include: []string{"status_history"}})
	mustOK("Orders.Get", err)
	_, err = client.Orders.Acknowledge(ctx, "ord-1")
	mustOK("Orders.Acknowledge", err)
	_, err = client.Orders.UpdatePicking(ctx, "ord-1", "li-1", api.UpdateAdminOrderPickingRequest{Status: "picked"})
	mustOK("Orders.UpdatePicking", err)
	_, err = client.Orders.UpdateStatus(ctx, "ord-1", api.AdminOrderStatusUpdateRequest{Status: "completed"})
	mustOK("Orders.UpdateStatus", err)
	_, err = client.Orders.SummarizeSalesRepCommissions(ctx, &api.SummarizeSalesRepCommissionsParams{From: "2026-12-01", To: "2026-12-11"})
	mustOK("Orders.SummarizeSalesRepCommissions", err)

	// 3. Stock (6 ops)
	_, err = client.Stock.ListLowStock(ctx, "hub-1", &api.ListLowStockParams{Limit: 10})
	mustOK("Stock.ListLowStock", err)
	_, err = client.Stock.ListUnitStock(ctx, "unit-1")
	mustOK("Stock.ListUnitStock", err)
	_, err = client.Stock.ListMovements(ctx, "unit-1", &api.ListStockMovementsParams{Limit: 10})
	mustOK("Stock.ListMovements", err)
	_, err = client.Stock.Adjust(ctx, "var-1", api.AdjustAdminVariantStockRequest{Quantity: 5, Reason: "audit", IdempotencyKey: "k1"})
	mustOK("Stock.Adjust", err)
	_, err = client.Stock.Receive(ctx, "var-1", api.ReceiveAdminVariantStockRequest{Quantity: 10, IdempotencyKey: "k2"})
	mustOK("Stock.Receive", err)
	_, err = client.Stock.Reconcile(ctx, "var-1", api.ReconcileAdminVariantStockRequest{OnHand: 42, IdempotencyKey: "k3"})
	mustOK("Stock.Reconcile", err)

	// 4. External Refs (4 ops)
	_, err = client.ExternalRefs.List(ctx, &api.ListExternalRefsParams{Limit: 10})
	mustOK("ExternalRefs.List", err)
	_, err = client.ExternalRefs.UpsertBatch(ctx, api.UpsertIntegrationExternalRefsRequest{})
	mustOK("ExternalRefs.UpsertBatch", err)
	_, err = client.ExternalRefs.Lookup(ctx, api.LookupIntegrationExternalRefsRequest{})
	mustOK("ExternalRefs.Lookup", err)
	mustOK("ExternalRefs.Delete", client.ExternalRefs.Delete(ctx, "variant", "ext-sku-1"))

	// 5. Clients (3 ops)
	_, err = client.Clients.List(ctx, "hub-1", &api.ListHubClientsParams{Limit: 10})
	mustOK("Clients.List", err)
	_, err = client.Clients.Get(ctx, "hub-1", "usr-1")
	mustOK("Clients.Get", err)
	_, err = client.Clients.ListCustomers(ctx, "hub-1", &api.ListHubCustomersParams{Limit: 10})
	mustOK("Clients.ListCustomers", err)

	// 6. Hub Finance (3 ops)
	_, err = client.Finance.Get(ctx, "hub-1")
	mustOK("Finance.Get", err)
	_, err = client.Finance.ListStatement(ctx, "hub-1", &api.ListStatementParams{Limit: 10})
	mustOK("Finance.ListStatement", err)
	_, err = client.Finance.ExportStatementCSV(ctx, "hub-1", &api.ExportStatementCSVParams{})
	mustOK("Finance.ExportStatementCSV", err)

	// 7. Hubs (3 ops)
	_, err = client.Hubs.List(ctx, &api.ListHubsParams{Limit: 10})
	mustOK("Hubs.List", err)
	_, err = client.Hubs.Get(ctx, "hub-1")
	mustOK("Hubs.Get", err)
	_, err = client.Hubs.GetDashboard(ctx, "hub-1", &api.GetHubDashboardParams{})
	mustOK("Hubs.GetDashboard", err)

	// 8. Settings (17 ops)
	_, err = client.Settings.ListExceptions(ctx, &api.ListSettingsSubresourceParams{HubID: "hub-1"})
	mustOK("Settings.ListExceptions", err)
	_, err = client.Settings.GetException(ctx, "exc-1")
	mustOK("Settings.GetException", err)
	_, err = client.Settings.UpdateException(ctx, "exc-1", api.AdminHubSettingsException{})
	mustOK("Settings.UpdateException", err)
	_, err = client.Settings.ListMethods(ctx, &api.ListSettingsSubresourceParams{HubID: "hub-1"})
	mustOK("Settings.ListMethods", err)
	_, err = client.Settings.GetMethod(ctx, "meth-1")
	mustOK("Settings.GetMethod", err)
	_, err = client.Settings.UpdateMethod(ctx, "meth-1", api.AdminHubSettingsMethod{})
	mustOK("Settings.UpdateMethod", err)
	_, err = client.Settings.ListWindows(ctx, &api.ListSettingsSubresourceParams{HubID: "hub-1"})
	mustOK("Settings.ListWindows", err)
	_, err = client.Settings.GetWindow(ctx, "win-1")
	mustOK("Settings.GetWindow", err)
	_, err = client.Settings.UpdateWindow(ctx, "win-1", api.AdminHubSettingsWindow{})
	mustOK("Settings.UpdateWindow", err)
	_, err = client.Settings.Get(ctx, "hub-1", &api.GetHubSettingsParams{})
	mustOK("Settings.Get", err)
	_, err = client.Settings.Update(ctx, "hub-1", api.UpdateAdminHubSettingsRequest{})
	mustOK("Settings.Update", err)
	_, err = client.Settings.ReplaceAvailability(ctx, "hub-1", &api.ReplaceHubAvailabilityParams{Kind: "delivery"}, api.ReplaceAdminHubAvailabilityRequest{})
	mustOK("Settings.ReplaceAvailability", err)
	_, err = client.Settings.ReplaceFulfillmentMethods(ctx, "hub-1", &api.ReplaceHubMethodsParams{Kind: "delivery"}, api.ReplaceAdminHubFulfillmentMethodsRequest{})
	mustOK("Settings.ReplaceFulfillmentMethods", err)
	_, err = client.Settings.GetWorkArea(ctx, "hub-1")
	mustOK("Settings.GetWorkArea", err)
	_, err = client.Settings.SaveWorkArea(ctx, "hub-1", api.SaveAdminHubWorkAreaRequest{})
	mustOK("Settings.SaveWorkArea", err)
	_, err = client.Settings.DeleteWorkArea(ctx, "hub-1", &api.DeleteWorkAreaParams{Version: core.Ptr(int64(1))})
	mustOK("Settings.DeleteWorkArea", err)
	_, err = client.Settings.ListWorkAreaCities(ctx, "hub-1")
	mustOK("Settings.ListWorkAreaCities", err)

	// 9. Fulfillments (14 ops)
	_, err = client.Fulfillments.List(ctx, &api.ListFulfillmentsParams{Limit: 10})
	mustOK("Fulfillments.List", err)
	_, err = client.Fulfillments.GetCurrentByAssignee(ctx, "usr-1")
	mustOK("Fulfillments.GetCurrentByAssignee", err)
	_, err = client.Fulfillments.CountByStatus(ctx, &api.ListFulfillmentsParams{})
	mustOK("Fulfillments.CountByStatus", err)
	_, err = client.Fulfillments.Get(ctx, "ful-1", &api.GetFulfillmentParams{})
	mustOK("Fulfillments.Get", err)
	_, err = client.Fulfillments.Advance(ctx, "ful-1", api.AdvanceAdminFulfillmentRequest{})
	mustOK("Fulfillments.Advance", err)
	_, err = client.Fulfillments.MoveBooking(ctx, "ful-1", api.MoveAdminBookingRequest{})
	mustOK("Fulfillments.MoveBooking", err)
	_, err = client.Fulfillments.Assign(ctx, "ful-1", api.AssignAdminFulfillmentRequest{})
	mustOK("Fulfillments.Assign", err)
	_, err = client.Fulfillments.SetEstimatedDelivery(ctx, "ful-1", api.SetAdminFulfillmentEstimatedDeliveryRequest{
		EstimatedDelivery: time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC),
	})
	mustOK("Fulfillments.SetEstimatedDelivery", err)
	_, err = client.Fulfillments.RescheduleDelivery(ctx, "ful-1", api.RescheduleAdminDeliveryRequest{})
	mustOK("Fulfillments.RescheduleDelivery", err)
	_, err = client.Fulfillments.FindRescheduleSlots(ctx, "ful-1", &api.FindRescheduleSlotsParams{})
	mustOK("Fulfillments.FindRescheduleSlots", err)
	_, err = client.Fulfillments.RescheduleBooking(ctx, "ful-1", api.RescheduleAdminBookingRequest{})
	mustOK("Fulfillments.RescheduleBooking", err)
	_, err = client.Fulfillments.FindBookingStartTimes(ctx, "ful-1", &api.FindBookingStartTimesParams{})
	mustOK("Fulfillments.FindBookingStartTimes", err)
	_, err = client.Fulfillments.UpdateStatus(ctx, "ful-1", api.AdminFulfillmentStatusUpdateRequest{})
	mustOK("Fulfillments.UpdateStatus", err)
	_, err = client.Fulfillments.GetHubAgenda(ctx, "hub-1", &api.GetHubAgendaParams{Date: "2026-12-11"})
	mustOK("Fulfillments.GetHubAgenda", err)

	// 10. Agendas (5 ops)
	_, err = client.Agendas.Get(ctx, "ag-1")
	mustOK("Agendas.Get", err)
	_, err = client.Agendas.Update(ctx, "ag-1", api.UpdateAdminAgendaRequest{})
	mustOK("Agendas.Update", err)
	_, err = client.Agendas.ReplaceAvailability(ctx, "ag-1", api.ReplaceAdminAgendaHoursRequest{})
	mustOK("Agendas.ReplaceAvailability", err)
	_, err = client.Agendas.ListForHub(ctx, "hub-1", &api.ListHubAgendasParams{Statuses: []string{"active"}})
	mustOK("Agendas.ListForHub", err)
	_, err = client.Agendas.SummarizeAttendantCommissions(ctx, &api.SummarizeAttendantCommissionsParams{})
	mustOK("Agendas.SummarizeAttendantCommissions", err)

	// 11. Catalog & Media (60 ops)
	// Categories (2)
	_, err = client.Catalog.Categories.List(ctx, &api.ListCategoriesParams{Limit: 10})
	mustOK("Catalog.Categories.List", err)
	_, err = client.Catalog.Categories.Get(ctx, "cat-1")
	mustOK("Catalog.Categories.Get", err)

	// ContentCategories (3)
	_, err = client.Catalog.ContentCategories.List(ctx, &api.ListContentCategoriesParams{Limit: 10})
	mustOK("Catalog.ContentCategories.List", err)
	_, err = client.Catalog.ContentCategories.Get(ctx, "cc-1")
	mustOK("Catalog.ContentCategories.Get", err)
	_, err = client.Catalog.ContentCategories.ListProperties(ctx, "cc-1", &api.GetContentCategoryPropertiesParams{})
	mustOK("Catalog.ContentCategories.ListProperties", err)

	// Properties (6)
	_, err = client.Catalog.Properties.List(ctx, &api.ListPropertiesParams{Limit: 10})
	mustOK("Catalog.Properties.List", err)
	_, err = client.Catalog.Properties.Resolve(ctx, api.ResolveAdminPropertyRequest{})
	mustOK("Catalog.Properties.Resolve", err)
	_, err = client.Catalog.Properties.Get(ctx, "prop-1", &api.GetPropertyParams{})
	mustOK("Catalog.Properties.Get", err)
	_, err = client.Catalog.Properties.GetMainColor(ctx, "prop-1", &api.GetPropertyMainColorParams{Hex: "#FF0000"})
	mustOK("Catalog.Properties.GetMainColor", err)
	_, err = client.Catalog.Properties.ListValues(ctx, "prop-1", &api.ListPropertyValuesParams{Limit: 10})
	mustOK("Catalog.Properties.ListValues", err)
	_, err = client.Catalog.Properties.ResolveValue(ctx, "prop-1", api.ResolveAdminPropertyValueRequest{})
	mustOK("Catalog.Properties.ResolveValue", err)

	// Templates (2)
	_, err = client.Catalog.Templates.List(ctx, &api.ListTemplatesParams{Limit: 10})
	mustOK("Catalog.Templates.List", err)
	_, err = client.Catalog.Templates.Get(ctx, "tmpl-1")
	mustOK("Catalog.Templates.Get", err)

	// OrgUnits (14)
	_, err = client.Catalog.OrgUnits.PublishToHub(ctx, "org-1", "hub-1", api.PublishAdminOrgUnitsToHubRequest{})
	mustOK("Catalog.OrgUnits.PublishToHub", err)
	_, err = client.Catalog.OrgUnits.List(ctx, "org-1", &api.ListOrgUnitsParams{Limit: 10})
	mustOK("Catalog.OrgUnits.List", err)
	_, err = client.Catalog.OrgUnits.Create(ctx, "org-1", api.CreateAdminOrgUnitRequest{})
	mustOK("Catalog.OrgUnits.Create", err)
	_, err = client.Catalog.OrgUnits.PromoteHubUnit(ctx, "org-1", api.PromoteAdminHubUnitRequest{})
	mustOK("Catalog.OrgUnits.PromoteHubUnit", err)
	_, err = client.Catalog.OrgUnits.Get(ctx, "org-1", "ou-1")
	mustOK("Catalog.OrgUnits.Get", err)
	_, err = client.Catalog.OrgUnits.Update(ctx, "org-1", "ou-1", api.UpdateAdminOrgUnitRequest{})
	mustOK("Catalog.OrgUnits.Update", err)
	mustOK("Catalog.OrgUnits.Delete", client.Catalog.OrgUnits.Delete(ctx, "org-1", "ou-1"))
	_, err = client.Catalog.OrgUnits.ListHubs(ctx, "org-1", "ou-1")
	mustOK("Catalog.OrgUnits.ListHubs", err)
	_, err = client.Catalog.OrgUnits.PublishToHubs(ctx, "org-1", "ou-1", api.PublishAdminOrgUnitToHubsRequest{})
	mustOK("Catalog.OrgUnits.PublishToHubs", err)
	_, err = client.Catalog.OrgUnits.SetHubs(ctx, "org-1", "ou-1", api.SetAdminOrgUnitHubsRequest{})
	mustOK("Catalog.OrgUnits.SetHubs", err)
	_, err = client.Catalog.OrgUnits.UnpublishFromHub(ctx, "org-1", "ou-1", "hub-1")
	mustOK("Catalog.OrgUnits.UnpublishFromHub", err)
	_, err = client.Catalog.OrgUnits.LinkHubUnit(ctx, "org-1", "ou-1", api.LinkAdminHubUnitRequest{})
	mustOK("Catalog.OrgUnits.LinkHubUnit", err)
	_, err = client.Catalog.OrgUnits.PreviewLinkHubUnit(ctx, "org-1", "ou-1", api.PreviewAdminLinkHubUnitRequest{})
	mustOK("Catalog.OrgUnits.PreviewLinkHubUnit", err)
	_, err = client.Catalog.OrgUnits.ReplaceVariants(ctx, "org-1", "ou-1", api.ReplaceAdminOrgUnitVariantsRequest{})
	mustOK("Catalog.OrgUnits.ReplaceVariants", err)

	// Units (9)
	_, err = client.Catalog.Units.List(ctx, &api.ListUnitsParams{Limit: 10})
	mustOK("Catalog.Units.List", err)
	_, err = client.Catalog.Units.Create(ctx, api.CreateAdminUnitRequest{})
	mustOK("Catalog.Units.Create", err)
	_, err = client.Catalog.Units.Get(ctx, "unit-1")
	mustOK("Catalog.Units.Get", err)
	_, err = client.Catalog.Units.Update(ctx, "unit-1", api.UpdateAdminUnitRequest{})
	mustOK("Catalog.Units.Update", err)
	mustOK("Catalog.Units.Delete", client.Catalog.Units.Delete(ctx, "unit-1"))
	_, err = client.Catalog.Units.UpdateHubOffer(ctx, "unit-1", api.UpdateAdminHubOfferRequest{})
	mustOK("Catalog.Units.UpdateHubOffer", err)
	_, err = client.Catalog.Units.UpdateSlug(ctx, "unit-1", api.UpdateAdminSlugRequest{})
	mustOK("Catalog.Units.UpdateSlug", err)
	_, err = client.Catalog.Units.CheckSlugAvailability(ctx, "unit-1", &api.CheckSlugAvailabilityParams{Slug: "cafe"})
	mustOK("Catalog.Units.CheckSlugAvailability", err)
	_, err = client.Catalog.Units.ReplaceVariants(ctx, "unit-1", api.ReplaceAdminUnitVariantsRequest{})
	mustOK("Catalog.Units.ReplaceVariants", err)

	// UnitFulfillmentSettings (4)
	_, err = client.Catalog.UnitFulfillmentSettings.Get(ctx, "unit-1")
	mustOK("Catalog.UnitFulfillmentSettings.Get", err)
	_, err = client.Catalog.UnitFulfillmentSettings.Update(ctx, "unit-1", api.AdminUnitFulfillmentSettings{})
	mustOK("Catalog.UnitFulfillmentSettings.Update", err)
	_, err = client.Catalog.UnitFulfillmentSettings.Delete(ctx, "unit-1")
	mustOK("Catalog.UnitFulfillmentSettings.Delete", err)
	_, err = client.Catalog.UnitFulfillmentSettings.ListCapacityConflicts(ctx, "unit-1", &api.ListCapacityConflictsParams{Capacity: core.Ptr(int64(2))})
	mustOK("Catalog.UnitFulfillmentSettings.ListCapacityConflicts", err)

	// Variants (6)
	_, err = client.Catalog.Variants.List(ctx, &api.ListVariantsParams{Limit: 10})
	mustOK("Catalog.Variants.List", err)
	_, err = client.Catalog.Variants.Create(ctx, api.CreateAdminVariantRequest{})
	mustOK("Catalog.Variants.Create", err)
	_, err = client.Catalog.Variants.Get(ctx, "var-1")
	mustOK("Catalog.Variants.Get", err)
	_, err = client.Catalog.Variants.Update(ctx, "var-1", api.UpdateAdminVariantRequest{})
	mustOK("Catalog.Variants.Update", err)
	mustOK("Catalog.Variants.Delete", client.Catalog.Variants.Delete(ctx, "var-1"))
	_, err = client.Catalog.Variants.SetDefault(ctx, "var-1")
	mustOK("Catalog.Variants.SetDefault", err)

	// Prices (4)
	_, err = client.Catalog.Prices.List(ctx, &api.ListPricesParams{Limit: 10})
	mustOK("Catalog.Prices.List", err)
	_, err = client.Catalog.Prices.Create(ctx, api.CreateAdminPriceRequest{})
	mustOK("Catalog.Prices.Create", err)
	_, err = client.Catalog.Prices.Get(ctx, "price-1")
	mustOK("Catalog.Prices.Get", err)
	_, err = client.Catalog.Prices.Update(ctx, "price-1", api.UpdateAdminPriceRequest{})
	mustOK("Catalog.Prices.Update", err)

	// Media (10)
	_, err = client.Catalog.Media.List(ctx, &api.ListEntitiesMediaParams{EntityType: "unit", EntityIDs: []string{"unit-1"}})
	mustOK("Catalog.Media.List", err)
	_, err = client.Catalog.Media.ListForEntity(ctx, "unit", "unit-1", &api.ListEntityMediaParams{Limit: 10})
	mustOK("Catalog.Media.ListForEntity", err)
	mustOK("Catalog.Media.BulkDeleteForEntity", client.Catalog.Media.BulkDeleteForEntity(ctx, "unit", "unit-1"))
	_, err = client.Catalog.Media.Register(ctx, "unit", "unit-1", api.UploadAdminEntityMediaRequest{UploadKey: "uk-1", Filename: "a.jpg"})
	mustOK("Catalog.Media.Register", err)
	_, err = client.Catalog.Media.RegisterBatch(ctx, "unit", "unit-1", api.UploadAdminEntityMediaBatchRequest{})
	mustOK("Catalog.Media.RegisterBatch", err)
	mustOK("Catalog.Media.Reorder", client.Catalog.Media.Reorder(ctx, "unit", "unit-1", []api.ReorderMediaItem{{ID: "m1", DisplayOrder: 0}}))
	_, err = client.Catalog.Media.CreateUpload(ctx, "unit", "unit-1", api.CreateAdminMediaUploadRequest{Filename: "a.jpg", FileSize: 2048})
	mustOK("Catalog.Media.CreateUpload", err)
	_, err = client.Catalog.Media.CreateUploadsBatch(ctx, "unit", "unit-1", api.CreateAdminMediaUploadsRequest{})
	mustOK("Catalog.Media.CreateUploadsBatch", err)
	mustOK("Catalog.Media.Delete", client.Catalog.Media.Delete(ctx, "med-1"))
	_, err = client.Catalog.Media.Update(ctx, "med-1", api.UpdateAdminMediaRequest{})
	mustOK("Catalog.Media.Update", err)

	// Assert 100% coverage with zero uncovered or unmatched routes.
	mu.Lock()
	defer mu.Unlock()

	if len(unmatched) > 0 {
		t.Fatalf("SDK invoked routes not present in OpenAPI spec: %v", unmatched)
	}

	var missing []string
	for route, opID := range expectedOps {
		if covered[route] == 0 {
			missing = append(missing, route+" ("+opID+")")
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("missing %d/%d OpenAPI operations in api client:\n%s", len(missing), len(expectedOps), strings.Join(missing, "\n"))
	}

	if !explicitOAuthIssueTokenHit {
		t.Fatal("OAuth.IssueToken explicit call was not recorded on POST /oauth/token")
	}

	if len(covered) != len(expectedOps) {
		t.Fatalf("covered %d operations, want %d", len(covered), len(expectedOps))
	}
}
