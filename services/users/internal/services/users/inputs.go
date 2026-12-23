package users

import (
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type UpdateProfileInput struct {
	Username  string
	FirstName string
	LastName  string
	AvatarURL string
	Bio       string
	BannerURL string
}

type UserDependencies struct {
	Users usersrepo.UserRepository
}
