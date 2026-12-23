package users

import "github.com/google/uuid"

type UpdateUserProfileInput struct {
	ID        uuid.UUID
	Username  string
	Name      string
	FirstName string
	LastName  string
	AvatarURL string
	Bio       string
	BannerURL string
}
