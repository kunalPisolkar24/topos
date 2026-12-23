package cache

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

// base holds the cache plumbing shared by the decorators; the operation
// names differ per resource domain and are set at construction.
type base struct {
	store        store.Store
	locker       lock.Locker
	policy       lock.Policy
	telemetry    observability.Telemetry
	logger       *zap.Logger
	queryTimeout time.Duration

	negativeOp        string
	putOp             string
	invalidateOp      string
	invalidateWarning string
}

func (s *base) recordCache(operation string, result observability.CacheResult, start time.Time) {
	if s.telemetry != nil {
		s.telemetry.RecordCacheOp(operation, result, time.Since(start))
	}
}

func (s *base) write(ctx context.Context, resource string, fn func(context.Context) error) error {
	_, err := lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

func (s *base) missing(ctx context.Context, key string) bool {
	start := time.Now()
	var marker string
	found, err := s.store.Get(ctx, key, &marker)
	if err != nil {
		s.recordCache(s.negativeOp, observability.CacheError, start)
		s.logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return false
	}
	marked := found && marker == missingMarker
	result := observability.CacheMiss
	if marked {
		result = observability.CacheHit
	}
	s.recordCache(s.negativeOp, result, start)
	return marked
}

func (s *base) markMissing(ctx context.Context, resource string) {
	s.put(ctx, keys.MissKey(resource), missingMarker, keys.NegativeTTL)
}

func (s *base) put(ctx context.Context, key string, value any, ttl time.Duration) {
	start := time.Now()
	if err := s.store.Set(ctx, key, value, ttl); err != nil {
		s.recordCache(s.putOp, observability.CacheError, start)
		s.logger.Warn("cache: write failed", zap.String("key", key), zap.Error(err))
		return
	}
	s.recordCache(s.putOp, observability.CacheOK, start)
}

func (s *base) invalidate(ctx context.Context, cacheKeys ...string) {
	start := time.Now()
	if err := s.store.Delete(ctx, cacheKeys...); err != nil {
		s.recordCache(s.invalidateOp, observability.CacheError, start)
		s.logger.Warn(s.invalidateWarning, zap.Strings("keys", cacheKeys), zap.Error(err))
		return
	}
	s.recordCache(s.invalidateOp, observability.CacheOK, start)
}

func within[T any](ctx context.Context, timeout time.Duration, fn func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctx)
}

// query runs a write-only repository call under the query timeout.
func (s *base) query(ctx context.Context, fn func(context.Context) error) error {
	_, err := within(ctx, s.queryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

// readThrough is the shared cache-aside skeleton: negative-marker check,
// cache-hit test, then the same checks again under the resource lock
// before falling through to fetch and save.
func readThrough[T any](
	ctx context.Context,
	b *base,
	resource string,
	missErr error,
	tryCache func(context.Context) (T, bool),
	fetch func(context.Context) (T, error),
	save func(context.Context, T),
	shouldMarkMissing func(error) bool,
) (T, error) {
	var zero T
	missKey := keys.MissKey(resource)
	if b.missing(ctx, missKey) {
		return zero, missErr
	}
	if value, ok := tryCache(ctx); ok {
		return value, nil
	}

	return lock.Execute(ctx, b.locker, keys.LockKey(resource), b.policy, b.logger, func(ctx context.Context) (T, error) {
		if b.missing(ctx, missKey) {
			return zero, missErr
		}
		if value, ok := tryCache(ctx); ok {
			return value, nil
		}

		value, err := within(ctx, b.queryTimeout, fetch)
		if err != nil {
			if shouldMarkMissing(err) {
				b.markMissing(ctx, resource)
			}
			return zero, err
		}
		save(ctx, value)
		return value, nil
	})
}
