package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type AuthIdentityRepository interface {
	CreateAuthIdentity(ctx context.Context, identity authmodels.Identity) error
	GetAuthIdentity(ctx context.Context, provider authmodels.Provider, accountID string) (authmodels.Identity, error)
	ListAuthIdentitiesForUser(ctx context.Context, userID uuid.UUID) ([]authmodels.Identity, error)
}

type SessionRepository interface {
	RegisterUser(ctx context.Context, user authmodels.User, session authmodels.Session, identityID uuid.UUID) error
	RegisterOAuthUser(ctx context.Context, in RegisterOAuthUserInput) error
	CreateSession(ctx context.Context, session authmodels.Session) error
	GetSessionByID(ctx context.Context, id uuid.UUID) (authmodels.SessionLookup, error)
	TouchSession(ctx context.Context, in TouchSessionInput) (bool, error)
	ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error)
	RevokeSession(ctx context.Context, id, userID uuid.UUID) error
	RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID) error
	CleanupExpiredSessions(ctx context.Context, limit int) (int, error)
}

type UserRepository interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (authmodels.User, error)
	GetUserByEmail(ctx context.Context, email string) (authmodels.User, error)
	GetUserByUsername(ctx context.Context, username string) (authmodels.User, error)
	GetCredentialsByEmail(ctx context.Context, email string) (authmodels.Credentials, error)
	UpdateUserProfile(ctx context.Context, in UpdateUserProfileInput) error
	SetEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error
}
