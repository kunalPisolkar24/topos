// Package dto holds presentation shapes shared by the REST handlers and
// the GraphQL mappers, so domain-to-wire conversion lives in one place.
package dto

import (
	"database/sql"
	"time"

	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

type User struct {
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

func FromUser(user usersmodels.User) User {
	return User{
		ID:            user.ID.String(),
		Email:         user.Email,
		Username:      user.Username,
		Name:          StringPtr(user.Name),
		FirstName:     StringPtr(user.FirstName),
		LastName:      StringPtr(user.LastName),
		AvatarURL:     StringPtr(user.AvatarURL),
		Bio:           StringPtr(user.Bio),
		BannerURL:     StringPtr(user.BannerURL),
		EmailVerified: user.EmailVerifiedAt.Valid,
		CreatedAt:     user.CreatedAt.Format(time.RFC3339Nano),
	}
}

func StringPtr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	value := s.String
	return &value
}
