package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const minSigningSecretBytes = 16

// Sentinel verification errors returned by Verify, Sign, and Event.ParseData.
var (
	ErrMissingHeader    = errors.New("webhooks: missing required standard webhooks header")
	ErrInvalidSecret    = errors.New("webhooks: invalid signing secret")
	ErrInvalidTimestamp = errors.New("webhooks: invalid webhook timestamp")
	ErrTimestampExpired = errors.New("webhooks: webhook timestamp expired")
	ErrTimestampFuture  = errors.New("webhooks: webhook timestamp too far in the future")
	ErrInvalidSignature = errors.New("webhooks: invalid webhook signature")
	ErrInvalidPayload   = errors.New("webhooks: invalid webhook payload")
	ErrUnknownEventType = errors.New("webhooks: unknown webhook event type")
)

// Event is the verified thin, non-PII d. Universe webhook event envelope.
type Event struct {
	ID             string          `json:"id"`
	Type           EventType       `json:"type"`
	OccurredAt     time.Time       `json:"occurred_at"`
	OrganizationID string          `json:"organization_id"`
	HubID          string          `json:"hub_id,omitempty"`
	ResourceType   ResourceType    `json:"resource_type"`
	ResourceID     string          `json:"resource_id"`
	Data           json.RawMessage `json:"data"`
}

// ParseData decodes Event.Data into the concrete generated payload struct for
// Event.Type (e.g., *OrderPaidData, *StockUpdatedData, *WebhookTestData).
func (e *Event) ParseData() (any, error) {
	if e == nil {
		return nil, fmt.Errorf("%w: nil event", ErrInvalidPayload)
	}
	return UnmarshalEventData(e.Type, e.Data)
}

// DecodeData unmarshals Event.Data into dst.
func (e *Event) DecodeData(dst any) error {
	if e == nil {
		return fmt.Errorf("%w: nil event", ErrInvalidPayload)
	}
	if err := json.Unmarshal(e.Data, dst); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}
	return nil
}

type verifyConfig struct {
	tolerance time.Duration
	now       func() time.Time
}

// VerifyOption configures Verify behavior.
type VerifyOption func(*verifyConfig)

// WithTolerance overrides the replay-protection tolerance window (default ±5 minutes).
// Negative durations are clamped to 0.
func WithTolerance(d time.Duration) VerifyOption {
	return func(c *verifyConfig) {
		if d < 0 {
			d = 0
		}
		c.tolerance = d
	}
}

// WithNow supplies a custom clock function for deterministic replay-window verification.
func WithNow(fn func() time.Time) VerifyOption {
	return func(c *verifyConfig) {
		if fn != nil {
			c.now = fn
		}
	}
}

// Verify authenticates a Standard Webhooks delivery using constant-time HMAC-SHA256
// verification, enforces the replay-protection window (default ±5m), supports
// space-delimited rotated signatures ("v1,<new> v1,<old>"), and parses the Event envelope.
func Verify(payload []byte, headers http.Header, secret string, opts ...VerifyOption) (*Event, error) {
	cfg := verifyConfig{
		tolerance: DefaultTolerance,
		now:       time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	key, err := decodeSigningSecret(secret)
	if err != nil {
		return nil, err
	}

	webhookID := strings.TrimSpace(getHeaderCaseInsensitive(headers, HeaderID))
	if webhookID == "" {
		return nil, fmt.Errorf("%w: %s", ErrMissingHeader, HeaderID)
	}

	timestampRaw := strings.TrimSpace(getHeaderCaseInsensitive(headers, HeaderTimestamp))
	if timestampRaw == "" {
		return nil, fmt.Errorf("%w: %s", ErrMissingHeader, HeaderTimestamp)
	}

	signatureHeader := strings.TrimSpace(getHeaderCaseInsensitive(headers, HeaderSignature))
	if signatureHeader == "" {
		return nil, fmt.Errorf("%w: %s", ErrMissingHeader, HeaderSignature)
	}

	tsSec, err := strconv.ParseInt(timestampRaw, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidTimestamp, err)
	}

	now := cfg.now()
	ts := time.Unix(tsSec, 0)
	diff := now.Sub(ts)
	if diff > cfg.tolerance {
		return nil, ErrTimestampExpired
	}
	if diff < -cfg.tolerance {
		return nil, ErrTimestampFuture
	}

	expected := SignatureVersion + "," + computeV1Signature(key, webhookID, timestampRaw, payload)
	expectedBytes := []byte(expected)

	matched := 0
	for _, tok := range strings.Fields(signatureHeader) {
		if subtle.ConstantTimeCompare(expectedBytes, []byte(tok)) == 1 {
			matched = 1
		}
	}
	if matched != 1 {
		return nil, ErrInvalidSignature
	}

	var event Event
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}
	if err := validateEventEnvelope(&event); err != nil {
		return nil, err
	}

	return &event, nil
}

// Sign computes a Standard Webhooks webhook-signature header value for one or more
// whsec_ signing secrets (useful for testing webhook handlers locally).
func Sign(secrets []string, webhookID string, timestamp time.Time, payload []byte) (string, error) {
	if len(secrets) == 0 {
		return "", ErrInvalidSecret
	}
	ts := strconv.FormatInt(timestamp.Unix(), 10)
	parts := make([]string, 0, len(secrets))
	for _, secret := range secrets {
		key, err := decodeSigningSecret(secret)
		if err != nil {
			return "", err
		}
		parts = append(parts, SignatureVersion+","+computeV1Signature(key, webhookID, ts, payload))
	}
	return strings.Join(parts, " "), nil
}

func decodeSigningSecret(secret string) ([]byte, error) {
	trimmed := strings.TrimSpace(secret)
	if !strings.HasPrefix(trimmed, SecretPrefix) {
		return nil, ErrInvalidSecret
	}
	encoded := strings.TrimPrefix(trimmed, SecretPrefix)
	if encoded == "" {
		return nil, ErrInvalidSecret
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) < minSigningSecretBytes {
		return nil, ErrInvalidSecret
	}
	return key, nil
}

func computeV1Signature(key []byte, webhookID, timestamp string, payload []byte) string {
	mac := hmac.New(sha256.New, key)
	// hash.Hash.Write never returns an error.
	_, _ = mac.Write([]byte(webhookID))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// getHeaderCaseInsensitive checks canonical http.Header.Get first, then falls back
// to a case-insensitive scan so non-canonicalized http.Header map literals also work.
func getHeaderCaseInsensitive(headers http.Header, name string) string {
	if headers == nil {
		return ""
	}
	if v := headers.Get(name); v != "" {
		return v
	}
	for k, vals := range headers {
		if strings.EqualFold(k, name) && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func validateEventEnvelope(e *Event) error {
	if e.ID == "" || e.Type == "" || e.OccurredAt.IsZero() ||
		e.OrganizationID == "" || e.ResourceType == "" || e.ResourceID == "" {
		return fmt.Errorf("%w: missing required envelope fields", ErrInvalidPayload)
	}
	trimmedData := strings.TrimSpace(string(e.Data))
	if len(trimmedData) == 0 || trimmedData[0] != '{' {
		return fmt.Errorf("%w: data must be a JSON object", ErrInvalidPayload)
	}
	return nil
}
