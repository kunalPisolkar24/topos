// Package services holds the contracts shared by the use cases and their callers.
package services

import (
	"context"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type UserCacheInvalidator interface {
	Invalidate(ctx context.Context, id uuid.UUID) error
}

type AuthService interface {
	Register(ctx context.Context, in RegisterInput) (AuthSession, error)
	Login(ctx context.Context, in LoginInput) (AuthSession, error)
}

type UserService interface {
	GetMe(ctx context.Context, id uuid.UUID) (authmodels.User, error)
	Logout(ctx context.Context, userID, sessionID uuid.UUID) error
	UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName string) (authmodels.User, error)
	ListSessions(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error)
	RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	Cleanup(ctx context.Context, batchLimit int) (int, error)
}

type OAuthService interface {
	SignIn(ctx context.Context, in SignInInput) (AuthSession, error)
	ListLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]authmodels.Identity, error)
	Link(ctx context.Context, in LinkInput) ([]authmodels.Identity, error)
}

type UsageService interface {
	Check(ctx context.Context, userID uuid.UUID) error
	Charge(ctx context.Context, userID uuid.UUID)
	Usage(ctx context.Context, userID uuid.UUID) (UsageView, error)
}
