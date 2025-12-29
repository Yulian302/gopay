package implementations

import (
	"github.com/stripe/stripe-go/v84"
)

type PayPalPayment struct {
	client *stripe.Client
}

func NewPayPalPayment(client *stripe.Client) *PayPalPayment {
	return &PayPalPayment{
		client: client,
	}
}
