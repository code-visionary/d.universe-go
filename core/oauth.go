package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	oauthTokenPath    = "/oauth/token"
	oauthRefreshSkew  = 60 * time.Second
	maxOAuthRespBytes = 1 << 20 // 1 MiB safety bound
)

// ErrMissingCredentials indicates that clientID or clientSecret was omitted when
// constructing an OAuthTokenManager.
var ErrMissingCredentials = errors.New("d.universe: client_id and client_secret are required")

// TokenProvider supplies Bearer access tokens and supports invalidation on 401.
type TokenProvider interface {
	Token(ctx context.Context) (string, error)
	Invalidate()
}

// tokenInvalidator optionally allows race-safe conditional invalidation so
// concurrent 401 responses do not evict a freshly refreshed token.
type tokenInvalidator interface {
	InvalidateToken(failedToken string)
}

// Token represents an OAuth 2.0 access token minted via client_credentials.
type Token struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
	Scope       string
	ExpiresAt   time.Time
}

// String redacts AccessToken so accidental logging never exposes Bearer tokens.
func (t Token) String() string {
	return fmt.Sprintf("Token{TokenType:%q, Scope:%q, ExpiresAt:%s, AccessToken:[REDACTED]}",
		t.TokenType, t.Scope, t.ExpiresAt.UTC().Format(time.RFC3339))
}

type tokenCall struct {
	done       chan struct{}
	generation uint64
	waiters    int
	cancel     context.CancelFunc
	token      string
	err        error
}

// OAuthTokenManager caches and refreshes OAuth 2.0 client_credentials access tokens.
// It is safe for concurrent use: simultaneous callers share a single in-flight
// POST /oauth/token request, refresh proactively 60 seconds before expiry,
// and honor caller context cancellation.
type OAuthTokenManager struct {
	clientID     string
	clientSecret string
	tokenURL     string
	scopes       string
	httpClient   *http.Client
	userAgent    string
	timeout      time.Duration
	clock        func() time.Time
	refreshSkew  time.Duration

	mu         sync.Mutex
	cached     *Token
	inflight   *tokenCall
	generation uint64
}

// NewOAuthTokenManager creates a concurrency-safe OAuth 2.0 client_credentials token manager.
func NewOAuthTokenManager(clientID, clientSecret string, opts ...Option) (*OAuthTokenManager, error) {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return nil, ErrMissingCredentials
	}
	cfg, err := ResolveConfig(opts...)
	if err != nil {
		return nil, err
	}
	return newOAuthTokenManagerFromConfig(clientID, clientSecret, cfg), nil
}

func newOAuthTokenManagerFromConfig(clientID, clientSecret string, cfg Config) *OAuthTokenManager {
	return &OAuthTokenManager{
		clientID:     clientID,
		clientSecret: clientSecret,
		tokenURL:     cfg.BaseURL + oauthTokenPath,
		scopes:       strings.Join(cfg.Scopes, " "),
		httpClient:   cfg.HTTPClient,
		userAgent:    cfg.UserAgent,
		timeout:      cfg.Timeout,
		clock:        cfg.Clock,
		refreshSkew:  oauthRefreshSkew,
	}
}

// String redacts clientSecret so accidental logging never exposes credentials.
func (m *OAuthTokenManager) String() string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("OAuthTokenManager{ClientID:%q, TokenURL:%q, ClientSecret:[REDACTED]}",
		m.clientID, m.tokenURL)
}

// Token returns a valid access token, refreshing proactively when within 60s of expiry.
// Concurrent callers share a single in-flight POST /oauth/token call.
func (m *OAuthTokenManager) Token(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.Lock()
	if m.cached != nil && m.isFreshLocked(m.cached) {
		tok := m.cached.AccessToken
		m.mu.Unlock()
		return tok, nil
	}

	if m.inflight != nil {
		call := m.inflight
		call.waiters++
		m.mu.Unlock()
		return m.awaitCall(ctx, call)
	}

	// Start a single-flight token fetch with waiter-aware cancellation.
	fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), m.timeout)
	call := &tokenCall{
		done:       make(chan struct{}),
		generation: m.generation,
		waiters:    1,
		cancel:     cancel,
	}
	m.inflight = call
	m.mu.Unlock()

	go m.runFetch(fetchCtx, call)

	return m.awaitCall(ctx, call)
}

// Invalidate clears any cached access token unconditionally so the next Token call
// mints a fresh token (used on 401 Unauthorized recovery during key/credential rotation).
func (m *OAuthTokenManager) Invalidate() {
	m.mu.Lock()
	m.cached = nil
	m.generation++
	m.mu.Unlock()
}

// InvalidateToken clears the cached token only if it matches failedToken, preventing
// concurrent 401 responses from evicting a newly minted replacement token.
func (m *OAuthTokenManager) InvalidateToken(failedToken string) {
	m.mu.Lock()
	if m.cached == nil || m.cached.AccessToken == failedToken {
		m.cached = nil
		m.generation++
	}
	m.mu.Unlock()
}

func (m *OAuthTokenManager) isFreshLocked(tok *Token) bool {
	if tok == nil || tok.AccessToken == "" {
		return false
	}
	return m.clock().Add(m.refreshSkew).Before(tok.ExpiresAt)
}

func (m *OAuthTokenManager) awaitCall(ctx context.Context, call *tokenCall) (string, error) {
	select {
	case <-call.done:
		return call.token, call.err
	case <-ctx.Done():
		m.mu.Lock()
		call.waiters--
		if call.waiters == 0 {
			call.cancel()
		}
		m.mu.Unlock()
		return "", ctx.Err()
	}
}

func (m *OAuthTokenManager) runFetch(fetchCtx context.Context, call *tokenCall) {
	defer call.cancel()

	tok, err := m.fetchToken(fetchCtx)

	m.mu.Lock()
	if err == nil {
		call.token = tok.AccessToken
		// Only cache if Invalidate was not called while this fetch was in flight.
		if m.generation == call.generation {
			m.cached = tok
		}
	} else {
		call.err = err
	}
	if m.inflight == call {
		m.inflight = nil
	}
	close(call.done)
	m.mu.Unlock()
}

type oauthTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
}

func (m *OAuthTokenManager) fetchToken(ctx context.Context) (*Token, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", m.clientID)
	form.Set("client_secret", m.clientSecret)
	if m.scopes != "" {
		form.Set("scope", m.scopes)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("d.universe: build oauth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", m.userAgent)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("d.universe: oauth token request failed: %w", err)
	}
	defer func() {
		// Drain and close response body to allow HTTP keep-alive connection reuse.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOAuthRespBytes))
	if err != nil {
		return nil, fmt.Errorf("d.universe: read oauth token response: %w", err)
	}

	now := m.clock()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, ParseAPIError(resp, body, now)
	}

	var parsed oauthTokenResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("d.universe: decode oauth token response: %w", err)
	}
	if parsed.AccessToken == "" || parsed.ExpiresIn <= 0 {
		return nil, fmt.Errorf("d.universe: invalid oauth token response (missing access_token or expires_in)")
	}

	return &Token{
		AccessToken: parsed.AccessToken,
		TokenType:   parsed.TokenType,
		ExpiresIn:   parsed.ExpiresIn,
		Scope:       parsed.Scope,
		ExpiresAt:   now.Add(time.Duration(parsed.ExpiresIn) * time.Second),
	}, nil
}
