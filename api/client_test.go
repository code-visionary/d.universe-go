package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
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

func TestMediaSignedUploadFlowAndValidation(t *testing.T) {
	var uploadedBytes []byte
	var storageGotAuth string
	var storageGotAccept string
	var reorderBody string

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
						"Accept":           "application/vnd.signed+json",
						"x-goog-meta-test": "1",
					},
					"expires_at": "2026-12-11T13:00:00Z",
				},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/gcs-upload/hero.png":
			storageGotAuth = r.Header.Get("Authorization")
			storageGotAccept = r.Header.Get("Accept")
			if r.Header.Get("x-goog-meta-test") != "1" {
				t.Errorf("missing signed header x-goog-meta-test")
			}
			uploadedBytes, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/media/entity/unit/unit-1":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"code":201,"message":"created","data":{"id":"med-42","filename":"hero.png"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/media/entity/unit/unit-1/reorder":
			b, _ := io.ReadAll(r.Body)
			reorderBody = string(b)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/custom-multipart":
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
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))

	// 1. Complete 3-step presigned upload flow preserving signed Accept header verbatim.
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
	if storageGotAccept != "application/vnd.signed+json" {
		t.Errorf("signed Accept header clobbered: got %q, want application/vnd.signed+json", storageGotAccept)
	}

	// 2. UploadBytes rejects empty or relative upload URLs and handles whitespace method.
	for _, badURL := range []string{"", "/relative/path", "ftp://example.com/file"} {
		if err := client.Catalog.Media.UploadBytes(context.Background(), api.AdminMediaUpload{
			UploadURL: badURL,
			Method:    "   ",
		}, []byte("x")); !errors.Is(err, api.ErrInvalidArgument) {
			t.Errorf("UploadBytes(%q) err = %v, want api.ErrInvalidArgument", badURL, err)
		}
	}
	if err := client.Catalog.Media.UploadBytes(context.Background(), api.AdminMediaUpload{
		UploadURL: srv.URL + "/gcs-upload/hero.png",
		Method:    "   ",
		Headers:   map[string]string{"x-goog-meta-test": "1"},
	}, []byte("WHITESPACE_METHOD_PUT")); err != nil {
		t.Fatalf("UploadBytes with whitespace method should default to PUT, got: %v", err)
	}

	// 3. Reorder normalizes nil slice to [] instead of JSON null.
	if err := client.Catalog.Media.Reorder(context.Background(), "unit", "unit-1", nil); err != nil {
		t.Fatalf("Media.Reorder(nil) failed: %v", err)
	}
	if strings.TrimSpace(reorderBody) != "[]" {
		t.Errorf("Media.Reorder(nil) body = %q, want []", reorderBody)
	}

	// 4. Multipart uploads on custom routes work via core.MultipartBody + client.DoRaw.
	if _, err := client.DoRaw(context.Background(), core.Request{
		Method: http.MethodPost,
		Path:   "/custom-multipart",
		Body: &core.MultipartBody{
			Fields: map[string]string{"category": "gallery"},
			Files:  []core.MultipartFile{{FieldName: "file", FileName: "multi.jpg", ContentType: "image/jpeg", Content: []byte("JPG")}},
		},
	}); err != nil {
		t.Fatalf("DoRaw multipart failed: %v", err)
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

	// Empty and dot-segment path validation (prevents URL path traversal).
	for _, badSeg := range []string{"", "   ", ".", ".."} {
		if _, err := client.Orders.Get(context.Background(), badSeg, nil); !errors.Is(err, api.ErrInvalidArgument) {
			t.Errorf("Orders.Get(%q) err = %v, want api.ErrInvalidArgument", badSeg, err)
		}
		if err := client.ExternalRefs.Delete(context.Background(), "variant", badSeg); !errors.Is(err, api.ErrInvalidArgument) {
			t.Errorf("ExternalRefs.Delete(variant, %q) err = %v, want api.ErrInvalidArgument", badSeg, err)
		}
	}

	// Deferred config error on NewClient (no panic).
	badClient := api.NewClient("cid", "csec", core.WithEnvironment("invalid-env"))
	if !errors.Is(badClient.Err(), core.ErrInvalidConfig) {
		t.Errorf("badClient.Err() = %v, want core.ErrInvalidConfig", badClient.Err())
	}
	if _, err := badClient.Hubs.List(context.Background(), nil); !errors.Is(err, core.ErrInvalidConfig) {
		t.Errorf("badClient.Hubs.List err = %v, want core.ErrInvalidConfig", err)
	}

	// OAuth secret & token redaction across String(), %#v (GoString), and slog JSON logging.
	oauthReq := api.IssueOAuthTokenRequest{ClientID: "c1", ClientSecret: "top_secret_val"}
	oauthResp := api.OAuthTokenResponse{AccessToken: "jwt_secret_val", TokenType: "Bearer", ExpiresIn: 900}
	var slogBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&slogBuf, nil))
	logger.Info("oauth", "req", oauthReq, "resp", oauthResp)

	for _, rendered := range []string{
		oauthReq.String(),
		fmt.Sprintf("%#v", oauthReq),
		oauthResp.String(),
		fmt.Sprintf("%#v", oauthResp),
		slogBuf.String(),
	} {
		if strings.Contains(rendered, "top_secret_val") || strings.Contains(rendered, "jwt_secret_val") {
			t.Errorf("secret leaked in formatted/logged output: %s", rendered)
		}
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

func TestIteratorSnapshotsParamsHonorsInitialOffsetAndUnitsHubIDs(t *testing.T) {
	var seenOffsets []string
	var seenHubIDs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_it", "token_type": "Bearer", "expires_in": 900})
		case "/api/v1/units":
			q := r.URL.Query()
			seenOffsets = append(seenOffsets, q.Get("offset"))
			seenHubIDs = q["hub_id"]
			if q.Get("query") != "coffee" {
				t.Errorf("mutated params leaked into iterator: query=%q, want coffee", q.Get("query"))
			}
			if q.Get("offset") == "10" {
				_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"u1"},{"id":"u2"}],"metadata":{"total":13,"limit":2,"offset":10,"has_more":true}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":[{"id":"u3"}],"metadata":{"total":13,"limit":2,"offset":12,"has_more":false}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))
	params := &api.ListUnitsParams{
		Limit:  2,
		Offset: 10,
		Query:  "coffee",
		HubIDs: []string{"hub-a", "hub-b"},
	}

	seq := client.Catalog.Units.All(context.Background(), params)
	// Mutate caller's params struct after creating iterator — must NOT affect iteration.
	params.Query = "mutated"
	params.Offset = 999

	units, err := core.Collect(seq)
	if err != nil {
		t.Fatalf("Catalog.Units.All failed: %v", err)
	}
	if len(units) != 3 {
		t.Fatalf("got %d units, want 3", len(units))
	}
	if len(seenOffsets) != 2 || seenOffsets[0] != "10" || seenOffsets[1] != "12" {
		t.Errorf("seenOffsets = %v, want [10 12]", seenOffsets)
	}
	if len(seenHubIDs) != 2 || seenHubIDs[0] != "hub-a" || seenHubIDs[1] != "hub-b" {
		t.Errorf("seenHubIDs = %v, want [hub-a hub-b]", seenHubIDs)
	}
}

func TestFulfillmentsSetEstimatedDelivery(t *testing.T) {
	eta := time.Date(2026, 12, 16, 22, 30, 0, 0, time.UTC)

	t.Run("sends PUT with RFC3339 payload and decodes updated fulfillment", func(t *testing.T) {
		var gotBody struct {
			EstimatedDelivery string `json:"estimated_delivery"`
		}
		var calls atomic.Int32

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/oauth/token":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token": "tok_eta",
					"token_type":   "Bearer",
					"expires_in":   900,
				})
			case r.Method == http.MethodPut && r.URL.Path == "/api/v1/fulfillments/ful-1/estimated-delivery":
				calls.Add(1)
				if r.Header.Get("Authorization") != "Bearer tok_eta" {
					t.Errorf("Authorization = %q, want Bearer tok_eta", r.Header.Get("Authorization"))
				}
				if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
					t.Errorf("decode request body: %v", err)
				}
				_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{"id":"ful-1","kind":"delivery","method":"express","status":"confirmed","estimated_delivery":"2026-12-16T22:30:00Z","max_unit_lead_time_minutes":30}}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer srv.Close()

		client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))
		got, err := client.Fulfillments.SetEstimatedDelivery(context.Background(), "ful-1", api.SetAdminFulfillmentEstimatedDeliveryRequest{
			EstimatedDelivery: eta,
		})
		if err != nil {
			t.Fatalf("SetEstimatedDelivery failed: %v", err)
		}
		if calls.Load() != 1 {
			t.Errorf("calls = %d, want 1", calls.Load())
		}
		if gotBody.EstimatedDelivery != "2026-12-16T22:30:00Z" {
			t.Errorf("sent estimated_delivery = %q, want 2026-12-16T22:30:00Z", gotBody.EstimatedDelivery)
		}
		if got.ID != "ful-1" || got.Method != "express" {
			t.Errorf("unexpected fulfillment: %+v", got)
		}
		if got.EstimatedDelivery == nil || *got.EstimatedDelivery != "2026-12-16T22:30:00Z" {
			t.Errorf("EstimatedDelivery = %v, want 2026-12-16T22:30:00Z", got.EstimatedDelivery)
		}
		if got.MaxUnitLeadTimeMinutes == nil || *got.MaxUnitLeadTimeMinutes != 30 {
			t.Errorf("MaxUnitLeadTimeMinutes = %v, want 30", got.MaxUnitLeadTimeMinutes)
		}
	})

	t.Run("maps 422 DELIVERY_ESTIMATED_DELIVERY_NOT_SUPPORTED to core.ErrValidation", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/oauth/token" {
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_eta", "token_type": "Bearer", "expires_in": 900})
				return
			}
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"code":422,"message":"unprocessable entity","data":{"error":"estimated_delivery applies only to express deliveries","code":422,"key":"DELIVERY_ESTIMATED_DELIVERY_NOT_SUPPORTED"}}`))
		}))
		defer srv.Close()

		client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))
		_, err := client.Fulfillments.SetEstimatedDelivery(context.Background(), "ful-1", api.SetAdminFulfillmentEstimatedDeliveryRequest{
			EstimatedDelivery: eta,
		})
		if !errors.Is(err, core.ErrValidation) {
			t.Fatalf("expected core.ErrValidation, got %v", err)
		}
		var apiErr *core.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *core.APIError, got %T", err)
		}
		if api.ErrorKey(apiErr.Key) != api.ErrorKeyDeliveryEstimatedDeliveryNotSupported {
			t.Errorf("Key = %q, want %q", apiErr.Key, api.ErrorKeyDeliveryEstimatedDeliveryNotSupported)
		}
	})

	t.Run("rejects empty or dot-segment fulfillment ID", func(t *testing.T) {
		client := api.NewClient("cid", "csec", core.WithBaseURL("https://example.invalid"))
		for _, badID := range []string{"", "   ", ".", ".."} {
			if _, err := client.Fulfillments.SetEstimatedDelivery(context.Background(), badID, api.SetAdminFulfillmentEstimatedDeliveryRequest{
				EstimatedDelivery: eta,
			}); !errors.Is(err, api.ErrInvalidArgument) {
				t.Errorf("SetEstimatedDelivery(%q) err = %v, want api.ErrInvalidArgument", badID, err)
			}
		}
	})
}

func TestHubsGetRequiredOrganizationID(t *testing.T) {
	const wantOrgID = "11111111-1111-4111-8111-111111111111"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok_hub",
				"token_type":   "Bearer",
				"expires_in":   900,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/hubs/hub-1":
			_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{"id":"hub-1","status":"active","name":"Central Hub","organization_id":"` + wantOrgID + `"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := api.NewClient("cid", "csec", core.WithBaseURL(srv.URL))
	hub, err := client.Hubs.Get(context.Background(), "hub-1")
	if err != nil {
		t.Fatalf("Hubs.Get failed: %v", err)
	}
	if hub.ID != "hub-1" {
		t.Errorf("hub.ID = %q, want hub-1", hub.ID)
	}
	// Compile-time and runtime check that OrganizationID is a non-pointer string (ADR 0070).
	if hub.OrganizationID != wantOrgID {
		t.Errorf("hub.OrganizationID = %q, want %q", hub.OrganizationID, wantOrgID)
	}

	raw, err := json.Marshal(api.AdminHub{ID: "hub-1"})
	if err != nil {
		t.Fatalf("json.Marshal(AdminHub) failed: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("json.Unmarshal(AdminHub) failed: %v", err)
	}
	if _, ok := fields["organization_id"]; !ok {
		t.Errorf("marshaled AdminHub missing required organization_id key: %s", raw)
	}
}
