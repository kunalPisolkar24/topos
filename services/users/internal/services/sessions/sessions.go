package sessions

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type sessionService struct {
	sessions sessionsrepo.SessionRepository
	cache    UserCacheInvalidator
	logger   *zap.Logger
}

func (s *sessionService) Logout(ctx context.Context, userID, sessionID uuid.UUID) error {
	if err := s.sessions.RevokeSession(ctx, sessionID, userID); err != nil {
		return err
	}
	return s.invalidateCache(ctx, userID)
}

func (s *sessionService) ListSessions(ctx context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	return s.sessions.ListSessionsForUser(ctx, userID, currentID)
}

func (s *sessionService) RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error {
	if err := s.sessions.RevokeSession(ctx, sessionID, userID); err != nil {
		return err
	}
	return s.invalidateCache(ctx, userID)
}

func (s *sessionService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	if err := s.sessions.RevokeAllSessionsForUser(ctx, userID); err != nil {
		return err
	}
	return s.invalidateCache(ctx, userID)
}

func (s *sessionService) Cleanup(ctx context.Context, batchLimit int) (int, error) {
	if batchLimit < 1 || batchLimit > maxCleanupBatch {
		return 0, services.ErrInvalidInput
	}
	return s.sessions.CleanupExpiredSessions(ctx, batchLimit)
}

func (s *sessionService) invalidateCache(ctx context.Context, userID uuid.UUID) error {
	if err := s.cache.Invalidate(ctx, userID); err != nil {
		s.logger.Warn("services: logout cache invalidation failed", zap.String("user", userID.String()), zap.Error(err))
	}
	return nil
}
