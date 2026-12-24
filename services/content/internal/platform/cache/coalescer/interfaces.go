package coalescer

import "context"

type Coalescer interface {
	Do(ctx context.Context, key string, fn func(context.Context) (any, error)) (any, error)
}
