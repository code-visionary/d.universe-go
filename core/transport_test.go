package core_test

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

	"github.com/code-visionary/d.universe-go/core"
)

func TestEnvironmentPresetsAndBaseURLOverride(t *testing.T) {
	cfg, err := core.ResolveConfig()
	if err != nil {
		t.Fatalf("default ResolveConfig failed: %v", err)
	}
	if cfg.BaseURL != core.ProductionBaseURL {
		t.Errorf("default BaseURL = %q, want %q", cfg.BaseURL, core.ProductionBaseURL)
	}

	cfg, err = core.ResolveConfig(core.WithEnvironment(core.EnvStaging))
	if err != nil {
		t.Fatalf("staging ResolveConfig failed: %v", err)
	}
	if cfg.BaseURL != core.StagingBaseURL {
		t.Errorf("staging BaseURL = %q, want %q", cfg.BaseURL, core.StagingBaseURL)
	}

	cfg, err = core.ResolveConfig(
		core.WithEnvironment(core.EnvStaging),
		core.WithBaseURL("http://localhost:8080/"),
	)
	if err != nil {
		t.Fatalf("custom BaseURL failed: %v", err)
	}
	if cfg.BaseURL != "http://localhost:8080" {
		t.Errorf("custom BaseURL = %q, want http://localhost:8080", cfg.BaseURL)
	}

	if _, err := core.ResolveConfig(core.WithEnvironment("bogus")); !errors.Is(err, core.ErrInvalidConfig) {
		t.Errorf("unknown env err = %v, want ErrInvalidConfig", err)
	}
	if _, err := core.ResolveConfig(core.WithBaseURL("ftp://invalid")); !errors.Is(err, core.ErrInvalidConfig) {
		t.Errorf("invalid baseURL err = %v, want ErrInvalidConfig", err)
	}
}

func TestTransportSingle401TokenRefreshRetry(t *testing.T) {
	var tokenSeq atomic.Int32
	var apiCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			n := tokenSeq.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": map[int32]string{1: "old_tok", 2: "new_tok"}[n],
				"token_type":   "Bearer",
				"expires_in":   900,
			})
			return
		}
		apiCalls.Add(1)
		auth := r.Header.Get("Authorization")
		if auth == "Bearer old_tok" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401,"message":"expired","data":{"error":"expired","code":401,"key":"UNAUTHORIZED"}}`))
			return
		}
		if auth != "Bearer new_tok" {
			t.Errorf("expected Bearer new_tok, got %q", auth)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	tr, err := core.NewTransport("cid", "csec", core.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewTransport failed: %v", err)
	}

	var out map[string]bool
	// Even a POST mutation recovers once from 401 token rotation because auth fails before execution.
	err = tr.DoJSON(context.Background(), core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/orders/ord-1/acknowledgement",
	}, &out)
	if err != nil {
		t.Fatalf("DoJSON failed: %v", err)
	}
	if !out["ok"] {
		t.Errorf("unexpected response: %+v", out)
	}
	if tokenSeq.Load() != 2 || apiCalls.Load() != 2 {
		t.Errorf("tokenSeq=%d apiCalls=%d, want 2 and 2", tokenSeq.Load(), apiCalls.Load())
	}
}

func TestTransport401StopsAfterSingleRetry(t *testing.T) {
	var apiCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "always_rejected",
				"token_type":   "Bearer",
				"expires_in":   900,
			})
			return
		}
		apiCalls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":401,"message":"denied","data":{"error":"denied","code":401,"key":"UNAUTHORIZED"}}`))
	}))
	defer srv.Close()

	tr, err := core.NewTransport("cid", "csec", core.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewTransport failed: %v", err)
	}

	_, err = tr.Do(context.Background(), core.Request{Method: http.MethodGet, Path: "/api/v1/orders"})
	if !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
	if apiCalls.Load() != 2 {
		t.Fatalf("expected exactly 2 attempts (initial + 1x 401 retry), got %d", apiCalls.Load())
	}
}

func TestTransportRetrySafetyIdempotencyAndRetryAfter(t *testing.T) {
	t.Run("non-idempotent POST is NOT retried on 503 or 429", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":503,"message":"unavailable","data":{"error":"unavailable","code":503,"key":"SERVICE_UNAVAILABLE"}}`))
		}))
		defer srv.Close()

		tr, err := core.NewTransport("", "",
			core.WithBaseURL(srv.URL),
			core.WithMaxRetries(3),
			core.WithBaseBackoff(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewTransport failed: %v", err)
		}

		_, err = tr.Do(context.Background(), core.Request{
			Method:          http.MethodPost,
			Path:            "/api/v1/units",
			Body:            map[string]string{"name": "Widget"},
			Unauthenticated: true,
		})
		if !errors.Is(err, core.ErrServer) {
			t.Fatalf("expected ErrServer, got %v", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("non-idempotent POST made %d attempts, want exactly 1", calls.Load())
		}
	})

	t.Run("idempotent POST IS retried on 429 and 503", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := calls.Add(1)
			if n == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			if n == 2 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"reconciled":true}`))
		}))
		defer srv.Close()

		tr, err := core.NewTransport("", "",
			core.WithBaseURL(srv.URL),
			core.WithMaxRetries(3),
			core.WithBaseBackoff(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewTransport failed: %v", err)
		}

		var out map[string]bool
		err = tr.DoJSON(context.Background(), core.Request{
			Method:          http.MethodPost,
			Path:            "/api/v1/variants/v1/stock/reconcile",
			Body:            map[string]any{"on_hand": 10, "idempotency_key": "idem-1"},
			Idempotent:      true,
			Unauthenticated: true,
		}, &out)
		if err != nil {
			t.Fatalf("idempotent POST failed: %v", err)
		}
		if !out["reconciled"] || calls.Load() != 3 {
			t.Errorf("out=%+v calls=%d, want reconciled=true calls=3", out, calls.Load())
		}
	})

	t.Run("429 Retry-After honors ctx.Done cancellation", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()

		tr, err := core.NewTransport("", "", core.WithBaseURL(srv.URL), core.WithMaxRetries(3))
		if err != nil {
			t.Fatalf("NewTransport failed: %v", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
		defer cancel()

		start := time.Now()
		_, err = tr.Do(ctx, core.Request{
			Method:          http.MethodGet,
			Path:            "/api/v1/orders",
			Unauthenticated: true,
		})
		elapsed := time.Since(start)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
		if elapsed > time.Second {
			t.Fatalf("ctx cancellation took too long: %v", elapsed)
		}
		if calls.Load() != 1 {
			t.Errorf("expected 1 call before cancellation during Retry-After wait, got %d", calls.Load())
		}
	})

	t.Run("transient network error retried on GET but not non-idempotent POST", func(t *testing.T) {
		var getCalls atomic.Int32
		flakyGET := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if getCalls.Add(1) < 3 {
					return nil, errors.New("connection reset by peer")
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
				}, nil
			}),
		}

		tr, err := core.NewTransport("", "",
			core.WithBaseURL("https://example.test"),
			core.WithHTTPClient(flakyGET),
			core.WithMaxRetries(3),
			core.WithBaseBackoff(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewTransport failed: %v", err)
		}

		var out map[string]bool
		if err := tr.DoJSON(context.Background(), core.Request{
			Method:          http.MethodGet,
			Path:            "/api/v1/hubs",
			Unauthenticated: true,
		}, &out); err != nil {
			t.Fatalf("GET after transient network errors failed: %v", err)
		}
		if !out["ok"] || getCalls.Load() != 3 {
			t.Fatalf("out=%+v getCalls=%d, want ok=true and 3 calls", out, getCalls.Load())
		}

		var postCalls atomic.Int32
		flakyPOST := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				postCalls.Add(1)
				return nil, errors.New("connection reset by peer")
			}),
		}
		trPost, err := core.NewTransport("", "",
			core.WithBaseURL("https://example.test"),
			core.WithHTTPClient(flakyPOST),
			core.WithMaxRetries(3),
			core.WithBaseBackoff(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewTransport failed: %v", err)
		}
		if _, err := trPost.Do(context.Background(), core.Request{
			Method:          http.MethodPost,
			Path:            "/api/v1/units",
			Body:            map[string]string{"name": "A"},
			Unauthenticated: true,
		}); err == nil {
			t.Fatal("expected error on flaky non-idempotent POST")
		}
		if postCalls.Load() != 1 {
			t.Fatalf("non-idempotent POST made %d calls, want 1", postCalls.Load())
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestQueryBuilderAndMultipartUpload(t *testing.T) {
	ts := time.Date(2026, 12, 11, 15, 30, 0, 0, time.UTC)
	qb := core.NewQueryBuilder().
		Set("search", "cafe").
		Set("empty", "").
		SetPtr("status", core.Ptr("completed")).
		SetInt("limit", 25).
		SetIntPtr("offset", core.Ptr(0)).
		SetBoolPtr("acknowledged", core.Ptr(false)).
		SetTimePtr("from", &ts).
		SetCSV("include", []string{"customer", "hub"}).
		AddRepeated("id", []string{"ord-1", "ord-2"})

	vals := qb.Values()
	if vals.Get("search") != "cafe" {
		t.Errorf("search = %q", vals.Get("search"))
	}
	if vals.Has("empty") {
		t.Errorf("empty should be omitted")
	}
	if vals.Get("status") != "completed" {
		t.Errorf("status = %q", vals.Get("status"))
	}
	if vals.Get("limit") != "25" || vals.Get("offset") != "0" {
		t.Errorf("limit=%q offset=%q", vals.Get("limit"), vals.Get("offset"))
	}
	if vals.Get("acknowledged") != "false" {
		t.Errorf("acknowledged = %q", vals.Get("acknowledged"))
	}
	if vals.Get("from") != "2026-12-11T15:30:00Z" {
		t.Errorf("from = %q", vals.Get("from"))
	}
	if vals.Get("include") != "customer,hub" {
		t.Errorf("include = %q", vals.Get("include"))
	}
	if ids := vals["id"]; len(ids) != 2 || ids[0] != "ord-1" || ids[1] != "ord-2" {
		t.Errorf("id = %v", ids)
	}

	// Test MultipartBody through Transport.Do.
	var gotCategory, gotFileName string
	var gotBytes []byte
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			t.Errorf("bad Content-Type: %q (%v)", r.Header.Get("Content-Type"), err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Errorf("NextPart: %v", err)
				break
			}
			data, _ := io.ReadAll(part)
			if part.FormName() == "category" {
				gotCategory = string(data)
			}
			if part.FormName() == "file" {
				gotFileName = part.FileName()
				gotBytes = data
			}
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"med-1"}`))
	}))
	defer srv.Close()

	tr, err := core.NewTransport("", "", core.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewTransport failed: %v", err)
	}
	_, err = tr.Do(context.Background(), core.Request{
		Method: http.MethodPost,
		Path:   "/upload",
		Body: &core.MultipartBody{
			Fields: map[string]string{"category": "primary"},
			Files: []core.MultipartFile{
				{FieldName: "file", FileName: "hero.png", ContentType: "image/png", Content: []byte("PNGDATA")},
			},
		},
		Unauthenticated: true,
	})
	if err != nil {
		t.Fatalf("multipart Do failed: %v", err)
	}
	if gotCategory != "primary" || gotFileName != "hero.png" || string(gotBytes) != "PNGDATA" {
		t.Errorf("multipart parsed mismatch: cat=%q file=%q data=%q", gotCategory, gotFileName, string(gotBytes))
	}
	if !strings.HasPrefix(gotUA, "code-visionary-d-universe-go/") {
		t.Errorf("unexpected User-Agent: %q", gotUA)
	}
}
