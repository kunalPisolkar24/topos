package users

import (
	"context"

	"github.com/google/uuid"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

type UserService interface {
	GetMe(ctx context.Context, id uuid.UUID) (usersmodels.User, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput) (usersmodels.User, error)
}
