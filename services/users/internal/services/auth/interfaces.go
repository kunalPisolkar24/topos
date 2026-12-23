package auth

import (
	"context"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type AuthService interface {
	Register(ctx context.Context, in RegisterInput) (AuthSession, error)
	Login(ctx context.Context, in LoginInput) (AuthSession, error)
}

type OAuthService interface {
	SignIn(ctx context.Context, in SignInInput) (AuthSession, error)
	ListLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]authmodels.Identity, error)
	Link(ctx context.Context, in LinkInput) ([]authmodels.Identity, error)
}

type OAuthVerifier interface {
	Verify(ctx context.Context, provider authmodels.Provider, credential string) (authmodels.OAuthProfile, error)
}
