package db

import "context"

type Database interface {
	Ping(ctx context.Context) error
	Disconnect(ctx context.Context) error
}

type Transactor interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
