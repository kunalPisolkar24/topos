package contracts

import "context"

type Poster interface {
	Post(ctx context.Context, path string, body any) ([]byte, error)
}

type Job interface {
	Name() string
	Run(ctx context.Context, client Poster, params Parameters) (Result, error)
}
