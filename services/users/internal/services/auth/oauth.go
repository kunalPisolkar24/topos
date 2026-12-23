package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

// usernameAttempts bounds suffix retries when deriving an OAuth username.
const usernameAttempts = 100

type oauthService struct {
	users         usersrepo.UserRepository
	identities    authrepo.AuthIdentityRepository
	sessions      sessionsrepo.SessionRepository
	registrations authrepo.RegistrationRepository
	verifier      OAuthVerifier
	sessionTTL    time.Duration
	locator       geo.Locator
	logger        *zap.Logger
}

func (s *oauthService) SignIn(ctx context.Context, in SignInInput) (AuthSession, error) {
	provider, credential, client := in.Provider, in.Credential, in.Client
	profile, email, err := s.verifyProfile(ctx, provider, credential)
	if err != nil {
		return AuthSession{}, err
	}

	identity, err := s.identities.GetAuthIdentity(ctx, provider, profile.ProviderAccountID)
	if err == nil {
		user, err := s.users.GetUserByID(ctx, identity.UserID)
		if err != nil {
			return AuthSession{}, err
		}
		return s.newSessionFor(ctx, user, client)
	}
	if !errors.Is(err, models.ErrNotFound) {
		return AuthSession{}, err
	}

	user, err := s.users.GetUserByEmail(ctx, email)
	if err == nil {
		return s.linkAndSignIn(ctx, user, provider, profile, email, client)
	}
	if !errors.Is(err, models.ErrNotFound) {
		return AuthSession{}, err
	}
	return s.registerAndSignIn(ctx, provider, profile, email, client)
}

func (s *oauthService) verifyProfile(ctx context.Context, provider authmodels.Provider, credential string) (authmodels.OAuthProfile, string, error) {
	if !provider.IsOAuth() || strings.TrimSpace(credential) == "" {
		return authmodels.OAuthProfile{}, "", services.ErrInvalidInput
	}

	profile, err := s.verifier.Verify(ctx, provider, credential)
	if err != nil {
		s.logger.Warn("services: oauth verification failed", zap.String("provider", string(provider)), zap.Error(err))
		return authmodels.OAuthProfile{}, "", fmt.Errorf("services: verify oauth: %w", services.ErrOAuthVerification)
	}

	email := normalizeEmail(profile.Email)
	if profile.ProviderAccountID == "" || email == "" {
		return authmodels.OAuthProfile{}, "", services.ErrInvalidInput
	}
	if !profile.EmailVerified {
		return authmodels.OAuthProfile{}, "", services.ErrOAuthEmailUnverified
	}
	return profile, email, nil
}

func (s *oauthService) ListLinkedAccounts(ctx context.Context, userID uuid.UUID) ([]authmodels.Identity, error) {
	identities, err := s.identities.ListAuthIdentitiesForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	linked := make([]authmodels.Identity, 0, len(identities))
	for _, identity := range identities {
		if identity.Provider.IsOAuth() {
			linked = append(linked, identity)
		}
	}
	return linked, nil
}

func (s *oauthService) Link(ctx context.Context, in LinkInput) ([]authmodels.Identity, error) {
	userID, provider, credential := in.UserID, in.Provider, in.Credential
	profile, email, err := s.verifyProfile(ctx, provider, credential)
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(user.Email, email) {
		return nil, services.ErrOAuthEmailMismatch
	}

	identity, err := s.identities.GetAuthIdentity(ctx, provider, profile.ProviderAccountID)
	switch {
	case err == nil:
		if identity.UserID != userID {
			return nil, services.ErrOAuthProviderLinked
		}
		return s.ListLinkedAccounts(ctx, userID)
	case !errors.Is(err, models.ErrNotFound):
		return nil, err
	}

	existing, err := s.identities.ListAuthIdentitiesForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, candidate := range existing {
		if candidate.Provider == provider {
			return nil, services.ErrOAuthProviderLinked
		}
	}

	err = s.identities.CreateAuthIdentity(ctx, authmodels.Identity{
		ID:                uuid.New(),
		UserID:            userID,
		Provider:          provider,
		ProviderAccountID: profile.ProviderAccountID,
		ProviderEmail:     nullableString(email),
	})
	if err != nil {
		if errors.Is(err, models.ErrConflict) {
			return nil, services.ErrOAuthProviderLinked
		}
		return nil, err
	}

	if !user.EmailVerifiedAt.Valid {
		if err := s.users.SetEmailVerified(ctx, userID, time.Now()); err != nil {
			return nil, err
		}
	}
	return s.ListLinkedAccounts(ctx, userID)
}

func (s *oauthService) linkAndSignIn(ctx context.Context, user usersmodels.User, provider authmodels.Provider, profile authmodels.OAuthProfile, email string, client sessionsmodels.ClientInfo) (AuthSession, error) {
	err := s.identities.CreateAuthIdentity(ctx, authmodels.Identity{
		ID:                uuid.New(),
		UserID:            user.ID,
		Provider:          provider,
		ProviderAccountID: profile.ProviderAccountID,
		ProviderEmail:     nullableString(email),
	})
	if err != nil {
		if errors.Is(err, models.ErrConflict) {
			return AuthSession{}, services.ErrOAuthProviderLinked
		}
		return AuthSession{}, err
	}

	if !user.EmailVerifiedAt.Valid {
		if err := s.users.SetEmailVerified(ctx, user.ID, time.Now()); err != nil {
			return AuthSession{}, err
		}
		user, err = s.users.GetUserByID(ctx, user.ID)
		if err != nil {
			return AuthSession{}, err
		}
	}
	return s.newSessionFor(ctx, user, client)
}

func (s *oauthService) registerAndSignIn(ctx context.Context, provider authmodels.Provider, profile authmodels.OAuthProfile, email string, client sessionsmodels.ClientInfo) (AuthSession, error) {
	userID := uuid.New()
	session, err := newSession(ctx, userID, client, s.locator, s.sessionTTL, s.logger)
	if err != nil {
		return AuthSession{}, err
	}

	verifiedAt := time.Now()
	base := sanitizeUsername(usernameCandidate(profile, email))
	// A taken candidate (or a lost race between the check and the insert)
	// retries with the next suffix; the user can rename later via UpdateProfile.
	for attempt := 0; attempt < usernameAttempts; attempt++ {
		username := usernameWithSuffix(base, attempt)
		if _, err := s.users.GetUserByUsername(ctx, username); err == nil {
			continue
		} else if !errors.Is(err, models.ErrNotFound) {
			return AuthSession{}, err
		}
		user := usersmodels.User{
			ID:              userID,
			Email:           email,
			Username:        username,
			FirstName:       nullableString(profile.FirstName),
			LastName:        nullableString(profile.LastName),
			Name:            nullableString(profile.Name),
			AvatarURL:       nullableString(profile.AvatarURL),
			EmailVerifiedAt: sql.NullTime{Time: verifiedAt, Valid: true},
		}
		err := s.registrations.RegisterOAuthUser(ctx, authrepo.RegisterOAuthUserInput{User: user, Session: session, IdentityID: uuid.New(), EmailVerifiedAt: verifiedAt, Provider: provider, ProviderAccountID: profile.ProviderAccountID})
		if err == nil {
			return AuthSession{SessionID: session.ID, User: user}, nil
		}
		if errors.Is(err, models.ErrUsernameTaken) {
			continue
		}
		if errors.Is(err, models.ErrConflict) {
			return s.existingIdentitySession(ctx, provider, profile, client)
		}
		return AuthSession{}, err
	}
	return AuthSession{}, models.ErrUsernameTaken
}

func usernameCandidate(profile authmodels.OAuthProfile, email string) string {
	if profile.Username != "" {
		return profile.Username
	}
	local, _, _ := strings.Cut(email, "@")
	return local
}

func sanitizeUsername(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(value) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	base := strings.Trim(b.String(), "_")
	if len(base) < usersmodels.MinUsernameLength {
		base = "user_" + base
	}
	if len(base) > usersmodels.MaxUsernameLength {
		base = base[:usersmodels.MaxUsernameLength]
	}
	base = strings.TrimRight(base, "_")
	if len(base) < usersmodels.MinUsernameLength {
		return "user"
	}
	return base
}

func usernameWithSuffix(base string, attempt int) string {
	if attempt == 0 {
		return base
	}
	suffix := fmt.Sprintf("_%d", attempt)
	trimmed := strings.TrimRight(base[:min(len(base), usersmodels.MaxUsernameLength-len(suffix))], "_")
	if trimmed == "" {
		trimmed = "user"
	}
	return trimmed + suffix
}

func (s *oauthService) existingIdentitySession(ctx context.Context, provider authmodels.Provider, profile authmodels.OAuthProfile, client sessionsmodels.ClientInfo) (AuthSession, error) {
	identity, err := s.identities.GetAuthIdentity(ctx, provider, profile.ProviderAccountID)
	if err != nil {
		return AuthSession{}, err
	}
	user, err := s.users.GetUserByID(ctx, identity.UserID)
	if err != nil {
		return AuthSession{}, err
	}
	return s.newSessionFor(ctx, user, client)
}

func (s *oauthService) newSessionFor(ctx context.Context, user usersmodels.User, client sessionsmodels.ClientInfo) (AuthSession, error) {
	session, err := newSession(ctx, user.ID, client, s.locator, s.sessionTTL, s.logger)
	if err != nil {
		return AuthSession{}, err
	}
	if err := s.sessions.CreateSession(ctx, session); err != nil {
		return AuthSession{}, err
	}
	return AuthSession{SessionID: session.ID, User: user}, nil
}

func nullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
