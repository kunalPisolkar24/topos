package repository

import (
	"context"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/usage"
)

type Repositories struct {
	Usage  usage.UsageCounterRepository
	scoped *Postgres
}

func (r Repositories) WithSavepoint(ctx context.Context, fn func(Repositories) error) error {
	if r.scoped == nil {
		return fn(r)
	}
	return r.scoped.WithSavepoint(ctx, fn)
}
