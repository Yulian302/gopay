package interfaces

import (
	"context"
)

type PaymentProcessor interface {
	ProcessPayment(ctx context.Context, req PaymentRequest, cfg ProviderConfig) (PaymentResult, error)
	VerifyPayment(ctx context.Context, sessionID string) (bool, error)
}

type ProviderConstructor func(cfg ProviderConfig) (PaymentProcessor, error)

type ProviderConfig struct {
	Name    string
	APIKey  string
	Options map[string]string
}

type Registry map[string]ProviderConstructor

type PaymentRequest struct {
	AmountCents    int64             `json:"amount_cents"`
	Currency       string            `json:"currency"`
	CustomerID     string            `json:"customer_id,omitempty"`
	PaymentMethod  string            `json:"payment_method,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	SuccessURL     string            `json:"success_url,omitempty"`
	CancelURL      string            `json:"cancel_url,omitempty"`
}

type PaymentResult struct {
	Provider      string      `json:"provider"`
	TransactionID string      `json:"transaction_id,omitempty"`
	Status        string      `json:"status"`
	URL           string      `json:"url,omitempty"`
	RawResponse   interface{} `json:"raw_response,omitempty"`
}
