package core_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/code-visionary/d.universe-go/core"
)

func TestParseAPIErrorEnvelopesAndSentinels(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		status         int
		headers        http.Header
		body           string
		wantSentinel   error
		wantKey        string
		wantMessage    string
		wantRequestID  string
		wantRetryAfter time.Duration
	}{
		{
			name:          "dapp-api 409 conflict with metadata",
			status:        http.StatusConflict,
			headers:       http.Header{"X-Request-Id": {"req-abc-123"}},
			body:          `{"code":409,"message":"conflict","data":{"error":"stock movement idempotency conflict","code":409,"key":"STOCK_MOVEMENT_KEY_CONFLICT","details":{"field":"idempotency_key"}},"metadata":{"existing_id":"m1"}}`,
			wantSentinel:  core.ErrConflict,
			wantKey:       "STOCK_MOVEMENT_KEY_CONFLICT",
			wantMessage:   "stock movement idempotency conflict",
			wantRequestID: "req-abc-123",
		},
		{
			name:         "dapp-api 400 validation",
			status:       http.StatusBadRequest,
			body:         `{"code":400,"message":"validation failed","data":{"error":"validation failed","code":400,"key":"INVALID_INPUT","details":[{"location":"body.on_hand","message":"must be >= 0"}]}}`,
			wantSentinel: core.ErrValidation,
			wantKey:      "INVALID_INPUT",
			wantMessage:  "validation failed",
		},
		{
			name:         "dapp-api 422 unprocessable entity",
			status:       http.StatusUnprocessableEntity,
			body:         `{"code":422,"message":"order not paid","data":{"error":"order not paid","code":422,"key":"ORDER_NOT_PAID"}}`,
			wantSentinel: core.ErrValidation,
			wantKey:      "ORDER_NOT_PAID",
			wantMessage:  "order not paid",
		},
		{
			name:         "dapp-api 401 unauthorized",
			status:       http.StatusUnauthorized,
			body:         `{"code":401,"message":"unauthorized","data":{"error":"token expired","code":401,"key":"UNAUTHORIZED"}}`,
			wantSentinel: core.ErrUnauthorized,
			wantKey:      "UNAUTHORIZED",
			wantMessage:  "token expired",
		},
		{
			name:         "dapp-api 403 forbidden",
			status:       http.StatusForbidden,
			body:         `{"code":403,"message":"forbidden","data":{"error":"missing permission","code":403,"key":"FORBIDDEN"}}`,
			wantSentinel: core.ErrForbidden,
			wantKey:      "FORBIDDEN",
			wantMessage:  "missing permission",
		},
		{
			name:         "dapp-api 404 not found",
			status:       http.StatusNotFound,
			body:         `{"code":404,"message":"not found","data":{"error":"order not found","code":404,"key":"ORDER_NOT_FOUND"}}`,
			wantSentinel: core.ErrNotFound,
			wantKey:      "ORDER_NOT_FOUND",
			wantMessage:  "order not found",
		},
		{
			name:           "429 rate limited with integer Retry-After",
			status:         http.StatusTooManyRequests,
			headers:        http.Header{"Retry-After": {"7"}, "Cf-Ray": {"ray-999"}},
			body:           `{"code":429,"message":"too many requests","data":{"error":"rate limit exceeded","code":429,"key":"RATE_LIMITED"}}`,
			wantSentinel:   core.ErrRateLimited,
			wantKey:        "RATE_LIMITED",
			wantMessage:    "rate limit exceeded",
			wantRequestID:  "ray-999",
			wantRetryAfter: 7 * time.Second,
		},
		{
			name:           "503 server error with HTTP-date Retry-After",
			status:         http.StatusServiceUnavailable,
			headers:        http.Header{"Retry-After": {now.Add(12 * time.Second).UTC().Format(http.TimeFormat)}},
			body:           `upstream unavailable`,
			wantSentinel:   core.ErrServer,
			wantMessage:    "Service Unavailable",
			wantRetryAfter: 12 * time.Second,
		},
		{
			name:         "RFC 6749 OAuth error envelope",
			status:       http.StatusBadRequest,
			body:         `{"error":"invalid_scope","error_description":"requested scope is not granted"}`,
			wantSentinel: core.ErrValidation,
			wantKey:      "invalid_scope",
			wantMessage:  "requested scope is not granted",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tt.status,
				Header:     tt.headers,
			}
			err := core.ParseAPIError(resp, []byte(tt.body), now)
			if !errors.Is(err, tt.wantSentinel) {
				t.Fatalf("errors.Is(%v, %v) = false", err, tt.wantSentinel)
			}
			var asErr *core.APIError
			if !errors.As(err, &asErr) {
				t.Fatalf("errors.As failed")
			}
			if asErr.StatusCode != tt.status {
				t.Errorf("StatusCode = %d, want %d", asErr.StatusCode, tt.status)
			}
			if asErr.Key != tt.wantKey {
				t.Errorf("Key = %q, want %q", asErr.Key, tt.wantKey)
			}
			if asErr.Message != tt.wantMessage {
				t.Errorf("Message = %q, want %q", asErr.Message, tt.wantMessage)
			}
			if asErr.RequestID != tt.wantRequestID {
				t.Errorf("RequestID = %q, want %q", asErr.RequestID, tt.wantRequestID)
			}
			if asErr.RetryAfter != tt.wantRetryAfter {
				t.Errorf("RetryAfter = %v, want %v", asErr.RetryAfter, tt.wantRetryAfter)
			}
			if asErr.Error() == "" {
				t.Errorf("Error() returned empty string")
			}
		})
	}
}
