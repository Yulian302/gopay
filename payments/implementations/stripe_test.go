package implementations

import (
	"context"
	"fmt"
	"os"
	"testing"

	"example.com/gopay/config"
	"example.com/gopay/payments/interfaces"
	"github.com/stripe/stripe-go/v84"

	"github.com/stretchr/testify/assert"
)

var (
	cfg           config.Config
	stripePayment *StripePayment
)

func TestMain(m *testing.M) {
	cfg = config.LoadConfig()

	fmt.Printf("Stripe key: %s\n", cfg.StripeApiKey)

	stripeClient := stripe.NewClient(cfg.StripeApiKey)
	stripePayment = NewStripePayment(stripeClient)

	os.Exit(m.Run())
}

func TestCreateSession(t *testing.T) {
	req := interfaces.PaymentRequest{
		AmountCents: 500,
		Currency:    "usd",
		CustomerID:  "test@example.com",
	}
	stripeConfig := interfaces.ProviderConfig{
		Name:   "stripe",
		APIKey: cfg.StripeApiKey,
	}
	sess, err := stripePayment.ProcessPayment(context.TODO(), req, stripeConfig)
	if err != nil {
		t.Error(err)
	}

	fmt.Println(sess.URL)

	assert.NotNil(t, sess)
}
