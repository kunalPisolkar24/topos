package services

import (
	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type AuthSession struct {
	SessionID uuid.UUID
	User      authmodels.User
}
