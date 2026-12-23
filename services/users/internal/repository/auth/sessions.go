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

func (r *AuthStore) CreateSession(ctx context.Context, session authmodels.Session) error {
	err := r.queries.CreateSession(ctx, sqlc.CreateSessionParams{
		ID:             session.ID,
		UserID:         session.UserID,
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
	return pgutil.Wrap("create session", err, nil, nil)
}

func (r *AuthStore) GetSessionByID(ctx context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	row, err := r.queries.GetSessionByID(ctx, id)
	if err != nil {
		return authmodels.SessionLookup{}, pgutil.Wrap("get session by id", err, models.ErrInvalidToken, nil)
	}
	return authmodels.SessionLookup{
		Session: authmodels.Session{
			ID:             row.ID,
			UserID:         row.UserID,
			ExpiresAt:      row.ExpiresAt.Time,
			RevokedAt:      pgutil.NullTime(row.RevokedAt),
			IPAddress:      address(row.IpAddress),
			UserAgent:      row.UserAgent,
			Browser:        row.Browser,
			BrowserVersion: row.BrowserVersion,
			OS:             row.Os,
			DeviceType:     row.DeviceType,
			CountryCode:    row.CountryCode,
			City:           row.City,
			LastSeenAt:     row.LastSeenAt.Time,
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
		},
	}, nil
}

func (r *AuthStore) TouchSession(ctx context.Context, in TouchSessionInput) (bool, error) {
	touched, err := r.queries.TouchSession(ctx, sqlc.TouchSessionParams{
		ID:        in.ID,
		SeenAt:    pgutil.Timestamp(in.SeenAt),
		ExpiresAt: pgutil.Timestamp(in.ExpiresAt),
		MaxAge:    pgutil.Interval(in.MaxAge),
	})
	if err != nil {
		return false, pgutil.Wrap("touch session", err, nil, nil)
	}
	return touched, nil
}

func (r *AuthStore) ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error) {
	rows, err := r.queries.ListSessionsForUser(ctx, sqlc.ListSessionsForUserParams{UserID: userID, CurrentID: currentID})
	if err != nil {
		return nil, pgutil.Wrap("list sessions for user", err, nil, nil)
	}
	sessions := make([]authmodels.SessionSummary, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, authmodels.SessionSummary{
			ID:             row.ID,
			CreatedAt:      row.CreatedAt.Time,
			LastSeenAt:     row.LastSeenAt.Time,
			ExpiresAt:      row.ExpiresAt.Time,
			IPAddress:      address(row.IpAddress),
			Browser:        row.Browser,
			BrowserVersion: row.BrowserVersion,
			OS:             row.Os,
			DeviceType:     row.DeviceType,
			CountryCode:    row.CountryCode,
			City:           row.City,
		})
	}
	return sessions, nil
}

func (r *AuthStore) RevokeSession(ctx context.Context, id, userID uuid.UUID) error {
	return pgutil.Wrap("revoke session", r.queries.RevokeSession(ctx, sqlc.RevokeSessionParams{
		ID:     id,
		UserID: userID,
	}), nil, nil)
}

func (r *AuthStore) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID) error {
	return pgutil.Wrap("revoke all sessions for user", r.queries.RevokeAllSessionsForUser(ctx, userID), nil, nil)
}

func (r *AuthStore) CleanupExpiredSessions(ctx context.Context, limit int) (int, error) {
	deleted, err := r.queries.CleanupExpiredSessions(ctx, int32(limit))
	if err != nil {
		return 0, pgutil.Wrap("cleanup expired sessions", err, nil, nil)
	}
	return int(deleted), nil
}

func inetValue(ip netip.Addr) netip.Addr {
	if !ip.IsValid() {
		return netip.IPv4Unspecified()
	}
	return ip.Unmap()
}

func address(ip netip.Addr) netip.Addr {
	if !ip.IsValid() || ip.IsUnspecified() {
		return netip.Addr{}
	}
	return ip.Unmap()
}
