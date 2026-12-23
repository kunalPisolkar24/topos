package cache

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
)

type CachedRegistrations struct {
	repo authrepo.RegistrationRepository
	base
}

var _ authrepo.RegistrationRepository = (*CachedRegistrations)(nil)

func (s *CachedRegistrations) RegisterUser(ctx context.Context, user usersmodels.User, session sessionsmodels.Session, identityID uuid.UUID) error {
	if err := s.query(ctx, func(ctx context.Context) error {
		return s.repo.RegisterUser(ctx, user, session, identityID)
	}); err != nil {
		return err
	}

	s.invalidateUserPointers(ctx, user.Email, user.Username)
	return nil
}

func (s *CachedRegistrations) RegisterOAuthUser(ctx context.Context, in authrepo.RegisterOAuthUserInput) error {
	if err := s.query(ctx, func(ctx context.Context) error {
		return s.repo.RegisterOAuthUser(ctx, in)
	}); err != nil {
		return err
	}

	s.invalidateUserPointers(ctx, in.User.Email, in.User.Username)
	return nil
}

func (s *CachedRegistrations) invalidateUserPointers(ctx context.Context, email, username string) {
	keysToDelete := []string{}
	emailResource := keys.EmailResource(email)
	keysToDelete = append(keysToDelete, keys.DataKey(emailResource), keys.MissKey(emailResource))
	if username != "" {
		usernameResource := keys.UsernameResource(username)
		keysToDelete = append(keysToDelete, keys.DataKey(usernameResource), keys.MissKey(usernameResource))
	}
	if err := s.store.Delete(ctx, keysToDelete...); err != nil {
		s.logger.Warn("cache: registration invalidation failed", zap.Error(err))
	}
}
