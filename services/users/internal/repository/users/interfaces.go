package users

import (
	"context"
	"time"

	"github.com/google/uuid"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (usersmodels.User, error)
	GetUserByEmail(ctx context.Context, email string) (usersmodels.User, error)
	GetUserByUsername(ctx context.Context, username string) (usersmodels.User, error)
	GetCredentialsByEmail(ctx context.Context, email string) (usersmodels.Credentials, error)
	UpdateUserProfile(ctx context.Context, in UpdateUserProfileInput) error
	SetEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error
}
