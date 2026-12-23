package services

import (
	"time"

	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type RegisterInput struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
	Client    authmodels.ClientInfo
}

type LoginInput struct {
	Email    string
	Password string
	Client   authmodels.ClientInfo
}

type SignInInput struct {
	Provider   authmodels.Provider
	Credential string
	Client     authmodels.ClientInfo
}

type LinkInput struct {
	UserID     uuid.UUID
	Provider   authmodels.Provider
	Credential string
}

type ProcessBatchInput struct {
	BatchLimit int
	Lease      time.Duration
}

type SweepInput struct {
	Environment string
	BatchLimit  int
	SweepTime   time.Time
}

type CleanupInput struct {
	OlderThan  time.Duration
	BatchLimit int
}

type UpdatePaymentAddressInput struct {
	FirstLine   string
	SecondLine  string
	Region      string
	City        string
	PostalCode  string
	CountryCode string
}
