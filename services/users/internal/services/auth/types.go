package auth

import (
	"github.com/google/uuid"

	usersmodels "github.com/kunalPisolkar24/topos/services/users/internal/models/users"
)

type AuthSession struct {
	SessionID uuid.UUID
	User      usersmodels.User
}
