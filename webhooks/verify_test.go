package webhooks_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/code-visionary/d.universe-go/webhooks"
)

type contractFile struct {
	Events             []contractEvent         `json:"events"`
	SigningTestVectors []contractSigningVector `json:"signing_test_vectors"`
}

type contractEvent struct {
	Type           string          `json:"type"`
	ExamplePayload json.RawMessage `json:"example_payload"`
}

type contractSigningVector struct {
	Name                  string            `json:"name"`
	Description           string            `json:"description"`
	Secret                string            `json:"secret"`
	WebhookID             string            `json:"webhook_id"`
	Timestamp             int64             `json:"timestamp"`
	Now                   int64             `json:"now"`
	ToleranceSeconds      int64             `json:"tolerance_seconds"`
	Headers               map[string]string `json:"headers"`
	Payload               string            `json:"payload"`
	ExpectedValid         bool              `json:"expected_valid"`
	ExpectedFailureReason *string           `json:"expected_failure_reason"`
}

func loadWebhooksContract(t *testing.T) contractFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "spec", "dapp-api-universe-webhooks.json"))
	if err != nil {
		t.Fatalf("read webhooks contract: %v", err)
	}
	var c contractFile
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("unmarshal webhooks contract: %v", err)
	}
	return c
}

func TestVerifyContractSigningVectors(t *testing.T) {
	contract := loadWebhooksContract(t)
	if len(contract.SigningTestVectors) != 8 {
		t.Fatalf("expected 8 contract signing vectors, got %d", len(contract.SigningTestVectors))
	}

	reasonToSentinel := map[string]error{
		"signature_mismatch": webhooks.ErrInvalidSignature,
		"timestamp_expired":  webhooks.ErrTimestampExpired,
		"timestamp_future":   webhooks.ErrTimestampFuture,
		"invalid_secret":     webhooks.ErrInvalidSecret,
	}

	for _, vec := range contract.SigningTestVectors {
		t.Run(vec.Name, func(t *testing.T) {
			headers := make(http.Header)
			for k, v := range vec.Headers {
				headers.Set(k, v)
			}

			ev, err := webhooks.Verify(
				[]byte(vec.Payload),
				headers,
				vec.Secret,
				webhooks.WithNow(func() time.Time { return time.Unix(vec.Now, 0).UTC() }),
				webhooks.WithTolerance(time.Duration(vec.ToleranceSeconds)*time.Second),
			)

			if vec.ExpectedValid {
				if err != nil {
					t.Fatalf("expected valid vector %q, got error: %v", vec.Name, err)
				}
				if ev == nil {
					t.Fatalf("expected non-nil event for %q", vec.Name)
				}
				if ev.ID != vec.WebhookID {
					t.Errorf("event ID = %q, want %q", ev.ID, vec.WebhookID)
				}
				if ev.Type != webhooks.EventOrderPaid {
					t.Errorf("event type = %q, want %q", ev.Type, webhooks.EventOrderPaid)
				}
				parsed, err := ev.ParseData()
				if err != nil {
					t.Fatalf("ParseData failed: %v", err)
				}
				paid, ok := parsed.(*webhooks.OrderPaidData)
				if !ok {
					t.Fatalf("expected *OrderPaidData, got %T", parsed)
				}
				if paid.TotalCentAmount != 15000 || paid.CurrencyCode != "BRL" {
					t.Errorf("unexpected OrderPaidData: %+v", paid)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected vector %q to fail, but Verify succeeded", vec.Name)
			}
			if vec.ExpectedFailureReason == nil {
				t.Fatalf("vector %q has expected_valid=false but nil expected_failure_reason", vec.Name)
			}
			wantErr, ok := reasonToSentinel[*vec.ExpectedFailureReason]
			if !ok {
				t.Fatalf("unmapped failure reason %q", *vec.ExpectedFailureReason)
			}
			if !errors.Is(err, wantErr) {
				t.Errorf("vector %q error = %v, want errors.Is(_, %v)", vec.Name, err, wantErr)
			}
		})
	}
}

func TestVerifyAll20CuratedContractEvents(t *testing.T) {
	contract := loadWebhooksContract(t)
	if len(contract.Events) != 20 {
		t.Fatalf("expected 20 curated events in contract, got %d", len(contract.Events))
	}
	if len(webhooks.AllEventTypes()) != 20 {
		t.Fatalf("expected 20 generated EventType constants, got %d", len(webhooks.AllEventTypes()))
	}

	const secret = "whsec_ZGFwcC11bml2ZXJzZS10ZXN0LXNlY3JldC1rZXktMDE="
	now := time.Unix(1796990400, 0).UTC()

	for _, evDef := range contract.Events {
		t.Run(evDef.Type, func(t *testing.T) {
			if !webhooks.IsKnownEventType(webhooks.EventType(evDef.Type)) {
				t.Fatalf("event %q is not registered in IsKnownEventType", evDef.Type)
			}

			var envelopeMeta struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(evDef.ExamplePayload, &envelopeMeta); err != nil {
				t.Fatalf("unmarshal example envelope: %v", err)
			}

			sig, err := webhooks.Sign([]string{secret}, envelopeMeta.ID, now, evDef.ExamplePayload)
			if err != nil {
				t.Fatalf("Sign failed: %v", err)
			}

			headers := http.Header{}
			headers.Set(webhooks.HeaderID, envelopeMeta.ID)
			headers.Set(webhooks.HeaderTimestamp, strconv.FormatInt(now.Unix(), 10))
			headers.Set(webhooks.HeaderSignature, sig)

			ev, err := webhooks.Verify(
				evDef.ExamplePayload,
				headers,
				secret,
				webhooks.WithNow(func() time.Time { return now }),
			)
			if err != nil {
				t.Fatalf("Verify failed for %q: %v", evDef.Type, err)
			}
			if string(ev.Type) != evDef.Type {
				t.Errorf("ev.Type = %q, want %q", ev.Type, evDef.Type)
			}

			parsed, err := ev.ParseData()
			if err != nil {
				t.Fatalf("ParseData failed for %q: %v", evDef.Type, err)
			}
			if parsed == nil {
				t.Fatalf("ParseData returned nil for %q", evDef.Type)
			}
		})
	}
}

func TestVerifyEdgeCases(t *testing.T) {
	const secret = "whsec_ZGFwcC11bml2ZXJzZS10ZXN0LXNlY3JldC1rZXktMDE="
	ts := time.Unix(1796990400, 0).UTC()
	validPayload := []byte(`{"id":"evt-1","type":"webhook.test","occurred_at":"2026-12-11T12:00:00Z","organization_id":"org-1","resource_type":"webhook_endpoint","resource_id":"ep-1","data":{"endpoint_id":"ep-1","integration_id":"int-1","message":"ping"}}`)
	validSig, err := webhooks.Sign([]string{secret}, "evt-1", ts, validPayload)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	makeHeaders := func() http.Header {
		h := http.Header{}
		h.Set("webhook-id", "evt-1")
		h.Set("webhook-timestamp", strconv.FormatInt(ts.Unix(), 10))
		h.Set("webhook-signature", validSig)
		return h
	}

	tests := []struct {
		name    string
		payload []byte
		headers http.Header
		secret  string
		now     time.Time
		tol     time.Duration
		wantErr error
	}{
		{
			name:    "non-canonical mixed-case header map literal",
			payload: validPayload,
			headers: http.Header{
				"wEbHoOk-Id":        {"evt-1"},
				"WEBHOOK-TIMESTAMP": {strconv.FormatInt(ts.Unix(), 10)},
				"webhook-signature": {validSig},
			},
			secret: secret,
			now:    ts,
			tol:    webhooks.DefaultTolerance,
		},
		{
			name:    "exact positive tolerance boundary allowed",
			payload: validPayload,
			headers: makeHeaders(),
			secret:  secret,
			now:     ts.Add(300 * time.Second),
			tol:     300 * time.Second,
		},
		{
			name:    "exact negative tolerance boundary allowed",
			payload: validPayload,
			headers: makeHeaders(),
			secret:  secret,
			now:     ts.Add(-300 * time.Second),
			tol:     300 * time.Second,
		},
		{
			name:    "missing webhook-id",
			payload: validPayload,
			headers: func() http.Header { h := makeHeaders(); h.Del("webhook-id"); return h }(),
			secret:  secret,
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrMissingHeader,
		},
		{
			name:    "missing webhook-timestamp",
			payload: validPayload,
			headers: func() http.Header { h := makeHeaders(); h.Del("webhook-timestamp"); return h }(),
			secret:  secret,
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrMissingHeader,
		},
		{
			name:    "missing webhook-signature",
			payload: validPayload,
			headers: func() http.Header { h := makeHeaders(); h.Del("webhook-signature"); return h }(),
			secret:  secret,
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrMissingHeader,
		},
		{
			name:    "invalid non-integer timestamp",
			payload: validPayload,
			headers: func() http.Header { h := makeHeaders(); h.Set("webhook-timestamp", "not-a-number"); return h }(),
			secret:  secret,
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrInvalidTimestamp,
		},
		{
			name:    "invalid secret bad base64",
			payload: validPayload,
			headers: makeHeaders(),
			secret:  "whsec_%%%not-base64%%%",
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrInvalidSecret,
		},
		{
			name:    "invalid secret too short",
			payload: validPayload,
			headers: makeHeaders(),
			secret:  "whsec_c2hvcnQ=", // "short" (5 bytes < 16)
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrInvalidSecret,
		},
		{
			name:    "invalid JSON payload with valid signature",
			payload: []byte(`not-json`),
			headers: func() http.Header {
				bad := []byte(`not-json`)
				sig, _ := webhooks.Sign([]string{secret}, "evt-1", ts, bad)
				h := makeHeaders()
				h.Set("webhook-signature", sig)
				return h
			}(),
			secret:  secret,
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrInvalidPayload,
		},
		{
			name:    "missing required envelope fields",
			payload: []byte(`{"id":"evt-1","type":"webhook.test","data":{}}`),
			headers: func() http.Header {
				bad := []byte(`{"id":"evt-1","type":"webhook.test","data":{}}`)
				sig, _ := webhooks.Sign([]string{secret}, "evt-1", ts, bad)
				h := makeHeaders()
				h.Set("webhook-signature", sig)
				return h
			}(),
			secret:  secret,
			now:     ts,
			tol:     webhooks.DefaultTolerance,
			wantErr: webhooks.ErrInvalidPayload,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := webhooks.Verify(
				tt.payload,
				tt.headers,
				tt.secret,
				webhooks.WithNow(func() time.Time { return tt.now }),
				webhooks.WithTolerance(tt.tol),
			)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
		})
	}
}

func TestVerifyUnknownFutureEventForwardCompatible(t *testing.T) {
	const secret = "whsec_ZGFwcC11bml2ZXJzZS10ZXN0LXNlY3JldC1rZXktMDE="
	ts := time.Unix(1796990400, 0).UTC()
	payload := []byte(`{"id":"evt-99","type":"future.event","occurred_at":"2026-12-11T12:00:00Z","organization_id":"org-1","resource_type":"order","resource_id":"ord-1","data":{"custom":"ok"}}`)
	sig, err := webhooks.Sign([]string{secret}, "evt-99", ts, payload)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	h := http.Header{}
	h.Set("webhook-id", "evt-99")
	h.Set("webhook-timestamp", strconv.FormatInt(ts.Unix(), 10))
	h.Set("webhook-signature", sig)

	ev, err := webhooks.Verify(payload, h, secret, webhooks.WithNow(func() time.Time { return ts }))
	if err != nil {
		t.Fatalf("Verify should accept unknown future event types, got: %v", err)
	}
	if _, err := ev.ParseData(); !errors.Is(err, webhooks.ErrUnknownEventType) {
		t.Fatalf("ParseData error = %v, want ErrUnknownEventType", err)
	}
	var custom struct {
		Custom string `json:"custom"`
	}
	if err := ev.DecodeData(&custom); err != nil {
		t.Fatalf("DecodeData failed: %v", err)
	}
	if custom.Custom != "ok" {
		t.Errorf("custom.Custom = %q, want %q", custom.Custom, "ok")
	}
}
