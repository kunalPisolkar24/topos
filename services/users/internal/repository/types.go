package repository

import (
	"context"
)

type Repositories struct {
	scoped *Postgres
}

func (r Repositories) WithSavepoint(ctx context.Context, fn func(Repositories) error) error {
	if r.scoped == nil {
		return fn(r)
	}
	return r.scoped.WithSavepoint(ctx, fn)
}
