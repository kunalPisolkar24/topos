package payments

import "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"

type PaymentStore struct {
	queries sqlc.Querier
}

func NewStore(queries sqlc.Querier) *PaymentStore {
	return &PaymentStore{queries: queries}
}
