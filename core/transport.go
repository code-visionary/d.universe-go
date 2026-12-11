package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Request describes an HTTP call executed through Transport.
type Request struct {
	Method          string
	Path            string
	Query           url.Values
	Headers         http.Header
	Body            any
	ContentType     string
	Accept          string
	Idempotent      bool
	Unauthenticated bool
}

// Response holds the raw HTTP response returned by Transport.Do.
type Response struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

// MultipartFile describes a single file part in a multipart/form-data upload.
type MultipartFile struct {
	FieldName   string
	FileName    string
	ContentType string
	Content     []byte
}

// MultipartBody describes a multipart/form-data request payload with deterministic
// field ordering so it can be replayed safely on 401 recovery or idempotent retries.
type MultipartBody struct {
	Fields map[string]string
	Files  []MultipartFile
}

// Encode serializes the multipart form into bytes and returns its Content-Type header value.
func (m *MultipartBody) Encode() ([]byte, string, error) {
	if m == nil {
		return nil, "", errors.New("d.universe: nil multipart body")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if len(m.Fields) > 0 {
		keys := make([]string, 0, len(m.Fields))
		for k := range m.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := w.WriteField(k, m.Fields[k]); err != nil {
				return nil, "", fmt.Errorf("d.universe: write multipart field %q: %w", k, err)
			}
		}
	}

	for _, f := range m.Files {
		fieldName := f.FieldName
		if fieldName == "" {
			fieldName = "file"
		}
		fileName := f.FileName
		if fileName == "" {
			fileName = "upload"
		}
		var part io.Writer
		var err error
		if f.ContentType != "" {
			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, escapeQuotes(fieldName), escapeQuotes(fileName)))
			h.Set("Content-Type", f.ContentType)
			part, err = w.CreatePart(h)
		} else {
			part, err = w.CreateFormFile(fieldName, fileName)
		}
		if err != nil {
			return nil, "", fmt.Errorf("d.universe: create multipart file %q: %w", fileName, err)
		}
		if _, err := part.Write(f.Content); err != nil {
			return nil, "", fmt.Errorf("d.universe: write multipart file %q: %w", fileName, err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("d.universe: close multipart writer: %w", err)
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

func escapeQuotes(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// QueryBuilder constructs Huma-compatible URL query strings, omitting zero/nil
// optional filters and supporting both explode=false CSV arrays and explode=true
// repeated query keys.
type QueryBuilder struct {
	values url.Values
}

// NewQueryBuilder initializes an empty QueryBuilder.
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{values: make(url.Values)}
}

// Set sets key to val when val is non-empty.
func (q *QueryBuilder) Set(key, val string) *QueryBuilder {
	if val != "" {
		q.values.Set(key, val)
	}
	return q
}

// SetPtr sets key when val is non-nil and non-empty.
func (q *QueryBuilder) SetPtr(key string, val *string) *QueryBuilder {
	if val != nil && *val != "" {
		q.values.Set(key, *val)
	}
	return q
}

// SetInt sets key when val > 0.
func (q *QueryBuilder) SetInt(key string, val int) *QueryBuilder {
	if val > 0 {
		q.values.Set(key, strconv.Itoa(val))
	}
	return q
}

// SetIntPtr sets key when val is non-nil.
func (q *QueryBuilder) SetIntPtr(key string, val *int) *QueryBuilder {
	if val != nil {
		q.values.Set(key, strconv.Itoa(*val))
	}
	return q
}

// SetInt64Ptr sets key when val is non-nil.
func (q *QueryBuilder) SetInt64Ptr(key string, val *int64) *QueryBuilder {
	if val != nil {
		q.values.Set(key, strconv.FormatInt(*val, 10))
	}
	return q
}

// SetBoolPtr sets key to "true" or "false" when val is non-nil.
func (q *QueryBuilder) SetBoolPtr(key string, val *bool) *QueryBuilder {
	if val != nil {
		q.values.Set(key, strconv.FormatBool(*val))
	}
	return q
}

// SetTimePtr sets key formatted as RFC3339 when val is non-nil.
func (q *QueryBuilder) SetTimePtr(key string, val *time.Time) *QueryBuilder {
	if val != nil && !val.IsZero() {
		q.values.Set(key, val.UTC().Format(time.RFC3339))
	}
	return q
}

// SetCSV encodes vals as a single comma-separated value (Huma explode=false).
func (q *QueryBuilder) SetCSV(key string, vals []string) *QueryBuilder {
	filtered := make([]string, 0, len(vals))
	for _, v := range vals {
		if v != "" {
			filtered = append(filtered, v)
		}
	}
	if len(filtered) > 0 {
		q.values.Set(key, strings.Join(filtered, ","))
	}
	return q
}

// AddRepeated adds each non-empty value as a separate key=val parameter (Huma explode=true).
func (q *QueryBuilder) AddRepeated(key string, vals []string) *QueryBuilder {
	for _, v := range vals {
		if v != "" {
			q.values.Add(key, v)
		}
	}
	return q
}

// Values returns the accumulated url.Values (nil if empty).
func (q *QueryBuilder) Values() url.Values {
	if len(q.values) == 0 {
		return nil
	}
	return q.values
}

// Transport executes authenticated, retry-safe HTTP requests against d. Universe.
type Transport struct {
	baseURL     string
	httpClient  *http.Client
	tokens      TokenProvider
	maxRetries  int
	userAgent   string
	clock       func() time.Time
	baseBackoff time.Duration
	maxBackoff  time.Duration
}

// NewTransport constructs a Transport configured with OAuth 2.0 client_credentials.
// When clientID and clientSecret are both empty, requests run unauthenticated
// (useful for public endpoints such as GET /.well-known/jwks.json).
func NewTransport(clientID, clientSecret string, opts ...Option) (*Transport, error) {
	cfg, err := ResolveConfig(opts...)
	if err != nil {
		return nil, err
	}

	var tokens TokenProvider
	if clientID != "" || clientSecret != "" {
		if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
			return nil, ErrMissingCredentials
		}
		tokens = newOAuthTokenManagerFromConfig(clientID, clientSecret, cfg)
	}

	return newTransportFromConfig(tokens, cfg), nil
}

// NewTransportWithTokenProvider constructs a Transport backed by a custom TokenProvider.
func NewTransportWithTokenProvider(provider TokenProvider, opts ...Option) (*Transport, error) {
	cfg, err := ResolveConfig(opts...)
	if err != nil {
		return nil, err
	}
	return newTransportFromConfig(provider, cfg), nil
}

func newTransportFromConfig(tokens TokenProvider, cfg Config) *Transport {
	return &Transport{
		baseURL:     cfg.BaseURL,
		httpClient:  cfg.HTTPClient,
		tokens:      tokens,
		maxRetries:  cfg.MaxRetries,
		userAgent:   cfg.UserAgent,
		clock:       cfg.Clock,
		baseBackoff: cfg.BaseBackoff,
		maxBackoff:  cfg.MaxBackoff,
	}
}

// BaseURL returns the resolved API origin URL.
func (t *Transport) BaseURL() string {
	return t.baseURL
}

// TokenProvider returns the configured TokenProvider (nil when unauthenticated).
func (t *Transport) TokenProvider() TokenProvider {
	return t.tokens
}

// Do executes req with OAuth injection, single 401 token-refresh recovery, and
// idempotency-safe jittered exponential backoff on 429, 5xx, and transient network errors.
func (t *Transport) Do(ctx context.Context, req Request) (*Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}

	bodyBytes, contentType, err := encodeRequestBody(req.Body, req.ContentType)
	if err != nil {
		return nil, err
	}

	targetURL, err := t.buildURL(req.Path, req.Query)
	if err != nil {
		return nil, err
	}

	canRetry := isSafeHTTPMethod(method) || req.Idempotent
	retriedAuth := false
	retryAttempt := 0

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var usedToken string
		if !req.Unauthenticated && t.tokens != nil {
			tok, err := t.tokens.Token(ctx)
			if err != nil {
				return nil, err
			}
			usedToken = tok
		}

		resp, apiErr, netErr := t.doOnce(ctx, method, targetURL, req, bodyBytes, contentType, usedToken)

		if netErr != nil {
			// Never retry caller cancellation or deadline expiry.
			if ctx.Err() != nil || errors.Is(netErr, context.Canceled) || errors.Is(netErr, context.DeadlineExceeded) {
				return nil, netErr
			}
			if !canRetry || retryAttempt >= t.maxRetries {
				return nil, netErr
			}
			delay := t.backoffDelay(retryAttempt, 0)
			retryAttempt++
			if err := sleepWithContext(ctx, delay); err != nil {
				return nil, err
			}
			continue
		}

		if apiErr == nil {
			return resp, nil
		}

		// Single 401 recovery: invalidate cached token and replay once.
		if apiErr.StatusCode == http.StatusUnauthorized && !req.Unauthenticated && t.tokens != nil && !retriedAuth {
			retriedAuth = true
			if inv, ok := t.tokens.(tokenInvalidator); ok {
				inv.InvalidateToken(usedToken)
			} else {
				t.tokens.Invalidate()
			}
			continue
		}

		if isRetryableStatus(apiErr.StatusCode) && canRetry && retryAttempt < t.maxRetries {
			delay := t.backoffDelay(retryAttempt, apiErr.RetryAfter)
			retryAttempt++
			if err := sleepWithContext(ctx, delay); err != nil {
				return nil, err
			}
			continue
		}

		return nil, apiErr
	}
}

// DoJSON executes req and JSON-decodes a non-empty response body into dst when dst != nil.
func (t *Transport) DoJSON(ctx context.Context, req Request, dst any) error {
	resp, err := t.Do(ctx, req)
	if err != nil {
		return err
	}
	if dst == nil || len(bytes.TrimSpace(resp.Body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Body, dst); err != nil {
		return fmt.Errorf("d.universe: decode response JSON: %w", err)
	}
	return nil
}

func (t *Transport) doOnce(
	ctx context.Context,
	method string,
	targetURL string,
	req Request,
	bodyBytes []byte,
	contentType string,
	bearerToken string,
) (*Response, *APIError, error) {
	var bodyReader io.Reader
	if len(bodyBytes) > 0 {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("d.universe: build request: %w", err)
	}

	// Copy caller-provided headers first so SDK-managed headers remain consistent.
	for k, vals := range req.Headers {
		for _, v := range vals {
			httpReq.Header.Add(k, v)
		}
	}

	if httpReq.Header.Get("User-Agent") == "" {
		httpReq.Header.Set("User-Agent", t.userAgent)
	}
	if accept := req.Accept; accept != "" {
		httpReq.Header.Set("Accept", accept)
	} else if httpReq.Header.Get("Accept") == "" {
		httpReq.Header.Set("Accept", "application/json")
	}
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}
	if bearerToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	httpResp, err := t.httpClient.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("d.universe: http request failed: %w", err)
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("d.universe: read response body: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, ParseAPIError(httpResp, respBody, t.clock()), nil
	}

	return &Response{
		StatusCode: httpResp.StatusCode,
		Headers:    httpResp.Header.Clone(),
		Body:       respBody,
	}, nil, nil
}

func (t *Transport) buildURL(path string, query url.Values) (string, error) {
	var full string
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		full = path
	} else {
		if path != "" && !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		full = t.baseURL + path
	}

	u, err := url.Parse(full)
	if err != nil {
		return "", fmt.Errorf("d.universe: invalid request URL %q: %w", full, err)
	}
	if len(query) > 0 {
		merged := u.Query()
		for k, vals := range query {
			merged[k] = append([]string(nil), vals...)
		}
		u.RawQuery = merged.Encode()
	}
	return u.String(), nil
}

func (t *Transport) backoffDelay(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return retryAfter
	}
	exp := t.baseBackoff
	for i := 0; i < attempt; i++ {
		if exp >= t.maxBackoff/2 {
			exp = t.maxBackoff
			break
		}
		exp *= 2
	}
	if exp > t.maxBackoff {
		exp = t.maxBackoff
	}
	if exp <= 0 {
		return 0
	}
	// Full jitter over [0, exp].
	return time.Duration(rand.Int64N(int64(exp) + 1))
}

func encodeRequestBody(body any, explicitContentType string) ([]byte, string, error) {
	if body == nil {
		return nil, explicitContentType, nil
	}
	switch v := body.(type) {
	case []byte:
		ct := explicitContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		return v, ct, nil
	case string:
		ct := explicitContentType
		if ct == "" {
			ct = "text/plain; charset=utf-8"
		}
		return []byte(v), ct, nil
	case url.Values:
		ct := explicitContentType
		if ct == "" {
			ct = "application/x-www-form-urlencoded"
		}
		return []byte(v.Encode()), ct, nil
	case *MultipartBody:
		encoded, ct, err := v.Encode()
		if err != nil {
			return nil, "", err
		}
		if explicitContentType != "" {
			ct = explicitContentType
		}
		return encoded, ct, nil
	case MultipartBody:
		encoded, ct, err := v.Encode()
		if err != nil {
			return nil, "", err
		}
		if explicitContentType != "" {
			ct = explicitContentType
		}
		return encoded, ct, nil
	default:
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, "", fmt.Errorf("d.universe: encode request JSON: %w", err)
		}
		ct := explicitContentType
		if ct == "" {
			ct = "application/json"
		}
		return encoded, ct, nil
	}
}

func isSafeHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func isRetryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
