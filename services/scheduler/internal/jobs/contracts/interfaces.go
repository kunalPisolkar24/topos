package contracts

import "context"

type Poster interface {
	Post(ctx context.Context, path string, body any) ([]byte, error)
}

type Clients struct {
	Users   Poster
	Content Poster
}

type Job interface {
	Name() string
	Run(ctx context.Context, clients Clients, params Parameters) (Result, error)
}
