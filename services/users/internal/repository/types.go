package repository

import (
	"context"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/usage"
)

type Repositories struct {
	Events        payments.PaymentEventRepository
	Customers     payments.PaymentCustomerRepository
	Addresses     payments.PaymentAddressRepository
	Subscriptions payments.PaymentSubscriptionRepository
	Transactions  payments.PaymentTransactionRepository
	Methods       payments.PaymentMethodRepository
	Usage         usage.UsageCounterRepository
	scoped        *Postgres
}

func (r Repositories) WithSavepoint(ctx context.Context, fn func(Repositories) error) error {
	if r.scoped == nil {
		return fn(r)
	}
	return r.scoped.WithSavepoint(ctx, fn)
}
