package auth

import (
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type RegisterInput struct {
	Email     string
	Password  string
	Username  string
	FirstName string
	LastName  string
	Client    sessionsmodels.ClientInfo
}

type LoginInput struct {
	Email    string
	Password string
	Client   sessionsmodels.ClientInfo
}

type SignInInput struct {
	Provider   authmodels.Provider
	Credential string
	Client     sessionsmodels.ClientInfo
}

type LinkInput struct {
	UserID     uuid.UUID
	Provider   authmodels.Provider
	Credential string
}

type Dependencies struct {
	Users         usersrepo.UserRepository
	Sessions      sessionsrepo.SessionRepository
	Registrations authrepo.RegistrationRepository
	Hasher        password.Hasher
	SessionTTL    time.Duration
	Locator       geo.Locator
	Logger        *zap.Logger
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
