package implementations

import (
	"context"

	"example.com/gopay/payments/interfaces"
	"github.com/stripe/stripe-go/v84"
	"github.com/stripe/stripe-go/v84/checkout/session"
)

type StripePayment struct {
	client *stripe.Client
}

func NewStripePayment(client *stripe.Client) *StripePayment {
	return &StripePayment{
		client: client,
	}
}

func (st *StripePayment) createCheckoutSession(amount int64, currency, customerEmail, successUrl, cancelUrl, stripeSecret string) (*stripe.CheckoutSession, error) {

	stripe.Key = stripeSecret

	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
		}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String(currency),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("Your Product/Service"),
					},
					UnitAmount: stripe.Int64(amount), // In cents
				},
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(successUrl),
		CancelURL:  stripe.String(cancelUrl),
	}

	if customerEmail != "" {
		params.CustomerEmail = stripe.String(customerEmail)
	}

	return session.New(params)
}

func (st *StripePayment) verifySession(sessionId string) (bool, error) {
	sess, err := session.Get(sessionId, nil)
	if err != nil {
		return false, err
	}
	return sess.PaymentStatus == stripe.CheckoutSessionPaymentStatusPaid, nil
}

func (st *StripePayment) ProcessPayment(ctx context.Context, req interfaces.PaymentRequest, cfg interfaces.ProviderConfig) (interfaces.PaymentResult, error) {
	stripe.Key = cfg.APIKey

	amount := req.AmountCents
	currency := req.Currency
	cEmail := req.CustomerID
	resUrl := "http://localhost:8080/v1/"

	sess, err := st.createCheckoutSession(amount, currency, cEmail, resUrl+"success", resUrl+"cancel", cfg.APIKey)
	if err != nil {
		return interfaces.PaymentResult{}, err
	}

	return interfaces.PaymentResult{
		Provider:    "stripe",
		Status:      "pending",
		URL:         sess.URL,
		RawResponse: sess,
	}, nil
}

func (st *StripePayment) VerifyPayment(ctx context.Context, sessionID string) (bool, error) {
	return st.verifySession(sessionID)
}
