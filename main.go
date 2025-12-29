package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/gopay/config"
	"example.com/gopay/payments"
	"example.com/gopay/payments/implementations"
	"example.com/gopay/payments/interfaces"
	_ "github.com/joho/godotenv/autoload"
	"github.com/stripe/stripe-go/v84"
)

func main() {
	cfg := config.LoadConfig()

	if cfg.StripeApiKey == "" {
		fmt.Fprintln(os.Stderr, "missing STRIPE_API_KEY")
		os.Exit(1)
	}

	reg := payments.NewProviderRegistry()
	stripeClient := stripe.NewClient(cfg.StripeApiKey)
	reg.Register("stripe", func(cfg interfaces.ProviderConfig) (interfaces.PaymentProcessor, error) {
		return implementations.NewStripePayment(stripeClient), nil
	})

	stripeCfg := interfaces.ProviderConfig{
		Name:   "stripe",
		APIKey: cfg.StripeApiKey,
	}
	svc := payments.NewPaymentService(reg, stripeCfg, cfg.PaymentBaseUrl)
	router := payments.NewRouter(svc)

	srv := &http.Server{Addr: ":8080", Handler: router}

	shutDownChan := make(chan bool, 1)

	go func() {
		fmt.Println("Listening on ", ":8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}

		time.Sleep(1 * time.Millisecond)

		log.Println("Stopped serving new connections")
		shutDownChan <- true
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGINT)

	<-sigChan

	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownRelease()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP shutdown error: %v", err)
	}

	<-shutDownChan
	log.Println("Graceful shutdown complete.")
}
