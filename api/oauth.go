package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/code-visionary/d.universe-go/core"
)

// OAuthService exposes the public OAuth 2.0 endpoints (2 operations).
type OAuthService struct {
	client *Client
}

// IssueOAuthTokenRequest configures POST /oauth/token (IssueUniverseOAuthToken).
type IssueOAuthTokenRequest struct {
	GrantType    string
	ClientID     string
	ClientSecret string
	Scope        string
}

// String redacts ClientSecret so accidental logging never exposes credentials.
func (r IssueOAuthTokenRequest) String() string {
	return fmt.Sprintf("IssueOAuthTokenRequest{GrantType:%q, ClientID:%q, Scope:%q, ClientSecret:[REDACTED]}",
		r.GrantType, r.ClientID, r.Scope)
}

// GoString redacts ClientSecret for %#v formatting.
func (r IssueOAuthTokenRequest) GoString() string {
	return r.String()
}

// LogValue redacts ClientSecret for structured slog logging.
func (r IssueOAuthTokenRequest) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("grant_type", r.GrantType),
		slog.String("client_id", r.ClientID),
		slog.String("scope", r.Scope),
		slog.String("client_secret", "[REDACTED]"),
	)
}

// OAuthTokenResponse is the RFC 6749 response returned by POST /oauth/token.
type OAuthTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope,omitempty"`
}

// String redacts AccessToken so accidental logging never exposes Bearer tokens.
func (r OAuthTokenResponse) String() string {
	return fmt.Sprintf("OAuthTokenResponse{TokenType:%q, ExpiresIn:%d, Scope:%q, AccessToken:[REDACTED]}",
		r.TokenType, r.ExpiresIn, r.Scope)
}

// GoString redacts AccessToken for %#v formatting.
func (r OAuthTokenResponse) GoString() string {
	return r.String()
}

// LogValue redacts AccessToken for structured slog logging.
func (r OAuthTokenResponse) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("token_type", r.TokenType),
		slog.Int64("expires_in", r.ExpiresIn),
		slog.String("scope", r.Scope),
		slog.String("access_token", "[REDACTED]"),
	)
}

// IssueToken exchanges Integration client credentials for a short-lived EdDSA JWT
// access token (POST /oauth/token, IssueUniverseOAuthToken).
func (s *OAuthService) IssueToken(ctx context.Context, req IssueOAuthTokenRequest) (*OAuthTokenResponse, error) {
	grantType := strings.TrimSpace(req.GrantType)
	if grantType == "" {
		grantType = "client_credentials"
	}
	form := url.Values{}
	form.Set("grant_type", grantType)
	if req.ClientID != "" {
		form.Set("client_id", req.ClientID)
	}
	if req.ClientSecret != "" {
		form.Set("client_secret", req.ClientSecret)
	}
	if strings.TrimSpace(req.Scope) != "" {
		form.Set("scope", strings.TrimSpace(req.Scope))
	}

	var out OAuthTokenResponse
	if err := s.client.DoRawJSON(ctx, core.Request{
		Method:          http.MethodPost,
		Path:            "/oauth/token",
		Body:            form,
		Unauthenticated: true,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetJWKS retrieves the public Ed25519 signing keys for verifying Universe JWTs
// (GET /.well-known/jwks.json, GetUniverseJWKS).
func (s *OAuthService) GetJWKS(ctx context.Context) (*OAuthJWKSResponse, error) {
	var out OAuthJWKSResponse
	if err := s.client.DoRawJSON(ctx, core.Request{
		Method:          http.MethodGet,
		Path:            "/.well-known/jwks.json",
		Unauthenticated: true,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
