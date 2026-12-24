package sessions

import "github.com/kunalPisolkar24/topos/services/users/internal/platform/db/sqlc"

type SessionStore struct {
	queries sqlc.Querier
}

func NewStore(queries sqlc.Querier) *SessionStore {
	return &SessionStore{queries: queries}
}
