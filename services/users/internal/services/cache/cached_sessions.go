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
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
)

type CachedSessions struct {
	repo sessionsrepo.SessionRepository
	decorator.Base
}

var _ sessionsrepo.SessionRepository = (*CachedSessions)(nil)

func (s *CachedSessions) GetSessionByID(ctx context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	resource := keys.SessionResource(id.String())
	return coalescer.Coalesce(s.Flights, ctx, keys.FlightKey("session", resource), func(ctx context.Context) (sessionsmodels.SessionLookup, error) {
		return s.read(ctx, resource, id)
	})
}

func (s *CachedSessions) CreateSession(ctx context.Context, session sessionsmodels.Session) error {
	return s.Query(ctx, func(ctx context.Context) error {
		return s.repo.CreateSession(ctx, session)
	})
}

func (s *CachedSessions) TouchSession(ctx context.Context, in sessionsrepo.TouchSessionInput) (bool, error) {
	return decorator.Within(ctx, s.QueryTimeout, func(ctx context.Context) (bool, error) {
		return s.repo.TouchSession(ctx, in)
	})
}

func (s *CachedSessions) ListSessionsForUser(ctx context.Context, userID, currentID uuid.UUID) ([]sessionsmodels.SessionSummary, error) {
	return decorator.Within(ctx, s.QueryTimeout, func(ctx context.Context) ([]sessionsmodels.SessionSummary, error) {
		return s.repo.ListSessionsForUser(ctx, userID, currentID)
	})
}

func (s *CachedSessions) RevokeSession(ctx context.Context, id, userID uuid.UUID) error {
	resource := keys.SessionResource(id.String())
	return s.Write(ctx, resource, func(ctx context.Context) error {
		if err := s.Query(ctx, func(ctx context.Context) error {
			return s.repo.RevokeSession(ctx, id, userID)
		}); err != nil {
			return err
		}
		s.InvalidateKeys(ctx, keys.DataKey(resource))
		s.MarkMissing(ctx, resource)
		return nil
	})
}

func (s *CachedSessions) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID) error {
	resource := keys.SessionEpochResource(userID.String())
	return s.Write(ctx, resource, func(ctx context.Context) error {
		if err := s.Query(ctx, func(ctx context.Context) error {
			return s.repo.RevokeAllSessionsForUser(ctx, userID)
		}); err != nil {
			return err
		}

		epoch, err := uuid.NewRandom()
		if err != nil {
			s.Logger.Warn("services: session epoch generation failed", zap.String("user", userID.String()), zap.Error(err))
			return nil
		}
		s.Put(ctx, keys.DataKey(resource), epoch.String(), keys.SessionEpochTTL)
		return nil
	})
}

func (s *CachedSessions) CleanupExpiredSessions(ctx context.Context, limit int) (int, error) {
	return decorator.Within(ctx, s.QueryTimeout, func(ctx context.Context) (int, error) {
		return s.repo.CleanupExpiredSessions(ctx, limit)
	})
}

func (s *CachedSessions) read(ctx context.Context, resource string, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	return decorator.ReadThrough(ctx, &s.Base, resource, models.ErrInvalidToken,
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
				s.MarkMissing(ctx, resource)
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
	var entry sessionEnvelope
	_, ok, _ := decorator.TryGet(ctx, &s.Base, s.Ops.Get, keys.DataKey(resource), &entry, func(e sessionEnvelope) bool {
		return e.Version == sessionEnvelopeVersion &&
			!e.Lookup.Session.RevokedAt.Valid && e.Lookup.Session.ExpiresAt.After(time.Now())
	})
	if !ok {
		return sessionsmodels.SessionLookup{}, "", false
	}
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
	key := keys.DataKey(keys.SessionEpochResource(userID.String()))
	var value string
	_, ok, err := decorator.TryGet(ctx, &s.Base, s.Ops.Epoch, key, &value, nil)
	if err != nil {
		return "", err
	}
	if !ok {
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
	s.Put(ctx, keys.DataKey(resource), sessionEnvelope{
		Version: sessionEnvelopeVersion,
		Epoch:   epoch,
		Lookup:  lookup,
	}, ttl)
}
