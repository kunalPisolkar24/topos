package db

import "context"

type Database interface {
	Ping(ctx context.Context) error
	Disconnect(ctx context.Context) error
}

// Transactor runs a function inside a Mongo multi-document
// transaction, handing it a session-carrying context: every
// repository operation composed on that context joins the
// transaction. The callback must be idempotent — the driver may
// re-run it after a transient failure — and must not perform
// side effects outside Mongo.
type Transactor interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
