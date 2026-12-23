package auth

import (
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type RegisterOAuthUserInput struct {
	User              authmodels.User
	Session           authmodels.Session
	IdentityID        uuid.UUID
	EmailVerifiedAt   time.Time
	Provider          authmodels.Provider
	ProviderAccountID string
}

type TouchSessionInput struct {
	ID        uuid.UUID
	SeenAt    time.Time
	ExpiresAt time.Time
	MaxAge    time.Duration
}
