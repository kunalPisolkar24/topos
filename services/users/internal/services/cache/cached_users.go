package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type CachedUsers struct {
	repo usersrepo.UserRepository
	base
	flights coalescer.Coalescer
}

var _ usersrepo.UserRepository = (*CachedUsers)(nil)

func (s *CachedUsers) GetCredentialsByEmail(ctx context.Context, email string) (usersmodels.Credentials, error) {
	resource := keys.EmailResource(email)
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey("credentials", resource), func(ctx context.Context) (usersmodels.Credentials, error) {
		if s.missing(ctx, keys.MissKey(resource)) {
			return usersmodels.Credentials{}, models.ErrNotFound
		}

		credentials, err := within(ctx, s.queryTimeout, func(ctx context.Context) (usersmodels.Credentials, error) {
			return s.repo.GetCredentialsByEmail(ctx, email)
		})
		if err != nil && errors.Is(err, models.ErrNotFound) {
			s.markMissing(ctx, resource)
		}
		return credentials, err
	})
}

func (s *CachedUsers) GetUserByID(ctx context.Context, id uuid.UUID) (usersmodels.User, error) {
	resource := keys.UserResource(id.String())
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey("user", resource), func(ctx context.Context) (usersmodels.User, error) {
		return s.read(ctx, keys.DataKey(resource), resource, func(ctx context.Context) (usersmodels.User, error) {
			return s.repo.GetUserByID(ctx, id)
		})
	})
}

func (s *CachedUsers) GetUserByEmail(ctx context.Context, email string) (usersmodels.User, error) {
	id, err := s.resolveIDByEmail(ctx, email)
	if err != nil {
		return usersmodels.User{}, err
	}
	userID, err := uuid.Parse(id)
	if err != nil {
		return usersmodels.User{}, fmt.Errorf("services: email pointer: %w", err)
	}
	return s.GetUserByID(ctx, userID)
}

func (s *CachedUsers) GetUserByUsername(ctx context.Context, username string) (usersmodels.User, error) {
	id, err := s.resolveIDByUsername(ctx, username)
	if err != nil {
		return usersmodels.User{}, err
	}
	userID, err := uuid.Parse(id)
	if err != nil {
		return usersmodels.User{}, fmt.Errorf("services: username pointer: %w", err)
	}
	return s.GetUserByID(ctx, userID)
}

func (s *CachedUsers) UpdateUserProfile(ctx context.Context, in usersrepo.UpdateUserProfileInput) error {
	resource := keys.UserResource(in.ID.String())
	// Capture the current handle so its pointer can be dropped on rename.
	oldUsername := ""
	if current, err := s.GetUserByID(ctx, in.ID); err == nil {
		oldUsername = current.Username
	}
	return s.write(ctx, resource, func(ctx context.Context) error {
		if err := s.query(ctx, func(ctx context.Context) error {
			return s.repo.UpdateUserProfile(ctx, in)
		}); err != nil {
			return err
		}
		s.invalidate(ctx, keys.DataKey(resource))
		for _, name := range []string{oldUsername, in.Username} {
			if name != "" {
				usernameResource := keys.UsernameResource(name)
				s.invalidate(ctx, keys.DataKey(usernameResource), keys.MissKey(usernameResource))
			}
		}
		return nil
	})
}

func (s *CachedUsers) SetEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error {
	resource := keys.UserResource(id.String())
	return s.write(ctx, resource, func(ctx context.Context) error {
		if err := s.query(ctx, func(ctx context.Context) error {
			return s.repo.SetEmailVerified(ctx, id, verifiedAt)
		}); err != nil {
			return err
		}
		s.invalidate(ctx, keys.DataKey(resource))
		return nil
	})
}

func (s *CachedUsers) Invalidate(ctx context.Context, id uuid.UUID) error {
	resource := keys.UserResource(id.String())
	return s.write(ctx, resource, func(ctx context.Context) error {
		s.invalidate(ctx, keys.DataKey(resource))
		return nil
	})
}

func (s *CachedUsers) read(
	ctx context.Context,
	key, resource string,
	fetch func(context.Context) (usersmodels.User, error),
) (usersmodels.User, error) {
	return readThrough(ctx, &s.base, resource, models.ErrNotFound,
		func(ctx context.Context) (usersmodels.User, bool) {
			return s.cached(ctx, key)
		},
		fetch,
		func(ctx context.Context, user usersmodels.User) {
			s.put(ctx, key, newEnvelope(user), keys.UserTTL)
		},
		func(err error) bool { return errors.Is(err, models.ErrNotFound) },
	)
}

func (s *CachedUsers) resolveIDByEmail(ctx context.Context, email string) (string, error) {
	return s.resolveID(ctx, "email", keys.EmailResource(email), func(ctx context.Context) (usersmodels.User, error) {
		return s.repo.GetUserByEmail(ctx, email)
	})
}

func (s *CachedUsers) resolveIDByUsername(ctx context.Context, username string) (string, error) {
	return s.resolveID(ctx, "username", keys.UsernameResource(username), func(ctx context.Context) (usersmodels.User, error) {
		return s.repo.GetUserByUsername(ctx, username)
	})
}

func (s *CachedUsers) resolveID(ctx context.Context, kind, resource string, fetch func(context.Context) (usersmodels.User, error)) (string, error) {
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey(kind, resource), func(ctx context.Context) (string, error) {
		key := keys.DataKey(resource)
		return readThrough(ctx, &s.base, resource, models.ErrNotFound,
			func(ctx context.Context) (string, bool) {
				return s.pointer(ctx, key)
			},
			func(ctx context.Context) (string, error) {
				user, err := fetch(ctx)
				if err != nil {
					return "", err
				}
				return user.ID.String(), nil
			},
			func(ctx context.Context, id string) {
				s.put(ctx, key, id, keys.EmailTTL)
			},
			func(err error) bool { return errors.Is(err, models.ErrNotFound) },
		)
	})
}

func (s *CachedUsers) cached(ctx context.Context, key string) (usersmodels.User, bool) {
	start := time.Now()
	var entry envelope
	found, err := s.store.Get(ctx, key, &entry)
	if err != nil {
		s.recordCache(observability.CacheOperationUserGet, observability.CacheError, start)
		s.logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return usersmodels.User{}, false
	}
	if !found || entry.Version != envelopeVersion {
		s.recordCache(observability.CacheOperationUserGet, observability.CacheMiss, start)
		return usersmodels.User{}, false
	}
	s.recordCache(observability.CacheOperationUserGet, observability.CacheHit, start)
	return entry.User, true
}

func (s *CachedUsers) pointer(ctx context.Context, key string) (string, bool) {
	start := time.Now()
	var id string
	found, err := s.store.Get(ctx, key, &id)
	if err != nil {
		s.recordCache(observability.CacheOperationUserPointer, observability.CacheError, start)
		s.logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return "", false
	}
	hit := found && id != ""
	result := observability.CacheMiss
	if hit {
		result = observability.CacheHit
	}
	s.recordCache(observability.CacheOperationUserPointer, result, start)
	return id, hit
}

func newEnvelope(user usersmodels.User) envelope {
	return envelope{Version: envelopeVersion, User: user}
}
