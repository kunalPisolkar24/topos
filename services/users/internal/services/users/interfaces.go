package users

import (
	"context"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type UserService interface {
	GetMe(ctx context.Context, id uuid.UUID) (authmodels.User, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput) (authmodels.User, error)
}
