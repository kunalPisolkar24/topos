package auth

import (
	"context"
	"net/netip"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

func (r *AuthStore) RegisterUser(ctx context.Context, user authmodels.User, session authmodels.Session, identityID uuid.UUID) error {
	err := r.queries.RegisterUser(ctx, sqlc.RegisterUserParams{
		ID:             user.ID,
		IdentityID:     identityID,
		Email:          user.Email,
		Username:       user.Username,
		PasswordHash:   pgutil.Text(user.PasswordHash),
		FirstName:      pgutil.Text(user.FirstName),
		LastName:       pgutil.Text(user.LastName),
		Name:           pgutil.Text(user.Name),
		AvatarUrl:      pgutil.Text(user.AvatarURL),
		Bio:            pgutil.Text(user.Bio),
		BannerUrl:      pgutil.Text(user.BannerURL),
		SessionID:      session.ID,
		ExpiresAt:      pgutil.Timestamp(session.ExpiresAt),
		IpAddress:      inetValue(session.IPAddress),
		UserAgent:      session.UserAgent,
		Browser:        session.Browser,
		BrowserVersion: session.BrowserVersion,
		Os:             session.OS,
		DeviceType:     session.DeviceType,
		CountryCode:    session.CountryCode,
		City:           session.City,
	})
	return pgutil.Wrap("register user", err, nil, models.ErrEmailTaken)
}

func (r *AuthStore) RegisterOAuthUser(ctx context.Context, in RegisterOAuthUserInput) error {
	user, session := in.User, in.Session
	err := r.queries.RegisterOAuthUser(ctx, sqlc.RegisterOAuthUserParams{
		ID:                user.ID,
		IdentityID:        in.IdentityID,
		Email:             user.Email,
		Username:          user.Username,
		EmailVerifiedAt:   pgutil.Timestamp(in.EmailVerifiedAt),
		FirstName:         pgutil.Text(user.FirstName),
		LastName:          pgutil.Text(user.LastName),
		Name:              pgutil.Text(user.Name),
		AvatarUrl:         pgutil.Text(user.AvatarURL),
		Bio:               pgutil.Text(user.Bio),
		BannerUrl:         pgutil.Text(user.BannerURL),
		Provider:          string(in.Provider),
		ProviderAccountID: in.ProviderAccountID,
		SessionID:         session.ID,
		ExpiresAt:         pgutil.Timestamp(session.ExpiresAt),
		IpAddress:         inetValue(session.IPAddress),
		UserAgent:         session.UserAgent,
		Browser:           session.Browser,
		BrowserVersion:    session.BrowserVersion,
		Os:                session.OS,
		DeviceType:        session.DeviceType,
		CountryCode:       session.CountryCode,
		City:              session.City,
	})
	return pgutil.Wrap("register oauth user", err, nil, models.ErrConflict)
}

func inetValue(ip netip.Addr) netip.Addr {
	if !ip.IsValid() {
		return netip.IPv4Unspecified()
	}
	return ip.Unmap()
}
