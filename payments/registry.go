package payments

import (
	"errors"

	"example.com/gopay/payments/interfaces"
)

var ErrProviderNotFound = errors.New("provider not found")

type ProviderRegistry struct {
	constructors interfaces.Registry
}

func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{constructors: make(interfaces.Registry)}
}

func (r *ProviderRegistry) Register(name string, ctor interfaces.ProviderConstructor) {
	r.constructors[name] = ctor
}

func (r *ProviderRegistry) Get(name string, cfg interfaces.ProviderConfig) (interfaces.PaymentProcessor, error) {
	ctor, ok := r.constructors[name]
	if !ok {
		return nil, ErrProviderNotFound
	}
	return ctor(cfg)
}
