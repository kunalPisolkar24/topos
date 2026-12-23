package sessions

import (
	"context"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type UserCacheInvalidator interface {
	Invalidate(ctx context.Context, id uuid.UUID) error
}

type SessionService interface {
	Logout(ctx context.Context, userID, sessionID uuid.UUID) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error
	ListSessions(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error)
	Cleanup(ctx context.Context, batchLimit int) (int, error)
}
