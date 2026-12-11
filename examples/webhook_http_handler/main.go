package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/code-visionary/d.universe-go/webhooks"
)

func main() {
	secret := os.Getenv("DUNIVERSE_WEBHOOK_SECRET")
	if secret == "" {
		log.Fatal("DUNIVERSE_WEBHOOK_SECRET is required (whsec_...)")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /webhooks/duniverse", func(w http.ResponseWriter, r *http.Request) {
		defer func() { _ = r.Body.Close() }()
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}

		event, err := webhooks.Verify(body, r.Header, secret)
		if err != nil {
			switch {
			case errors.Is(err, webhooks.ErrMissingHeader),
				errors.Is(err, webhooks.ErrInvalidTimestamp),
				errors.Is(err, webhooks.ErrTimestampExpired),
				errors.Is(err, webhooks.ErrTimestampFuture),
				errors.Is(err, webhooks.ErrInvalidSignature):
				http.Error(w, "unauthorized webhook", http.StatusUnauthorized)
			default:
				http.Error(w, "invalid webhook payload", http.StatusBadRequest)
			}
			return
		}

		data, err := event.ParseData()
		if err != nil && !errors.Is(err, webhooks.ErrUnknownEventType) {
			http.Error(w, "invalid event data", http.StatusBadRequest)
			return
		}

		switch payload := data.(type) {
		case *webhooks.OrderPaidData:
			log.Printf("order.paid order=%s total_cents=%d %s", payload.OrderID, payload.TotalCentAmount, payload.CurrencyCode)
		case *webhooks.StockLowData:
			log.Printf("stock.low variant=%s available=%d threshold=%d", payload.VariantID, payload.Available, payload.LowStockThreshold)
		default:
			log.Printf("received event id=%s type=%s resource=%s/%s", event.ID, event.Type, event.ResourceType, event.ResourceID)
		}

		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, "ok")
	})

	addr := ":8080"
	log.Printf("listening for d. Universe webhooks on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
