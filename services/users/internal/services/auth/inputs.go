package auth

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type Dependencies struct {
	Users      authrepo.UserRepository
	Sessions   authrepo.SessionRepository
	Hasher     password.Hasher
	SessionTTL time.Duration
	Locator    geo.Locator
	Logger     *zap.Logger
}

type UserDependencies struct {
	Users    authrepo.UserRepository
	Sessions authrepo.SessionRepository
	Cache    services.UserCacheInvalidator
	Logger   *zap.Logger
}

type OAuthDependencies struct {
	Users      authrepo.UserRepository
	Identities authrepo.AuthIdentityRepository
	Sessions   authrepo.SessionRepository
	Verifier   OAuthVerifier
	SessionTTL time.Duration
	Locator    geo.Locator
	Logger     *zap.Logger
}
