package auth

import (
	"context"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type SessionLookup interface {
	GetSessionByID(ctx context.Context, id uuid.UUID) (authmodels.SessionLookup, error)
}
