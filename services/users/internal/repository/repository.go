// Package repository adapts the generated sqlc queries to the service's domain models.
package repository

import (
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type Postgres struct {
	*users.UserStore
	*sessions.SessionStore
	*auth.AuthStore
}

var (
	_ users.UserRepository        = (*users.UserStore)(nil)
	_ sessions.SessionRepository  = (*sessions.SessionStore)(nil)
	_ auth.AuthIdentityRepository = (*auth.AuthStore)(nil)
	_ auth.RegistrationRepository = (*auth.AuthStore)(nil)
)

func New(queries sqlc.Querier) *Postgres {
	return &Postgres{
		UserStore:    users.NewStore(queries),
		SessionStore: sessions.NewStore(queries),
		AuthStore:    auth.NewStore(queries),
	}
}
