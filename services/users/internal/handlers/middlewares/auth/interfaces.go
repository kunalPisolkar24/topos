package auth

import (
	"context"

	"github.com/google/uuid"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
)

type SessionLookup interface {
	GetSessionByID(ctx context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error)
}
