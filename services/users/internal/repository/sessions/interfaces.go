package sessions

import (
	"context"

	"github.com/google/uuid"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
)

type SessionRepository interface {
	CreateSession(ctx context.Context, session sessionsmodels.Session) error
	GetSessionByID(ctx context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error)
	TouchSession(ctx context.Context, in TouchSessionInput) (bool, error)
	ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error)
	RevokeSession(ctx context.Context, id, userID uuid.UUID) error
	RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID) error
	CleanupExpiredSessions(ctx context.Context, limit int) (int, error)
}
