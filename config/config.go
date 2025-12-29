package config

type Config struct {
	StripeApiKey   string
	PaymentBaseUrl string
	httpAddr       string
	httpHost       string
}

func LoadConfig() Config {
	stripeApiKey := EnvVar("STRIPE_API_KEY", "")
	paymentBaseUrl := EnvVar("PAYMENT_BASE_URL", "/v1")

	httpAddr := EnvVar("HTTP_ADDR", ":8080")
	httpHost := EnvVar("HTTP_HOST", "localhost")

	return Config{
		StripeApiKey:   stripeApiKey,
		PaymentBaseUrl: paymentBaseUrl,
		httpAddr:       httpAddr,
		httpHost:       httpHost,
	}
}
