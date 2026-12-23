package auth

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func NewAuthService(deps Dependencies) *AuthService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Locator == nil {
		deps.Locator = geo.Null{}
	}
	return &AuthService{
		users:         deps.Users,
		sessions:      deps.Sessions,
		registrations: deps.Registrations,
		hasher:        deps.Hasher,
		sessionTTL:    deps.SessionTTL,
		locator:       deps.Locator,
		logger:        deps.Logger,
	}
}

func NewUserService(deps UserDependencies) *UserService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &UserService{
		users:    deps.Users,
		sessions: deps.Sessions,
		cache:    deps.Cache,
		logger:   deps.Logger,
	}
}

func NewOAuthService(deps OAuthDependencies) *OAuthService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Locator == nil {
		deps.Locator = geo.Null{}
	}
	return &OAuthService{
		users:         deps.Users,
		identities:    deps.Identities,
		sessions:      deps.Sessions,
		registrations: deps.Registrations,
		verifier:      deps.Verifier,
		sessionTTL:    deps.SessionTTL,
		locator:       deps.Locator,
		logger:        deps.Logger,
	}
}

var (
	_ services.AuthService  = (*AuthService)(nil)
	_ services.UserService  = (*UserService)(nil)
	_ services.OAuthService = (*OAuthService)(nil)
)
