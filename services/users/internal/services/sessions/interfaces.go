package sessions

import (
	"context"

	"github.com/google/uuid"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
)

type UserCacheInvalidator interface {
	Invalidate(ctx context.Context, id uuid.UUID) error
}

type SessionService interface {
	Logout(ctx context.Context, userID, sessionID uuid.UUID) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error
	ListSessions(ctx context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error)
	Cleanup(ctx context.Context, batchLimit int) (int, error)
}
