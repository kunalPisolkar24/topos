package cache

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
)

type CachedRegistrations struct {
	repo         authrepo.RegistrationRepository
	store        store.Store
	queryTimeout time.Duration
	logger       *zap.Logger
}

var _ authrepo.RegistrationRepository = (*CachedRegistrations)(nil)

func (s *CachedRegistrations) RegisterUser(ctx context.Context, user authmodels.User, session authmodels.Session, identityID uuid.UUID) error {
	_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, s.repo.RegisterUser(ctx, user, session, identityID)
	})
	if err != nil {
		return err
	}

	s.invalidateUserPointers(ctx, user.Email, user.Username)
	return nil
}

func (s *CachedRegistrations) RegisterOAuthUser(ctx context.Context, in authrepo.RegisterOAuthUserInput) error {
	_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, s.repo.RegisterOAuthUser(ctx, in)
	})
	if err != nil {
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
