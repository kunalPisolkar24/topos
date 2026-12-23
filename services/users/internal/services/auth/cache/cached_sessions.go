package cache

import (
	"context"
	"errors"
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
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
)

type CachedSessions struct {
	repo         authrepo.SessionRepository
	store        store.Store
	locker       lock.Locker
	policy       lock.Policy
	queryTimeout time.Duration
	flights      coalescer.Coalescer
	telemetry    observability.Telemetry
	logger       *zap.Logger
}

func (s *CachedSessions) recordCache(operation string, result observability.CacheResult, start time.Time) {
	if s.telemetry != nil {
		s.telemetry.RecordCacheOp(operation, result, time.Since(start))
	}
}

var _ authrepo.SessionRepository = (*CachedSessions)(nil)

func (s *CachedSessions) GetSessionByID(ctx context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	resource := keys.SessionResource(id.String())
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey("session", resource), func(ctx context.Context) (authmodels.SessionLookup, error) {
		return s.read(ctx, resource, id)
	})
}

func (s *CachedSessions) RegisterUser(ctx context.Context, user authmodels.User, session authmodels.Session, identityID uuid.UUID) error {
	_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, s.repo.RegisterUser(ctx, user, session, identityID)
	})
	if err != nil {
		return err
	}

	email := keys.EmailResource(user.Email)
	s.invalidate(ctx, keys.DataKey(email), keys.MissKey(email))
	if user.Username != "" {
		username := keys.UsernameResource(user.Username)
		s.invalidate(ctx, keys.DataKey(username), keys.MissKey(username))
	}
	return nil
}

func (s *CachedSessions) RegisterOAuthUser(ctx context.Context, in authrepo.RegisterOAuthUserInput) error {
	_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, s.repo.RegisterOAuthUser(ctx, in)
	})
	if err != nil {
		return err
	}

	email := keys.EmailResource(in.User.Email)
	s.invalidate(ctx, keys.DataKey(email), keys.MissKey(email))
	if in.User.Username != "" {
		username := keys.UsernameResource(in.User.Username)
		s.invalidate(ctx, keys.DataKey(username), keys.MissKey(username))
	}
	return nil
}

func (s *CachedSessions) CreateSession(ctx context.Context, session authmodels.Session) error {
	_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, s.repo.CreateSession(ctx, session)
	})
	return err
}

func (s *CachedSessions) TouchSession(ctx context.Context, in authrepo.TouchSessionInput) (bool, error) {
	return within(ctx, s.queryTimeout, func(ctx context.Context) (bool, error) {
		return s.repo.TouchSession(ctx, in)
	})
}

func (s *CachedSessions) ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]authmodels.SessionSummary, error) {
	return within(ctx, s.queryTimeout, func(ctx context.Context) ([]authmodels.SessionSummary, error) {
		return s.repo.ListSessionsForUser(ctx, userID, currentID)
	})
}

func (s *CachedSessions) RevokeSession(ctx context.Context, id, userID uuid.UUID) error {
	resource := keys.SessionResource(id.String())
	return s.write(ctx, resource, func(ctx context.Context) error {
		_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, s.repo.RevokeSession(ctx, id, userID)
		})
		if err != nil {
			return err
		}
		s.invalidate(ctx, keys.DataKey(resource))
		s.markMissing(ctx, resource)
		return nil
	})
}

func (s *CachedSessions) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID) error {
	resource := keys.SessionEpochResource(userID.String())
	return s.write(ctx, resource, func(ctx context.Context) error {
		_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
			return struct{}{}, s.repo.RevokeAllSessionsForUser(ctx, userID)
		})
		if err != nil {
			return err
		}

		epoch, err := uuid.NewRandom()
		if err != nil {
			s.logger.Warn("services: session epoch generation failed", zap.String("user", userID.String()), zap.Error(err))
			return nil
		}
		s.put(ctx, keys.DataKey(resource), epoch.String(), keys.SessionEpochTTL)
		return nil
	})
}

func (s *CachedSessions) CleanupExpiredSessions(ctx context.Context, limit int) (int, error) {
	return within(ctx, s.queryTimeout, func(ctx context.Context) (int, error) {
		return s.repo.CleanupExpiredSessions(ctx, limit)
	})
}

func (s *CachedSessions) read(ctx context.Context, resource string, id uuid.UUID) (authmodels.SessionLookup, error) {
	missKey := keys.MissKey(resource)
	if s.missing(ctx, missKey) {
		return authmodels.SessionLookup{}, models.ErrInvalidToken
	}
	if lookup, epoch, ok := s.cached(ctx, resource); ok && s.epochMatches(ctx, lookup.Session.UserID, epoch) {
		return lookup, nil
	}

	return lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (authmodels.SessionLookup, error) {
		if s.missing(ctx, missKey) {
			return authmodels.SessionLookup{}, models.ErrInvalidToken
		}
		if lookup, epoch, ok := s.cached(ctx, resource); ok && s.epochMatches(ctx, lookup.Session.UserID, epoch) {
			return lookup, nil
		}

		lookup, err := within(ctx, s.queryTimeout, func(ctx context.Context) (authmodels.SessionLookup, error) {
			return s.repo.GetSessionByID(ctx, id)
		})
		if err != nil {
			if errors.Is(err, models.ErrInvalidToken) || errors.Is(err, models.ErrNotFound) {
				s.markMissing(ctx, resource)
			}
			return authmodels.SessionLookup{}, err
		}
		if lookup.Session.RevokedAt.Valid || !lookup.Session.ExpiresAt.After(time.Now()) {
			s.markMissing(ctx, resource)
			return lookup, nil
		}

		s.putSession(ctx, resource, lookup)
		return lookup, nil
	})
}

func (s *CachedSessions) cached(ctx context.Context, resource string) (authmodels.SessionLookup, string, bool) {
	start := time.Now()
	var entry sessionEnvelope
	found, err := s.store.Get(ctx, keys.DataKey(resource), &entry)
	if err != nil {
		s.recordCache(observability.CacheOperationSessionGet, observability.CacheError, start)
		s.logger.Warn("cache: session read failed", zap.String("key", resource), zap.Error(err))
		return authmodels.SessionLookup{}, "", false
	}
	if !found || entry.Version != sessionEnvelopeVersion {
		s.recordCache(observability.CacheOperationSessionGet, observability.CacheMiss, start)
		return authmodels.SessionLookup{}, "", false
	}
	if entry.Lookup.Session.RevokedAt.Valid || !entry.Lookup.Session.ExpiresAt.After(time.Now()) {
		s.recordCache(observability.CacheOperationSessionGet, observability.CacheMiss, start)
		return authmodels.SessionLookup{}, "", false
	}
	s.recordCache(observability.CacheOperationSessionGet, observability.CacheHit, start)
	return entry.Lookup, entry.Epoch, true
}

func (s *CachedSessions) epochMatches(ctx context.Context, userID uuid.UUID, cached string) bool {
	current, err := s.epoch(ctx, userID)
	if err != nil {
		return false
	}
	return current == cached
}

func (s *CachedSessions) epoch(ctx context.Context, userID uuid.UUID) (string, error) {
	start := time.Now()
	key := keys.DataKey(keys.SessionEpochResource(userID.String()))
	var value string
	found, err := s.store.Get(ctx, key, &value)
	if err != nil {
		s.recordCache(observability.CacheOperationSessionEpoch, observability.CacheError, start)
		s.logger.Warn("cache: session epoch read failed", zap.String("user", userID.String()), zap.Error(err))
		return "", err
	}
	result := observability.CacheMiss
	if found {
		result = observability.CacheHit
	}
	s.recordCache(observability.CacheOperationSessionEpoch, result, start)
	if !found {
		return "", nil
	}
	return value, nil
}

func (s *CachedSessions) putSession(ctx context.Context, resource string, lookup authmodels.SessionLookup) {
	ttl := min(keys.SessionTTL, time.Until(lookup.Session.ExpiresAt))
	if ttl <= 0 {
		return
	}

	epoch, err := s.epoch(ctx, lookup.Session.UserID)
	if err != nil {
		epoch = ""
	}
	s.put(ctx, keys.DataKey(resource), sessionEnvelope{
		Version: sessionEnvelopeVersion,
		Epoch:   epoch,
		Lookup:  lookup,
	}, ttl)
}

func (s *CachedSessions) write(ctx context.Context, resource string, fn func(context.Context) error) error {
	_, err := lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

func (s *CachedSessions) missing(ctx context.Context, key string) bool {
	start := time.Now()
	var marker string
	found, err := s.store.Get(ctx, key, &marker)
	if err != nil {
		s.recordCache(observability.CacheOperationSessionNegative, observability.CacheError, start)
		s.logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return false
	}
	marked := found && marker == missingMarker
	result := observability.CacheMiss
	if marked {
		result = observability.CacheHit
	}
	s.recordCache(observability.CacheOperationSessionNegative, result, start)
	return marked
}

func (s *CachedSessions) markMissing(ctx context.Context, resource string) {
	s.put(ctx, keys.MissKey(resource), missingMarker, keys.NegativeTTL)
}

func (s *CachedSessions) put(ctx context.Context, key string, value any, ttl time.Duration) {
	start := time.Now()
	if err := s.store.Set(ctx, key, value, ttl); err != nil {
		s.recordCache(observability.CacheOperationSessionPut, observability.CacheError, start)
		s.logger.Warn("cache: write failed", zap.String("key", key), zap.Error(err))
		return
	}
	s.recordCache(observability.CacheOperationSessionPut, observability.CacheOK, start)
}

func (s *CachedSessions) invalidate(ctx context.Context, cacheKeys ...string) {
	start := time.Now()
	if err := s.store.Delete(ctx, cacheKeys...); err != nil {
		s.recordCache(observability.CacheOperationSessionInvalidate, observability.CacheError, start)
		s.logger.Warn("cache: session invalidation failed", zap.Strings("keys", cacheKeys), zap.Error(err))
		return
	}
	s.recordCache(observability.CacheOperationSessionInvalidate, observability.CacheOK, start)
}
