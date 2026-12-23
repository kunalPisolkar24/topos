// Package repository adapts the generated sqlc queries to the service's domain models.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/usage"
)

type Postgres struct {
	*auth.AuthStore
	*usage.UsageStore

	queries sqlc.Querier
	pool    *pgxpool.Pool
	tx      pgx.Tx
}

var (
	_ auth.UserRepository          = (*auth.AuthStore)(nil)
	_ auth.AuthIdentityRepository  = (*auth.AuthStore)(nil)
	_ auth.SessionRepository       = (*auth.AuthStore)(nil)
	_ usage.UsageCounterRepository = (*usage.UsageStore)(nil)
	_ Transactor                   = (*Postgres)(nil)
)

func New(queries sqlc.Querier, pool *pgxpool.Pool) *Postgres {
	return &Postgres{
		AuthStore:  auth.NewStore(queries),
		UsageStore: usage.NewStore(queries),
		queries:    queries,
		pool:       pool,
	}
}

func (r *Postgres) WithTx(ctx context.Context, fn func(Repositories) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repository: begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	scoped := New(sqlc.New(tx), r.pool)
	scoped.tx = tx
	if err := fn(newRepositories(scoped)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func newRepositories(scoped *Postgres) Repositories {
	return Repositories{
		Usage:  scoped,
		scoped: scoped,
	}
}

func (r *Postgres) WithSavepoint(ctx context.Context, fn func(Repositories) error) error {
	if r.tx == nil {
		return errors.New("repository: savepoint outside transaction")
	}
	savepoint, err := r.tx.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repository: begin savepoint: %w", err)
	}
	scoped := New(sqlc.New(savepoint), r.pool)
	scoped.tx = savepoint
	if err := fn(newRepositories(scoped)); err != nil {
		_ = savepoint.Rollback(ctx)
		return err
	}
	return savepoint.Commit(ctx)
}
