package auth

import (
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

type RegisterOAuthUserInput struct {
	User              usersmodels.User
	Session           sessionsmodels.Session
	IdentityID        uuid.UUID
	EmailVerifiedAt   time.Time
	Provider          authmodels.Provider
	ProviderAccountID string
}
