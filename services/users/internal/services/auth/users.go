package auth

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type UserService struct {
	users    usersrepo.UserRepository
	sessions sessionsrepo.SessionRepository
	cache    services.UserCacheInvalidator
	logger   *zap.Logger
}

func (s *UserService) GetMe(ctx context.Context, id uuid.UUID) (authmodels.User, error) {
	return s.users.GetUserByID(ctx, id)
}

func (s *UserService) Logout(ctx context.Context, userID, sessionID uuid.UUID) error {
	if err := s.sessions.RevokeSession(ctx, sessionID, userID); err != nil {
		return err
	}
	return s.invalidateCache(ctx, userID)
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, in services.UpdateProfileInput) (authmodels.User, error) {
	firstName := strings.TrimSpace(in.FirstName)
	lastName := strings.TrimSpace(in.LastName)
	username := normalizeUsername(in.Username)
	avatarURL := strings.TrimSpace(in.AvatarURL)
	bio := strings.TrimSpace(in.Bio)
	bannerURL := strings.TrimSpace(in.BannerURL)
	if !validNamePart(firstName) || !validNamePart(lastName) {
		return authmodels.User{}, services.ErrInvalidInput
	}
	if username != "" && !validUsername(username) {
		return authmodels.User{}, services.ErrInvalidInput
	}
	if !validBio(bio) || !validProfileURL(avatarURL) || !validProfileURL(bannerURL) {
		return authmodels.User{}, services.ErrInvalidInput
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
		return authmodels.User{}, err
	}
	return s.users.GetUserByID(ctx, userID)
}

func validNamePart(value string) bool {
	return value != "" && len([]rune(value)) <= maxNameLength
}

func normalizeUsername(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func validUsername(value string) bool {
	return usernamePattern.MatchString(value)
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

func (s *UserService) ListSessions(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error) {
	return s.sessions.ListSessionsForUser(ctx, userID, currentID)
}

func (s *UserService) RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error {
	if err := s.sessions.RevokeSession(ctx, sessionID, userID); err != nil {
		return err
	}
	return s.invalidateCache(ctx, userID)
}

func (s *UserService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	if err := s.sessions.RevokeAllSessionsForUser(ctx, userID); err != nil {
		return err
	}
	return s.invalidateCache(ctx, userID)
}

func (s *UserService) Cleanup(ctx context.Context, batchLimit int) (int, error) {
	if batchLimit < 1 || batchLimit > maxCleanupBatch {
		return 0, services.ErrInvalidInput
	}
	return s.sessions.CleanupExpiredSessions(ctx, batchLimit)
}

func (s *UserService) invalidateCache(ctx context.Context, userID uuid.UUID) error {
	if err := s.cache.Invalidate(ctx, userID); err != nil {
		s.logger.Warn("services: logout cache invalidation failed", zap.String("user", userID.String()), zap.Error(err))
	}
	return nil
}
