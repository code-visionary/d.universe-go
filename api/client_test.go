package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/code-visionary/d.universe-go/api"
	"github.com/code-visionary/d.universe-go/core"
)

func TestOrdersPaginationAndQuerySerialization(t *testing.T) {
	var pageCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok_orders",
				"token_type":   "Bearer",
				"expires_in":   900,
			})
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok_orders" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/v1/orders" {
			pageCalls.Add(1)
			q := r.URL.Query()
			if statuses := q["status"]; len(statuses) != 2 || statuses[0] != "completed" || statuses[1] != "processing" {
				t.Errorf("unexpected repeated status params: %v", statuses)
			}
			if q.Get("acknowledged") != "false" {
				t.Errorf("acknowledged = %q, want false", q.Get("acknowledged"))
			}
			w.Header().Set("Content-Type", "application/json")
			if q.Get("offset") == "" || q.Get("offset") == "0" {
				_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"ord-1","status":"completed"},{"id":"ord-2","status":"processing"}],"metadata":{"total":3,"limit":2,"offset":0,"has_more":true}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"ord-3","status":"completed"}],"metadata":{"total":3,"limit":2,"offset":2,"has_more":false}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))
	orders, err := core.Collect(client.Orders.All(context.Background(), &api.ListOrdersParams{
		Limit:        2,
		Statuses:     []string{"completed", "processing"},
		Acknowledged: core.Ptr(false),
	}))
	if err != nil {
		t.Fatalf("Orders.All failed: %v", err)
	}
	if len(orders) != 3 || orders[0].ID != "ord-1" || orders[2].ID != "ord-3" {
		t.Fatalf("unexpected orders: %+v", orders)
	}
	if pageCalls.Load() != 2 {
		t.Errorf("expected 2 page calls, got %d", pageCalls.Load())
	}
}

func TestStockReconcileIdempotencyAndConflictEnvelope(t *testing.T) {
	t.Run("retries on 503 when IdempotencyKey is set", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/token" {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_stk", "token_type": "Bearer", "expires_in": 900})
				return
			}
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{"variant_id":"var-1","on_hand":50,"held":2,"available":48}}`))
		}))
		defer srv.Close()

		client := api.NewClient("cid", "csec",
			core.WithBaseURL(srv.URL),
			core.WithMaxRetries(2),
			core.WithBaseBackoff(time.Millisecond),
		)
		bal, err := client.Stock.Reconcile(context.Background(), "var-1", api.ReconcileAdminVariantStockRequest{
			OnHand:         50,
			IdempotencyKey: "erp-sync-2026-12-11-001",
		})
		if err != nil {
			t.Fatalf("Stock.Reconcile failed: %v", err)
		}
		if bal.OnHand != 50 || bal.Available != 48 {
			t.Errorf("unexpected stock balance: %+v", bal)
		}
		if calls.Load() != 2 {
			t.Errorf("expected 2 attempts with idempotency_key, got %d", calls.Load())
		}
	})

	t.Run("does NOT retry when IdempotencyKey is empty", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/token" {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_stk", "token_type": "Bearer", "expires_in": 900})
				return
			}
			calls.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		client := api.NewClient("cid", "csec",
			core.WithBaseURL(srv.URL),
			core.WithMaxRetries(3),
			core.WithBaseBackoff(time.Millisecond),
		)
		_, err := client.Stock.Reconcile(context.Background(), "var-1", api.ReconcileAdminVariantStockRequest{
			OnHand: 50,
		})
		if !errors.Is(err, core.ErrServer) {
			t.Fatalf("expected core.ErrServer, got %v", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("expected 1 attempt without idempotency_key, got %d", calls.Load())
		}
	})

	t.Run("maps 409 STOCK_MOVEMENT_KEY_CONFLICT to core.ErrConflict + api.ErrorKey", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/token" {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_stk", "token_type": "Bearer", "expires_in": 900})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Request-Id", "req-conflict-1")
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"code":409,"message":"conflict","data":{"error":"different payload for same idempotency_key","code":409,"key":"STOCK_MOVEMENT_KEY_CONFLICT"}}`))
		}))
		defer srv.Close()

		client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))
		_, err := client.Stock.Reconcile(context.Background(), "var-1", api.ReconcileAdminVariantStockRequest{
			OnHand:         99,
			IdempotencyKey: "dup-key",
		})
		if !errors.Is(err, core.ErrConflict) {
			t.Fatalf("expected core.ErrConflict, got %v", err)
		}
		var apiErr *core.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *core.APIError, got %T", err)
		}
		if api.ErrorKey(apiErr.Key) != api.ErrorKeyStockMovementKeyConflict {
			t.Errorf("Key = %q, want %q", apiErr.Key, api.ErrorKeyStockMovementKeyConflict)
		}
		if apiErr.RequestID != "req-conflict-1" {
			t.Errorf("RequestID = %q", apiErr.RequestID)
		}
	})
}

func TestMediaSignedUploadFlowAndMultipartUpload(t *testing.T) {
	var uploadedBytes []byte
	var storageGotAuth string

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/oauth/token":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_med", "token_type": "Bearer", "expires_in": 900})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/media/entity/unit/unit-1/uploads":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    201,
				"message": "created",
				"data": map[string]any{
					"upload_key": "uploads/unit-1/hero.png",
					"upload_url": srvURL + "/gcs-upload/hero.png",
					"method":     "PUT",
					"headers": map[string]string{
						"Content-Type":     "image/png",
						"x-goog-meta-test": "1",
					},
					"expires_at": "2026-12-11T13:00:00Z",
				},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/gcs-upload/hero.png":
			storageGotAuth = r.Header.Get("Authorization")
			if r.Header.Get("x-goog-meta-test") != "1" {
				t.Errorf("missing signed header x-goog-meta-test")
			}
			uploadedBytes, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/media/entity/unit/unit-1":
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if err != nil {
					t.Errorf("bad multipart header: %v", err)
				}
				mr := multipart.NewReader(r.Body, params["boundary"])
				foundFile := false
				for {
					p, err := mr.NextPart()
					if errors.Is(err, io.EOF) {
						break
					}
					if err != nil {
						t.Errorf("multipart NextPart: %v", err)
						break
					}
					if p.FormName() == "file" && p.FileName() == "multi.jpg" {
						foundFile = true
					}
				}
				if !foundFile {
					t.Errorf("expected multipart file multi.jpg")
				}
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"code":201,"message":"created","data":{"id":"med-42","filename":"hero.png"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))

	// 1. Complete 3-step presigned upload flow.
	media, err := client.Catalog.Media.UploadFile(context.Background(), "unit", "unit-1", api.UploadFileParams{
		Filename:    "hero.png",
		ContentType: "image/png",
		Content:     []byte("BINARY_PNG_BYTES"),
		Category:    core.Ptr("primary"),
		IsPrimary:   core.Ptr(true),
	})
	if err != nil {
		t.Fatalf("Media.UploadFile failed: %v", err)
	}
	if media.ID != "med-42" {
		t.Errorf("media.ID = %q, want med-42", media.ID)
	}
	if string(uploadedBytes) != "BINARY_PNG_BYTES" {
		t.Errorf("storage received %q, want BINARY_PNG_BYTES", string(uploadedBytes))
	}
	if storageGotAuth != "" {
		t.Errorf("presigned storage upload must NOT leak Bearer Authorization header, got %q", storageGotAuth)
	}

	// 2. Multipart upload helper.
	mpMedia, err := client.Catalog.Media.UploadMultipart(context.Background(), "unit", "unit-1", &core.MultipartBody{
		Fields: map[string]string{"category": "gallery"},
		Files:  []core.MultipartFile{{FieldName: "file", FileName: "multi.jpg", ContentType: "image/jpeg", Content: []byte("JPG")}},
	})
	if err != nil {
		t.Fatalf("Media.UploadMultipart failed: %v", err)
	}
	if mpMedia.ID != "med-42" {
		t.Errorf("mpMedia.ID = %q, want med-42", mpMedia.ID)
	}
}

func TestFinanceCSVExportDoRawAndValidationGuards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_fin", "token_type": "Bearer", "expires_in": 900})
		case "/api/v1/hubs/hub-1/finance/statement.csv":
			if r.Header.Get("Accept") != "text/csv" {
				t.Errorf("Accept = %q, want text/csv", r.Header.Get("Accept"))
			}
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			_, _ = w.Write([]byte("\xef\xbb\xbfdata;valor\r\n2026-12-11;150,00\r\n"))
		case "/api/v1/custom-future-endpoint":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"future":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))

	csvBytes, err := client.Finance.ExportStatementCSV(context.Background(), "hub-1", &api.ExportStatementCSVParams{
		From: "2026-12-01T00:00:00Z",
		To:   "2026-12-12T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("ExportStatementCSV failed: %v", err)
	}
	if !strings.Contains(string(csvBytes), "2026-12-11;150,00") {
		t.Errorf("unexpected CSV bytes: %q", string(csvBytes))
	}

	// DoRaw escape hatch.
	resp, err := client.DoRaw(context.Background(), core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/custom-future-endpoint",
	})
	if err != nil {
		t.Fatalf("DoRaw failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK || string(resp.Body) != `{"future":true}` {
		t.Errorf("unexpected DoRaw response: status=%d body=%q", resp.StatusCode, string(resp.Body))
	}

	// Empty path segment validation.
	if _, err := client.Orders.Get(context.Background(), "", nil); !errors.Is(err, api.ErrInvalidArgument) {
		t.Errorf("empty order ID err = %v, want api.ErrInvalidArgument", err)
	}

	// Deferred config error on NewClient (no panic).
	badClient := api.NewClient("cid", "csec", core.WithEnvironment("invalid-env"))
	if !errors.Is(badClient.Err(), core.ErrInvalidConfig) {
		t.Errorf("badClient.Err() = %v, want core.ErrInvalidConfig", badClient.Err())
	}
	if _, err := badClient.Hubs.List(context.Background(), nil); !errors.Is(err, core.ErrInvalidConfig) {
		t.Errorf("badClient.Hubs.List err = %v, want core.ErrInvalidConfig", err)
	}

	// OAuth secret & token redaction.
	reqStr := api.IssueOAuthTokenRequest{ClientID: "c1", ClientSecret: "top_secret_val"}.String()
	if strings.Contains(reqStr, "top_secret_val") {
		t.Errorf("IssueOAuthTokenRequest.String() leaked secret: %s", reqStr)
	}
	respStr := api.OAuthTokenResponse{AccessToken: "jwt_secret_val", TokenType: "Bearer"}.String()
	if strings.Contains(respStr, "jwt_secret_val") {
		t.Errorf("OAuthTokenResponse.String() leaked token: %s", respStr)
	}
}

func TestExternalRefsFulfillmentsAgendasClientsAndOAuthContracts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/oauth/token":
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			if r.PostForm.Get("grant_type") != "client_credentials" {
				t.Errorf("grant_type = %q", r.PostForm.Get("grant_type"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok_contract",
				"token_type":   "Bearer",
				"expires_in":   900,
				"scope":        r.PostForm.Get("scope"),
			})
		case r.Method == http.MethodGet && r.URL.Path == "/.well-known/jwks.json":
			if r.Header.Get("Authorization") != "" {
				t.Errorf("JWKS should be unauthenticated, got Authorization=%q", r.Header.Get("Authorization"))
			}
			_, _ = w.Write([]byte(`{"keys":[{"kty":"OKP","crv":"Ed25519","use":"sig","alg":"EdDSA","kid":"k1","x":"abc"}]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/integrations/current/external-refs":
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"ref-1","entity_type":"variant","internal_id":"var-1","external_id":"SKU-1"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/hubs/hub-1/agendas":
			if got := r.URL.Query().Get("status"); got != "active,paused" {
				t.Errorf("agendas status CSV = %q, want active,paused", got)
			}
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"ag-1","name":"Main"}],"metadata":{"total":1,"limit":20,"offset":0,"has_more":false}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/fulfillments":
			if kinds := r.URL.Query()["kind"]; len(kinds) != 2 {
				t.Errorf("fulfillments kind = %v, want 2 items", kinds)
			}
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"ful-1","kind":"delivery"}],"metadata":{"total":1,"limit":20,"offset":0,"has_more":false}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/hubs/hub-1/clients":
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"began":"purchase","user":{"id":"usr-1"}}],"metadata":{"total":1,"limit":20,"offset":0,"has_more":false}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/settings/hub-1":
			if got := r.URL.Query().Get("include"); got != "methods,windows" {
				t.Errorf("settings include = %q, want methods,windows", got)
			}
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{"hub_id":"hub-1"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))

	// OAuth public endpoints.
	jwks, err := client.OAuth.GetJWKS(ctx)
	if err != nil || len(jwks.Keys) != 1 || jwks.Keys[0].Kid != "k1" {
		t.Fatalf("GetJWKS = (%+v, %v)", jwks, err)
	}
	tok, err := client.OAuth.IssueToken(ctx, api.IssueOAuthTokenRequest{
		ClientID:     "cid",
		ClientSecret: "csec",
		Scope:        "read:orders",
	})
	if err != nil || tok.AccessToken != "tok_contract" || tok.Scope != "read:orders" {
		t.Fatalf("IssueToken = (%+v, %v)", tok, err)
	}

	// ExternalRefs UpsertBatch.
	refs, err := client.ExternalRefs.UpsertBatch(ctx, api.UpsertIntegrationExternalRefsRequest{
		Items: []api.UpsertIntegrationExternalRefItem{{EntityType: "variant", InternalID: "var-1", ExternalID: "SKU-1"}},
	})
	if err != nil || len(refs) != 1 || refs[0].ExternalID != "SKU-1" || refs[0].InternalID != "var-1" {
		t.Fatalf("UpsertBatch = (%+v, %v)", refs, err)
	}

	// Agendas CSV query & AllForHub iterator.
	agendas, err := core.Collect(client.Agendas.AllForHub(ctx, "hub-1", &api.ListHubAgendasParams{
		Statuses: []string{"active", "paused"},
	}))
	if err != nil || len(agendas) != 1 || agendas[0].ID != "ag-1" {
		t.Fatalf("Agendas.AllForHub = (%+v, %v)", agendas, err)
	}

	// Fulfillments repeated query & All iterator.
	fuls, err := core.Collect(client.Fulfillments.All(ctx, &api.ListFulfillmentsParams{
		Kinds: []string{"delivery", "booking"},
	}))
	if err != nil || len(fuls) != 1 || fuls[0].ID != "ful-1" {
		t.Fatalf("Fulfillments.All = (%+v, %v)", fuls, err)
	}

	// Clients All iterator.
	clients, err := core.Collect(client.Clients.All(ctx, "hub-1", nil))
	if err != nil || len(clients) != 1 || clients[0].User.ID != "usr-1" || clients[0].Began != "purchase" {
		t.Fatalf("Clients.All = (%+v, %v)", clients, err)
	}

	// Settings include CSV.
	settings, err := client.Settings.Get(ctx, "hub-1", &api.GetHubSettingsParams{
		Include: []string{"methods", "windows"},
	})
	if err != nil || settings == nil {
		t.Fatalf("Settings.Get = (%+v, %v)", settings, err)
	}
}
