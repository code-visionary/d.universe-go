package webhooks_test

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/code-visionary/d.universe-go/webhooks"
)

func ExampleVerify() {
	const secret = "whsec_ZGFwcC11bml2ZXJzZS10ZXN0LXNlY3JldC1rZXktMDE="
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	payload := []byte(`{"id":"evt-1","type":"stock.low","occurred_at":"2026-12-11T12:00:00Z","organization_id":"org-1","hub_id":"hub-1","resource_type":"stock_balance","resource_id":"sb-1","data":{"available":2,"held":1,"hub_id":"hub-1","low_stock_threshold":5,"on_hand":3,"stock_balance_id":"sb-1","variant_id":"var-1"}}`)

	sig, err := webhooks.Sign([]string{secret}, "evt-1", now, payload)
	if err != nil {
		panic(err)
	}
	headers := http.Header{}
	headers.Set(webhooks.HeaderID, "evt-1")
	headers.Set(webhooks.HeaderTimestamp, strconv.FormatInt(now.Unix(), 10))
	headers.Set(webhooks.HeaderSignature, sig)

	event, err := webhooks.Verify(payload, headers, secret, webhooks.WithNow(func() time.Time { return now }))
	if err != nil {
		panic(err)
	}
	data, err := event.ParseData()
	if err != nil {
		panic(err)
	}
	if low, ok := data.(*webhooks.StockLowData); ok {
		fmt.Printf("%s variant=%s available=%d\n", event.Type, low.VariantID, low.Available)
	}
	// Output:
	// stock.low variant=var-1 available=2
}
