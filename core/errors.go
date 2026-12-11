package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Sentinel errors unwrapped by *APIError based on HTTP status semantics.
var (
	ErrUnauthorized = errors.New("d.universe: unauthorized")
	ErrForbidden    = errors.New("d.universe: forbidden")
	ErrNotFound     = errors.New("d.universe: not found")
	ErrValidation   = errors.New("d.universe: validation error")
	ErrConflict     = errors.New("d.universe: conflict")
	ErrRateLimited  = errors.New("d.universe: rate limited")
	ErrServer       = errors.New("d.universe: server error")
)

// APIError represents an HTTP error returned by the d. Universe API or OAuth token endpoint.
// Use errors.Is with sentinel errors (ErrNotFound, ErrConflict, ErrRateLimited, etc.)
// and errors.As to inspect Key, Details, Metadata, RequestID, and RetryAfter.
type APIError struct {
	StatusCode int
	Key        string
	Message    string
	Details    any
	Metadata   any
	RequestID  string
	RetryAfter time.Duration
	Err        error
}

// Error returns a concise, human-readable description without exposing credentials.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "d.universe API error (status %d", e.StatusCode)
	if e.Key != "" {
		fmt.Fprintf(&b, ", key %s", e.Key)
	}
	b.WriteString(")")
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	if e.RequestID != "" {
		fmt.Fprintf(&b, " [request_id=%s]", e.RequestID)
	}
	return b.String()
}

// Unwrap returns the underlying sentinel error for errors.Is matching.
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

type legacyErrorEnvelope struct {
	Code     int              `json:"code"`
	Message  string           `json:"message"`
	Data     *legacyErrorData `json:"data"`
	Metadata any              `json:"metadata"`
}

type legacyErrorData struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Key     string `json:"key"`
	Details any    `json:"details"`
}

type oauthErrorEnvelope struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// ParseAPIError converts a non-2xx HTTP response and body into a structured *APIError.
// It supports both dapp-api's { code, message, data: { error, code, key, details }, metadata }
// envelope and RFC 6749 { error, error_description } OAuth errors.
func ParseAPIError(resp *http.Response, body []byte, now time.Time) *APIError {
	status := 0
	var headers http.Header
	if resp != nil {
		status = resp.StatusCode
		headers = resp.Header
	}

	apiErr := &APIError{
		StatusCode: status,
		RequestID:  extractRequestID(headers),
		RetryAfter: parseRetryAfter(headers.Get("Retry-After"), now),
		Err:        sentinelForStatus(status),
	}

	trimmed := strings.TrimSpace(string(body))
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var env legacyErrorEnvelope
		if err := json.Unmarshal(body, &env); err == nil && (env.Data != nil || env.Message != "") {
			if env.Data != nil {
				apiErr.Key = env.Data.Key
				apiErr.Details = env.Data.Details
				if env.Data.Error != "" {
					apiErr.Message = env.Data.Error
				}
			}
			if apiErr.Message == "" && env.Message != "" {
				apiErr.Message = env.Message
			}
			apiErr.Metadata = env.Metadata
		}

		// Fall back to RFC 6749 OAuth error envelope { error, error_description }.
		if apiErr.Key == "" && apiErr.Message == "" {
			var oauth oauthErrorEnvelope
			if err := json.Unmarshal(body, &oauth); err == nil && oauth.Error != "" {
				apiErr.Key = oauth.Error
				if oauth.ErrorDescription != "" {
					apiErr.Message = oauth.ErrorDescription
				} else {
					apiErr.Message = oauth.Error
				}
			}
		}
	}

	if apiErr.Message == "" {
		if text := http.StatusText(status); text != "" {
			apiErr.Message = text
		} else {
			apiErr.Message = "request failed"
		}
	}

	return apiErr
}

func sentinelForStatus(status int) error {
	switch {
	case status == http.StatusUnauthorized:
		return ErrUnauthorized
	case status == http.StatusForbidden:
		return ErrForbidden
	case status == http.StatusNotFound:
		return ErrNotFound
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		return ErrValidation
	case status == http.StatusConflict:
		return ErrConflict
	case status == http.StatusTooManyRequests:
		return ErrRateLimited
	case status >= http.StatusInternalServerError:
		return ErrServer
	default:
		return nil
	}
}

func extractRequestID(h http.Header) string {
	if h == nil {
		return ""
	}
	for _, name := range []string{"X-Request-Id", "X-Request-ID", "Request-Id", "Cf-Ray"} {
		if v := strings.TrimSpace(h.Get(name)); v != "" {
			return v
		}
	}
	return ""
}

// parseRetryAfter parses an HTTP Retry-After header as either delay-seconds or an HTTP-date.
func parseRetryAfter(raw string, now time.Time) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if secs, err := strconv.ParseInt(raw, 10, 64); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if ts, err := http.ParseTime(raw); err == nil {
		d := ts.Sub(now)
		if d <= 0 {
			return 0
		}
		return d
	}
	return 0
}
