package auth

import "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"

type AuthStore struct {
	queries sqlc.Querier
}

func NewStore(queries sqlc.Querier) *AuthStore {
	return &AuthStore{queries: queries}
}
