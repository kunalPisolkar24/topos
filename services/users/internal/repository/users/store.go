package users

import "github.com/kunalPisolkar24/topos/services/users/internal/platform/db/sqlc"

type UserStore struct {
	queries sqlc.Querier
}

func NewStore(queries sqlc.Querier) *UserStore {
	return &UserStore{queries: queries}
}
