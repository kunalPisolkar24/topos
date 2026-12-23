package services

import (
	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type AuthSession struct {
	SessionID uuid.UUID
	User      authmodels.User
}

type UsageView struct {
	DailyCount int
	TotalCount int64
	Remaining  int
	DailyLimit int
	Premium    bool
}
