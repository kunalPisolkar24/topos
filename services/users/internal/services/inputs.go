package services

import (
	"github.com/google/uuid"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
)

type RegisterInput struct {
	Email     string
	Password  string
	Username  string
	FirstName string
	LastName  string
	Client    authmodels.ClientInfo
}

type UpdateProfileInput struct {
	Username  string
	FirstName string
	LastName  string
	AvatarURL string
	Bio       string
	BannerURL string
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
