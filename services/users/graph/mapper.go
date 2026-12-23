package graph

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/graph/model"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
)

func formatTime(t time.Time) string {
	return t.Format(time.RFC3339Nano)
}

func stringPtr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	value := s.String
	return &value
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func userModel(user usersmodels.User) *model.User {
	return &model.User{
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
		CreatedAt:     formatTime(user.CreatedAt),
	}
}

func authPayloadModel(session authsvc.AuthSession) *model.AuthPayload {
	return &model.AuthPayload{
		SessionID: session.SessionID.String(),
		User:      userModel(session.User),
	}
}

func sessionModel(session sessionsmodels.SessionSummary, currentID uuid.UUID) *model.Session {
	ip := ""
	if session.IPAddress.IsValid() {
		ip = session.IPAddress.String()
	}
	return &model.Session{
		ID:             session.ID.String(),
		CreatedAt:      formatTime(session.CreatedAt),
		LastSeenAt:     formatTime(session.LastSeenAt),
		ExpiresAt:      formatTime(session.ExpiresAt),
		IPAddress:      ip,
		Browser:        session.Browser,
		BrowserVersion: session.BrowserVersion,
		Os:             session.OS,
		DeviceType:     session.DeviceType,
		CountryCode:    session.CountryCode,
		City:           session.City,
		Current:        session.ID == currentID,
	}
}

func providerModel(provider authmodels.Provider) model.OAuthProvider {
	if provider == authmodels.ProviderGitHub {
		return model.OAuthProviderGithub
	}
	return model.OAuthProviderGoogle
}

func linkedAccountModel(identity authmodels.Identity) *model.LinkedAccount {
	return &model.LinkedAccount{
		Provider:      providerModel(identity.Provider),
		ProviderEmail: stringPtr(identity.ProviderEmail),
		ConnectedAt:   formatTime(identity.CreatedAt),
	}
}

// authenticatedIDs reads the ids the field middleware put on the
// context; a missing user means the middleware did not authenticate
// this field, which is an unauthenticated refusal either way.
func authenticatedIDs(ctx context.Context) (uuid.UUID, uuid.UUID, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return uuid.Nil, uuid.Nil, apierrors.ErrUnauthenticated
	}
	sessionID, _ := auth.SessionIDFrom(ctx)
	return userID, sessionID, nil
}

type oauthProof struct {
	provider authmodels.Provider
	token    string
}

func oauthCredential(provider model.OAuthProvider, idToken *string, accessToken *string) (oauthProof, error) {
	switch provider {
	case model.OAuthProviderGoogle:
		if token := deref(idToken); token != "" {
			return oauthProof{provider: authmodels.ProviderGoogle, token: token}, nil
		}
	case model.OAuthProviderGithub:
		if token := deref(accessToken); token != "" {
			return oauthProof{provider: authmodels.ProviderGitHub, token: token}, nil
		}
	}
	return oauthProof{}, apierrors.ErrInvalidArgument
}

func linkedAccountsModel(identities []authmodels.Identity) []*model.LinkedAccount {
	items := make([]*model.LinkedAccount, 0, len(identities))
	for _, identity := range identities {
		items = append(items, linkedAccountModel(identity))
	}
	return items
}
