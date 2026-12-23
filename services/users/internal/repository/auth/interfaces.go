package auth

import (
	"context"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type AuthIdentityRepository interface {
	CreateAuthIdentity(ctx context.Context, identity authmodels.Identity) error
	GetAuthIdentity(ctx context.Context, provider authmodels.Provider, accountID string) (authmodels.Identity, error)
	ListAuthIdentitiesForUser(ctx context.Context, userID uuid.UUID) ([]authmodels.Identity, error)
}

type RegistrationRepository interface {
	RegisterUser(ctx context.Context, user authmodels.User, session authmodels.Session, identityID uuid.UUID) error
	RegisterOAuthUser(ctx context.Context, in RegisterOAuthUserInput) error
}
