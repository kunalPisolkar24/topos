package sessions

import (
	"go.uber.org/zap"

	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
)

type SessionDependencies struct {
	Sessions sessionsrepo.SessionRepository
	Cache    UserCacheInvalidator
	Logger   *zap.Logger
}
