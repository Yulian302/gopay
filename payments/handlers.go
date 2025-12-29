package payments

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"example.com/gopay/payments/models"
)

var ErrDuplicate = errors.New("duplicate transaction")

func NewRouter(svc *PaymentService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/v1/payment", makePaymentHandler(svc))
	mux.HandleFunc("/v1/webhook", makeWebhookHandler(svc))

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func makePaymentHandler(svc *PaymentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		provider := strings.TrimPrefix(r.URL.Path, "/v1/payments/")
		if provider == "" {
			http.Error(w, "missing provider in path", http.StatusBadRequest)
			return
		}

		var req models.PaymentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		amount := int64(math.Round(req.Amount * 100))

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		res, err := svc.HandlePayment(ctx, svc.providerCfg, int64(amount), req.Currency, req.Email)
		if errors.Is(err, ErrDuplicate) {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "duplicate", "result": res})
			return
		}
		if err != nil {
			http.Error(w, "payment failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(res)
	}
}

func makeWebhookHandler(svc *PaymentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// expect path: /v1/webhook/{provider}
		provider := strings.TrimPrefix(r.URL.Path, "/v1/webhook/")
		if provider == "" {
			http.Error(w, "missing provider in path", http.StatusBadRequest)
			return
		}

		var payload any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			// if non-json payloads expected, read raw bytes instead
			http.Error(w, "invalid webhook payload: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Minimal stub: translate/validate based on provider, then reconcile.
		// TODO: verify signatures and map provider events to domain events.
		_ = provider
		_ = payload

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}
}
