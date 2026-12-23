package auth

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type Dependencies struct {
	Users         usersrepo.UserRepository
	Sessions      sessionsrepo.SessionRepository
	Registrations authrepo.RegistrationRepository
	Hasher        password.Hasher
	SessionTTL    time.Duration
	Locator       geo.Locator
	Logger        *zap.Logger
}

type UserDependencies struct {
	Users    usersrepo.UserRepository
	Sessions sessionsrepo.SessionRepository
	Cache    services.UserCacheInvalidator
	Logger   *zap.Logger
}

type OAuthDependencies struct {
	Users         usersrepo.UserRepository
	Identities    authrepo.AuthIdentityRepository
	Sessions      sessionsrepo.SessionRepository
	Registrations authrepo.RegistrationRepository
	Verifier      OAuthVerifier
	SessionTTL    time.Duration
	Locator       geo.Locator
	Logger        *zap.Logger
}
