package auth

import (
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func userProto(user authmodels.User) *User {
	return &User{
		Id:            user.ID.String(),
		Email:         user.Email,
		Name:          user.Name.String,
		FirstName:     user.FirstName.String,
		LastName:      user.LastName.String,
		Image:         user.Image.String,
		EmailVerified: user.EmailVerifiedAt.Valid,
		CreatedAt:     timestamppb.New(user.CreatedAt),
	}
}

func usageProto(view services.UsageView) *Usage {
	return &Usage{
		DailyCount: int32(view.DailyCount),
		TotalCount: view.TotalCount,
		Remaining:  int32(view.Remaining),
		DailyLimit: int32(view.DailyLimit),
		Premium:    view.Premium,
	}
}

func sessionProto(session authmodels.SessionSummary, currentID uuid.UUID) *Session {
	ip := ""
	if session.IPAddress.IsValid() {
		ip = session.IPAddress.String()
	}
	return &Session{
		Id:             session.ID.String(),
		CreatedAt:      timestamppb.New(session.CreatedAt),
		LastSeenAt:     timestamppb.New(session.LastSeenAt),
		ExpiresAt:      timestamppb.New(session.ExpiresAt),
		IpAddress:      ip,
		Browser:        session.Browser,
		BrowserVersion: session.BrowserVersion,
		Os:             session.OS,
		DeviceType:     session.DeviceType,
		CountryCode:    session.CountryCode,
		City:           session.City,
		Current:        session.ID == currentID,
	}
}

func providerProto(provider authmodels.Provider) OAuthProvider {
	switch provider {
	case authmodels.ProviderGoogle:
		return OAuthProvider_OAUTH_PROVIDER_GOOGLE
	case authmodels.ProviderGitHub:
		return OAuthProvider_OAUTH_PROVIDER_GITHUB
	default:
		return OAuthProvider_OAUTH_PROVIDER_UNSPECIFIED
	}
}

func linkedAccountProto(identity authmodels.Identity) *LinkedAccount {
	return &LinkedAccount{
		Provider:      providerProto(identity.Provider),
		ProviderEmail: identity.ProviderEmail.String,
		ConnectedAt:   timestamppb.New(identity.CreatedAt),
	}
}

func linkedAccountsProto(identities []authmodels.Identity) []*LinkedAccount {
	items := make([]*LinkedAccount, 0, len(identities))
	for _, identity := range identities {
		items = append(items, linkedAccountProto(identity))
	}
	return items
}

func authSessionProto(session services.AuthSession) *AuthSession {
	return &AuthSession{
		SessionId: session.SessionID.String(),
		User:      userProto(session.User),
	}
}
