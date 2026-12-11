package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/code-visionary/d.universe-go/core"
)

func TestOAuthTokenManagerSingleFlightConcurrency(t *testing.T) {
	var tokenCalls atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/oauth/token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
			t.Errorf("Content-Type = %q, want application/x-www-form-urlencoded", ct)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm failed: %v", err)
		}
		if r.PostForm.Get("grant_type") != "client_credentials" {
			t.Errorf("grant_type = %q", r.PostForm.Get("grant_type"))
		}
		if r.PostForm.Get("client_id") != "cid_123" || r.PostForm.Get("client_secret") != "csec_secret_value" {
			t.Errorf("unexpected credentials")
		}
		if r.PostForm.Get("scope") != "read:orders write:stock" {
			t.Errorf("scope = %q, want %q", r.PostForm.Get("scope"), "read:orders write:stock")
		}
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "code-visionary-d-universe-go/") {
			t.Errorf("User-Agent = %q", ua)
		}

		tokenCalls.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		<-gate

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok_singleflight_1",
			"token_type":   "Bearer",
			"expires_in":   900,
			"scope":        "read:orders write:stock",
		})
	}))
	defer srv.Close()

	mgr, err := core.NewOAuthTokenManager(
		"cid_123",
		"csec_secret_value",
		core.WithBaseURL(srv.URL),
		core.WithScopes("read:orders", "write:stock"),
	)
	if err != nil {
		t.Fatalf("NewOAuthTokenManager failed: %v", err)
	}

	const goroutines = 32
	var wg sync.WaitGroup
	tokens := make([]string, goroutines)
	errs := make([]error, goroutines)

	for i := range goroutines {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tokens[idx], errs[idx] = mgr.Token(context.Background())
		}(i)
	}

	<-started
	time.Sleep(15 * time.Millisecond) // allow remaining goroutines to queue on the flight
	close(gate)
	wg.Wait()

	if got := tokenCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 POST /oauth/token call across %d goroutines, got %d", goroutines, got)
	}
	for i := range goroutines {
		if errs[i] != nil {
			t.Fatalf("goroutine %d failed: %v", i, errs[i])
		}
		if tokens[i] != "tok_singleflight_1" {
			t.Errorf("goroutine %d token = %q, want %q", i, tokens[i], "tok_singleflight_1")
		}
	}
}

func TestOAuthTokenManagerProactivePreExpiryRefreshAndInvalidate(t *testing.T) {
	var mu sync.Mutex
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": fmt.Sprintf("tok_%d", n),
			"token_type":   "Bearer",
			"expires_in":   300,
		})
	}))
	defer srv.Close()

	mgr, err := core.NewOAuthTokenManager("cid", "csec", core.WithBaseURL(srv.URL), core.WithClock(clock))
	if err != nil {
		t.Fatalf("NewOAuthTokenManager failed: %v", err)
	}

	// Initial fetch -> tok_1 (expires at +300s).
	tok, err := mgr.Token(context.Background())
	if err != nil || tok != "tok_1" {
		t.Fatalf("first Token() = (%q, %v), want (tok_1, nil)", tok, err)
	}

	// At +239s (61s remaining): still fresh -> cached tok_1.
	advance(239 * time.Second)
	tok, err = mgr.Token(context.Background())
	if err != nil || tok != "tok_1" {
		t.Fatalf("at 61s remaining: Token() = (%q, %v), want (tok_1, nil)", tok, err)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 call, got %d", calls.Load())
	}

	// At +240s (60s remaining): proactive refresh -> tok_2.
	advance(1 * time.Second)
	tok, err = mgr.Token(context.Background())
	if err != nil || tok != "tok_2" {
		t.Fatalf("at 60s remaining: Token() = (%q, %v), want (tok_2, nil)", tok, err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}

	// InvalidateToken with stale token tok_1 does NOT evict tok_2.
	mgr.InvalidateToken("tok_1")
	tok, err = mgr.Token(context.Background())
	if err != nil || tok != "tok_2" {
		t.Fatalf("after stale InvalidateToken(tok_1): Token() = (%q, %v), want (tok_2, nil)", tok, err)
	}

	// Unconditional Invalidate() forces tok_3.
	mgr.Invalidate()
	tok, err = mgr.Token(context.Background())
	if err != nil || tok != "tok_3" {
		t.Fatalf("after Invalidate(): Token() = (%q, %v), want (tok_3, nil)", tok, err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls, got %d", calls.Load())
	}
}

func TestOAuthTokenManagerContextCancellationAndSecretRedaction(t *testing.T) {
	reqBlocked := make(chan struct{})
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case reqBlocked <- struct{}{}:
		default:
		}
		select {
		case <-release:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok_survivor",
				"token_type":   "Bearer",
				"expires_in":   900,
			})
		case <-r.Context().Done():
			return
		}
	}))
	defer srv.Close()

	mgr, err := core.NewOAuthTokenManager("cid_pub", "super_secret_xyz", core.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewOAuthTokenManager failed: %v", err)
	}

	// Secret redaction check.
	if strings.Contains(mgr.String(), "super_secret_xyz") {
		t.Errorf("OAuthTokenManager.String() leaked clientSecret: %s", mgr.String())
	}
	tokVal := core.Token{AccessToken: "raw_bearer_jwt_secret", TokenType: "Bearer"}
	if strings.Contains(tokVal.String(), "raw_bearer_jwt_secret") {
		t.Errorf("Token.String() leaked AccessToken: %s", tokVal.String())
	}

	// Caller 1 cancels while Caller 2 shares the flight -> Caller 1 gets Canceled, Caller 2 succeeds!
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()

	err1Ch := make(chan error, 1)
	go func() {
		_, err := mgr.Token(ctx1)
		err1Ch <- err
	}()

	<-reqBlocked

	tok2Ch := make(chan string, 1)
	err2Ch := make(chan error, 1)
	go func() {
		tok, err := mgr.Token(context.Background())
		tok2Ch <- tok
		err2Ch <- err
	}()

	time.Sleep(10 * time.Millisecond)
	cancel1()

	if err := <-err1Ch; !errors.Is(err, context.Canceled) {
		t.Fatalf("caller 1 err = %v, want context.Canceled", err)
	}

	close(release)
	if err := <-err2Ch; err != nil {
		t.Fatalf("caller 2 unexpected err: %v", err)
	}
	if tok := <-tok2Ch; tok != "tok_survivor" {
		t.Errorf("caller 2 token = %q, want tok_survivor", tok)
	}
}

func TestOAuthTokenManagerOAuthErrorParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":             "invalid_client",
			"error_description": "Client authentication failed",
		})
	}))
	defer srv.Close()

	mgr, err := core.NewOAuthTokenManager("cid", "bad_secret", core.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewOAuthTokenManager failed: %v", err)
	}

	_, err = mgr.Token(context.Background())
	if !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *core.APIError, got %T", err)
	}
	if apiErr.Key != "invalid_client" || apiErr.Message != "Client authentication failed" {
		t.Errorf("unexpected APIError: %+v", apiErr)
	}
}
