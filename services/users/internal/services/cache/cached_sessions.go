package cache

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
)

type CachedSessions struct {
	repo sessionsrepo.SessionRepository
	base
	flights coalescer.Coalescer
}

var _ sessionsrepo.SessionRepository = (*CachedSessions)(nil)

func (s *CachedSessions) GetSessionByID(ctx context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	resource := keys.SessionResource(id.String())
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey("session", resource), func(ctx context.Context) (sessionsmodels.SessionLookup, error) {
		return s.read(ctx, resource, id)
	})
}

func (s *CachedSessions) CreateSession(ctx context.Context, session sessionsmodels.Session) error {
	return s.query(ctx, func(ctx context.Context) error {
		return s.repo.CreateSession(ctx, session)
	})
}

func (s *CachedSessions) TouchSession(ctx context.Context, in sessionsrepo.TouchSessionInput) (bool, error) {
	return within(ctx, s.queryTimeout, func(ctx context.Context) (bool, error) {
		return s.repo.TouchSession(ctx, in)
	})
}

func (s *CachedSessions) ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	return within(ctx, s.queryTimeout, func(ctx context.Context) ([]sessionsmodels.SessionSummary, error) {
		return s.repo.ListSessionsForUser(ctx, userID, currentID)
	})
}

func (s *CachedSessions) RevokeSession(ctx context.Context, id, userID uuid.UUID) error {
	resource := keys.SessionResource(id.String())
	return s.write(ctx, resource, func(ctx context.Context) error {
		if err := s.query(ctx, func(ctx context.Context) error {
			return s.repo.RevokeSession(ctx, id, userID)
		}); err != nil {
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
		if err := s.query(ctx, func(ctx context.Context) error {
			return s.repo.RevokeAllSessionsForUser(ctx, userID)
		}); err != nil {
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

func (s *CachedSessions) read(ctx context.Context, resource string, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	return readThrough(ctx, &s.base, resource, models.ErrInvalidToken,
		func(ctx context.Context) (sessionsmodels.SessionLookup, bool) {
			lookup, epoch, ok := s.cached(ctx, resource)
			if !ok || !s.epochMatches(ctx, lookup.Session.UserID, epoch) {
				return sessionsmodels.SessionLookup{}, false
			}
			return lookup, true
		},
		func(ctx context.Context) (sessionsmodels.SessionLookup, error) {
			return s.repo.GetSessionByID(ctx, id)
		},
		func(ctx context.Context, lookup sessionsmodels.SessionLookup) {
			if lookup.Session.RevokedAt.Valid || !lookup.Session.ExpiresAt.After(time.Now()) {
				s.markMissing(ctx, resource)
				return
			}
			s.putSession(ctx, resource, lookup)
		},
		func(err error) bool {
			return errors.Is(err, models.ErrInvalidToken) || errors.Is(err, models.ErrNotFound)
		},
	)
}

func (s *CachedSessions) cached(ctx context.Context, resource string) (sessionsmodels.SessionLookup, string, bool) {
	start := time.Now()
	var entry sessionEnvelope
	found, err := s.store.Get(ctx, keys.DataKey(resource), &entry)
	if err != nil {
		s.recordCache(observability.CacheOperationSessionGet, observability.CacheError, start)
		s.logger.Warn("cache: session read failed", zap.String("key", resource), zap.Error(err))
		return sessionsmodels.SessionLookup{}, "", false
	}
	if !found || entry.Version != sessionEnvelopeVersion {
		s.recordCache(observability.CacheOperationSessionGet, observability.CacheMiss, start)
		return sessionsmodels.SessionLookup{}, "", false
	}
	if entry.Lookup.Session.RevokedAt.Valid || !entry.Lookup.Session.ExpiresAt.After(time.Now()) {
		s.recordCache(observability.CacheOperationSessionGet, observability.CacheMiss, start)
		return sessionsmodels.SessionLookup{}, "", false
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

func (s *CachedSessions) putSession(ctx context.Context, resource string, lookup sessionsmodels.SessionLookup) {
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
