package payments

import (
	"context"

	"example.com/gopay/payments/interfaces"
)

type PaymentService struct {
	registry       *ProviderRegistry
	providerCfg    interfaces.ProviderConfig
	paymentBaseUrl string
}

func NewPaymentService(reg *ProviderRegistry, provCfg interfaces.ProviderConfig, payBaseUrl string) *PaymentService {
	return &PaymentService{
		registry:       reg,
		providerCfg:    provCfg,
		paymentBaseUrl: payBaseUrl,
	}
}

func (svc *PaymentService) HandlePayment(ctx context.Context, cfg interfaces.ProviderConfig, amount int64, currency, customerEmail string) (interfaces.PaymentResult, error) {
	proc, err := svc.registry.Get(cfg.Name, cfg)
	if err != nil {
		return interfaces.PaymentResult{}, err
	}

	req := interfaces.PaymentRequest{
		AmountCents: amount,
		Currency:    currency,
		CustomerID:  customerEmail,
	}

	res, err := proc.ProcessPayment(ctx, req, cfg)
	if err != nil {
		return interfaces.PaymentResult{}, err
	}

	return res, nil
}

func (svc *PaymentService) VerifyPaymentSession(ctx context.Context, cfg interfaces.ProviderConfig, sessionID string) (bool, error) {
	proc, err := svc.registry.Get(cfg.Name, cfg)
	if err != nil {
		return false, err
	}

	return proc.VerifyPayment(ctx, sessionID)
}
