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
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type Postgres struct {
	*users.UserStore
	*sessions.SessionStore
	*auth.AuthStore

	queries sqlc.Querier
	pool    *pgxpool.Pool
	tx      pgx.Tx
}

var (
	_ users.UserRepository        = (*users.UserStore)(nil)
	_ sessions.SessionRepository  = (*sessions.SessionStore)(nil)
	_ auth.AuthIdentityRepository = (*auth.AuthStore)(nil)
	_ auth.RegistrationRepository = (*auth.AuthStore)(nil)
	_ Transactor                  = (*Postgres)(nil)
)

func New(queries sqlc.Querier, pool *pgxpool.Pool) *Postgres {
	return &Postgres{
		UserStore:    users.NewStore(queries),
		SessionStore: sessions.NewStore(queries),
		AuthStore:    auth.NewStore(queries),
		queries:      queries,
		pool:         pool,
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
