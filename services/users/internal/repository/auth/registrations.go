package auth

import (
	"context"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/utils"
)

func (r *AuthStore) RegisterUser(ctx context.Context, user usersmodels.User, session sessionsmodels.Session, identityID uuid.UUID) error {
	err := r.queries.RegisterUser(ctx, sqlc.RegisterUserParams{
		ID:             user.ID,
		IdentityID:     identityID,
		Email:          user.Email,
		Username:       user.Username,
		PasswordHash:   utils.Text(user.PasswordHash),
		FirstName:      utils.Text(user.FirstName),
		LastName:       utils.Text(user.LastName),
		Name:           utils.Text(user.Name),
		AvatarUrl:      utils.Text(user.AvatarURL),
		Bio:            utils.Text(user.Bio),
		BannerUrl:      utils.Text(user.BannerURL),
		SessionID:      session.ID,
		ExpiresAt:      utils.Timestamp(session.ExpiresAt),
		IpAddress:      utils.InetValue(session.IPAddress),
		UserAgent:      session.UserAgent,
		Browser:        session.Browser,
		BrowserVersion: session.BrowserVersion,
		Os:             session.OS,
		DeviceType:     session.DeviceType,
		CountryCode:    session.CountryCode,
		City:           session.City,
	})
	return utils.Wrap("register user", err, nil, models.ErrEmailTaken)
}

func (r *AuthStore) RegisterOAuthUser(ctx context.Context, in RegisterOAuthUserInput) error {
	user, session := in.User, in.Session
	err := r.queries.RegisterOAuthUser(ctx, sqlc.RegisterOAuthUserParams{
		ID:                user.ID,
		IdentityID:        in.IdentityID,
		Email:             user.Email,
		Username:          user.Username,
		EmailVerifiedAt:   utils.Timestamp(in.EmailVerifiedAt),
		FirstName:         utils.Text(user.FirstName),
		LastName:          utils.Text(user.LastName),
		Name:              utils.Text(user.Name),
		AvatarUrl:         utils.Text(user.AvatarURL),
		Bio:               utils.Text(user.Bio),
		BannerUrl:         utils.Text(user.BannerURL),
		Provider:          string(in.Provider),
		ProviderAccountID: in.ProviderAccountID,
		SessionID:         session.ID,
		ExpiresAt:         utils.Timestamp(session.ExpiresAt),
		IpAddress:         utils.InetValue(session.IPAddress),
		UserAgent:         session.UserAgent,
		Browser:           session.Browser,
		BrowserVersion:    session.BrowserVersion,
		Os:                session.OS,
		DeviceType:        session.DeviceType,
		CountryCode:       session.CountryCode,
		City:              session.City,
	})
	return utils.Wrap("register oauth user", err, nil, models.ErrConflict)
}
