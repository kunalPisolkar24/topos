package contracts

import "context"

type Poster interface {
	Post(ctx context.Context, path string, body any) ([]byte, error)
}

type Publisher interface {
	Publish(ctx context.Context, msg Message) error
}

type Clients struct {
	Users     Poster
	Content   Poster
	AI        Poster
	Publisher Publisher
}

type Job interface {
	Name() string
	Run(ctx context.Context, clients Clients, params Parameters) (Result, error)
}
