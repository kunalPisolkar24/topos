package auth

import (
	"database/sql"
	"time"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

type userDTO struct {
	ID            string  `json:"id"`
	Email         string  `json:"email"`
	Username      string  `json:"username"`
	Name          *string `json:"name"`
	FirstName     *string `json:"firstName"`
	LastName      *string `json:"lastName"`
	AvatarURL     *string `json:"avatarUrl"`
	Bio           *string `json:"bio"`
	BannerURL     *string `json:"bannerUrl"`
	EmailVerified bool    `json:"emailVerified"`
	CreatedAt     string  `json:"createdAt"`
}

type cleanupRequest struct {
	BatchLimit int `json:"batch_limit"`
}

func userResponse(user usersmodels.User) userDTO {
	return userDTO{
		ID:            user.ID.String(),
		Email:         user.Email,
		Username:      user.Username,
		Name:          stringPtr(user.Name),
		FirstName:     stringPtr(user.FirstName),
		LastName:      stringPtr(user.LastName),
		AvatarURL:     stringPtr(user.AvatarURL),
		Bio:           stringPtr(user.Bio),
		BannerURL:     stringPtr(user.BannerURL),
		EmailVerified: user.EmailVerifiedAt.Valid,
		CreatedAt:     user.CreatedAt.Format(time.RFC3339Nano),
	}
}

func stringPtr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	value := s.String
	return &value
}
