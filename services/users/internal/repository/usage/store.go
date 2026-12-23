package usage

import "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"

type UsageStore struct {
	queries sqlc.Querier
}

func NewStore(queries sqlc.Querier) *UsageStore {
	return &UsageStore{queries: queries}
}
