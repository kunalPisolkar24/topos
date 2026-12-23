package sessions

import (
	"context"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/utils"
)

func (r *SessionStore) CreateSession(ctx context.Context, session sessionsmodels.Session) error {
	err := r.queries.CreateSession(ctx, sqlc.CreateSessionParams{
		ID:             session.ID,
		UserID:         session.UserID,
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
	return utils.Wrap("create session", err, nil, nil)
}

func (r *SessionStore) GetSessionByID(ctx context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	row, err := r.queries.GetSessionByID(ctx, id)
	if err != nil {
		return sessionsmodels.SessionLookup{}, utils.Wrap("get session by id", err, models.ErrInvalidToken, nil)
	}
	return sessionsmodels.SessionLookup{
		Session: sessionsmodels.Session{
			ID:             row.ID,
			UserID:         row.UserID,
			ExpiresAt:      row.ExpiresAt.Time,
			RevokedAt:      utils.NullTime(row.RevokedAt),
			IPAddress:      utils.InetAddress(row.IpAddress),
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

func (r *SessionStore) TouchSession(ctx context.Context, in TouchSessionInput) (bool, error) {
	touched, err := r.queries.TouchSession(ctx, sqlc.TouchSessionParams{
		ID:        in.ID,
		SeenAt:    utils.Timestamp(in.SeenAt),
		ExpiresAt: utils.Timestamp(in.ExpiresAt),
		MaxAge:    utils.Interval(in.MaxAge),
	})
	if err != nil {
		return false, utils.Wrap("touch session", err, nil, nil)
	}
	return touched, nil
}

func (r *SessionStore) ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	rows, err := r.queries.ListSessionsForUser(ctx, sqlc.ListSessionsForUserParams{UserID: userID, CurrentID: currentID})
	if err != nil {
		return nil, utils.Wrap("list sessions for user", err, nil, nil)
	}
	sessions := make([]sessionsmodels.SessionSummary, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, sessionsmodels.SessionSummary{
			ID:             row.ID,
			CreatedAt:      row.CreatedAt.Time,
			LastSeenAt:     row.LastSeenAt.Time,
			ExpiresAt:      row.ExpiresAt.Time,
			IPAddress:      utils.InetAddress(row.IpAddress),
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

func (r *SessionStore) RevokeSession(ctx context.Context, id, userID uuid.UUID) error {
	return utils.Wrap("revoke session", r.queries.RevokeSession(ctx, sqlc.RevokeSessionParams{
		ID:     id,
		UserID: userID,
	}), nil, nil)
}

func (r *SessionStore) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID) error {
	return utils.Wrap("revoke all sessions for user", r.queries.RevokeAllSessionsForUser(ctx, userID), nil, nil)
}

func (r *SessionStore) CleanupExpiredSessions(ctx context.Context, limit int) (int, error) {
	deleted, err := r.queries.CleanupExpiredSessions(ctx, int32(limit))
	if err != nil {
		return 0, utils.Wrap("cleanup expired sessions", err, nil, nil)
	}
	return int(deleted), nil
}
