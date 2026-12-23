package users

import (
	"context"
	"strings"

	"github.com/google/uuid"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type userService struct {
	users usersrepo.UserRepository
}

func (s *userService) GetMe(ctx context.Context, id uuid.UUID) (usersmodels.User, error) {
	return s.users.GetUserByID(ctx, id)
}

func (s *userService) UpdateProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput) (usersmodels.User, error) {
	firstName := strings.TrimSpace(in.FirstName)
	lastName := strings.TrimSpace(in.LastName)
	username := usersmodels.NormalizeUsername(in.Username)
	avatarURL := strings.TrimSpace(in.AvatarURL)
	bio := strings.TrimSpace(in.Bio)
	bannerURL := strings.TrimSpace(in.BannerURL)
	if !validNamePart(firstName) || !validNamePart(lastName) {
		return usersmodels.User{}, services.ErrInvalidInput
	}
	if username != "" && !usersmodels.ValidUsername(username) {
		return usersmodels.User{}, services.ErrInvalidInput
	}
	if !validBio(bio) || !validProfileURL(avatarURL) || !validProfileURL(bannerURL) {
		return usersmodels.User{}, services.ErrInvalidInput
	}
	name := firstName + " " + lastName
	err := s.users.UpdateUserProfile(ctx, usersrepo.UpdateUserProfileInput{
		ID:        userID,
		Username:  username,
		Name:      name,
		FirstName: firstName,
		LastName:  lastName,
		AvatarURL: avatarURL,
		Bio:       bio,
		BannerURL: bannerURL,
	})
	if err != nil {
		return usersmodels.User{}, err
	}
	return s.users.GetUserByID(ctx, userID)
}

func validNamePart(value string) bool {
	return value != "" && len([]rune(value)) <= maxNameLength
}

// validBio and validProfileURL mirror the DB checks; empty means keep current.
func validBio(value string) bool {
	return len([]rune(value)) <= maxBioLength
}

func validProfileURL(value string) bool {
	if value == "" {
		return true
	}
	if len(value) > maxURLLength {
		return false
	}
	return strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")
}
