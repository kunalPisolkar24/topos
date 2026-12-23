package auth

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
)

func NewAuthService(deps Dependencies) AuthService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Locator == nil {
		deps.Locator = geo.Null{}
	}
	return &authService{
		users:         deps.Users,
		sessions:      deps.Sessions,
		registrations: deps.Registrations,
		hasher:        deps.Hasher,
		sessionTTL:    deps.SessionTTL,
		locator:       deps.Locator,
		logger:        deps.Logger,
	}
}

func NewOAuthService(deps OAuthDependencies) OAuthService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Locator == nil {
		deps.Locator = geo.Null{}
	}
	return &oauthService{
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
	_ AuthService  = (*authService)(nil)
	_ OAuthService = (*oauthService)(nil)
)
