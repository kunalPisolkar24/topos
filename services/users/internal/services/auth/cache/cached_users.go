package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	usersrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/users"
)

type CachedUsers struct {
	repo         usersrepo.UserRepository
	store        store.Store
	locker       lock.Locker
	policy       lock.Policy
	queryTimeout time.Duration
	flights      coalescer.Coalescer
	telemetry    observability.Telemetry
	logger       *zap.Logger
}

func (s *CachedUsers) recordCache(operation string, result observability.CacheResult, start time.Time) {
	if s.telemetry != nil {
		s.telemetry.RecordCacheOp(operation, result, time.Since(start))
	}
}

var _ usersrepo.UserRepository = (*CachedUsers)(nil)

func (s *CachedUsers) GetCredentialsByEmail(ctx context.Context, email string) (authmodels.Credentials, error) {
	resource := keys.EmailResource(email)
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey("credentials", resource), func(ctx context.Context) (authmodels.Credentials, error) {
		if s.missing(ctx, keys.MissKey(resource)) {
			return authmodels.Credentials{}, models.ErrNotFound
		}

		credentials, err := within(ctx, s.queryTimeout, func(ctx context.Context) (authmodels.Credentials, error) {
			return s.repo.GetCredentialsByEmail(ctx, email)
		})
		if err != nil && errors.Is(err, models.ErrNotFound) {
			s.markMissing(ctx, resource)
		}
		return credentials, err
	})
}

func (s *CachedUsers) GetUserByID(ctx context.Context, id uuid.UUID) (authmodels.User, error) {
	resource := keys.UserResource(id.String())
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey("user", resource), func(ctx context.Context) (authmodels.User, error) {
		return s.read(ctx, keys.DataKey(resource), resource, func(ctx context.Context) (authmodels.User, error) {
			return s.repo.GetUserByID(ctx, id)
		})
	})
}

func (s *CachedUsers) GetUserByEmail(ctx context.Context, email string) (authmodels.User, error) {
	id, err := s.resolveIDByEmail(ctx, email)
	if err != nil {
		return authmodels.User{}, err
	}
	userID, err := uuid.Parse(id)
	if err != nil {
		return authmodels.User{}, fmt.Errorf("services: email pointer: %w", err)
	}
	return s.GetUserByID(ctx, userID)
}

func (s *CachedUsers) GetUserByUsername(ctx context.Context, username string) (authmodels.User, error) {
	id, err := s.resolveIDByUsername(ctx, username)
	if err != nil {
		return authmodels.User{}, err
	}
	userID, err := uuid.Parse(id)
	if err != nil {
		return authmodels.User{}, fmt.Errorf("services: username pointer: %w", err)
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
		_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, s.repo.UpdateUserProfile(ctx, in)
		})
		if err != nil {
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
		_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, s.repo.SetEmailVerified(ctx, id, verifiedAt)
		})
		if err != nil {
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
	fetch func(context.Context) (authmodels.User, error),
) (authmodels.User, error) {
	missKey := keys.MissKey(resource)
	if s.missing(ctx, missKey) {
		return authmodels.User{}, models.ErrNotFound
	}
	if user, ok := s.cached(ctx, key); ok {
		return user, nil
	}

	return lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (authmodels.User, error) {
		if s.missing(ctx, missKey) {
			return authmodels.User{}, models.ErrNotFound
		}
		if user, ok := s.cached(ctx, key); ok {
			return user, nil
		}

		user, err := within(ctx, s.queryTimeout, fetch)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				s.markMissing(ctx, resource)
			}
			return authmodels.User{}, err
		}
		s.put(ctx, key, newEnvelope(user), keys.UserTTL)
		return user, nil
	})
}

func (s *CachedUsers) resolveIDByEmail(ctx context.Context, email string) (string, error) {
	return s.resolveID(ctx, "email", keys.EmailResource(email), func(ctx context.Context) (authmodels.User, error) {
		return s.repo.GetUserByEmail(ctx, email)
	})
}

func (s *CachedUsers) resolveIDByUsername(ctx context.Context, username string) (string, error) {
	return s.resolveID(ctx, "username", keys.UsernameResource(username), func(ctx context.Context) (authmodels.User, error) {
		return s.repo.GetUserByUsername(ctx, username)
	})
}

func (s *CachedUsers) resolveID(ctx context.Context, kind, resource string, fetch func(context.Context) (authmodels.User, error)) (string, error) {
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey(kind, resource), func(ctx context.Context) (string, error) {
		key := keys.DataKey(resource)
		missKey := keys.MissKey(resource)

		if s.missing(ctx, missKey) {
			return "", models.ErrNotFound
		}
		if id, ok := s.pointer(ctx, key); ok {
			return id, nil
		}

		return lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (string, error) {
			if s.missing(ctx, missKey) {
				return "", models.ErrNotFound
			}
			if id, ok := s.pointer(ctx, key); ok {
				return id, nil
			}

			user, err := within(ctx, s.queryTimeout, fetch)
			if err != nil {
				if errors.Is(err, models.ErrNotFound) {
					s.markMissing(ctx, resource)
				}
				return "", err
			}
			s.put(ctx, key, user.ID.String(), keys.EmailTTL)
			return user.ID.String(), nil
		})
	})
}

func (s *CachedUsers) write(ctx context.Context, resource string, fn func(context.Context) error) error {
	_, err := lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

func (s *CachedUsers) cached(ctx context.Context, key string) (authmodels.User, bool) {
	start := time.Now()
	var entry envelope
	found, err := s.store.Get(ctx, key, &entry)
	if err != nil {
		s.recordCache(observability.CacheOperationUserGet, observability.CacheError, start)
		s.logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return authmodels.User{}, false
	}
	if !found || entry.Version != envelopeVersion {
		s.recordCache(observability.CacheOperationUserGet, observability.CacheMiss, start)
		return authmodels.User{}, false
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

func (s *CachedUsers) missing(ctx context.Context, key string) bool {
	start := time.Now()
	var marker string
	found, err := s.store.Get(ctx, key, &marker)
	if err != nil {
		s.recordCache(observability.CacheOperationUserNegative, observability.CacheError, start)
		s.logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return false
	}
	marked := found && marker == missingMarker
	result := observability.CacheMiss
	if marked {
		result = observability.CacheHit
	}
	s.recordCache(observability.CacheOperationUserNegative, result, start)
	return marked
}

func (s *CachedUsers) markMissing(ctx context.Context, resource string) {
	s.put(ctx, keys.MissKey(resource), missingMarker, keys.NegativeTTL)
}

func (s *CachedUsers) put(ctx context.Context, key string, value any, ttl time.Duration) {
	start := time.Now()
	if err := s.store.Set(ctx, key, value, ttl); err != nil {
		s.recordCache(observability.CacheOperationUserPut, observability.CacheError, start)
		s.logger.Warn("cache: write failed", zap.String("key", key), zap.Error(err))
		return
	}
	s.recordCache(observability.CacheOperationUserPut, observability.CacheOK, start)
}

func (s *CachedUsers) invalidate(ctx context.Context, keys ...string) {
	start := time.Now()
	if err := s.store.Delete(ctx, keys...); err != nil {
		s.recordCache(observability.CacheOperationUserInvalidate, observability.CacheError, start)
		s.logger.Warn("cache: invalidation failed", zap.Strings("keys", keys), zap.Error(err))
		return
	}
	s.recordCache(observability.CacheOperationUserInvalidate, observability.CacheOK, start)
}

func newEnvelope(user authmodels.User) envelope {
	return envelope{Version: envelopeVersion, User: user}
}

func within[T any](ctx context.Context, timeout time.Duration, fn func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctx)
}
