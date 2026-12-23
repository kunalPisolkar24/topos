package users

import (
	"context"
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (authmodels.User, error)
	GetUserByEmail(ctx context.Context, email string) (authmodels.User, error)
	GetUserByUsername(ctx context.Context, username string) (authmodels.User, error)
	GetCredentialsByEmail(ctx context.Context, email string) (authmodels.Credentials, error)
	UpdateUserProfile(ctx context.Context, in UpdateUserProfileInput) error
	SetEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error
}
