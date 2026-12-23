package decorator

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func Within[T any](ctx context.Context, timeout time.Duration, fn func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctx)
}

// TryGet reads and decodes one cache entry under operation telemetry. The
// entry counts as a hit only when found and accept approves the decoded
// value (envelope version, non-empty pointer, unexpired session). A store
// error is recorded and returned so callers that propagate read errors
// (session epoch) keep their behavior; callers that swallow them ignore it.
func TryGet[T any](ctx context.Context, b *Base, operation, key string, into *T, accept func(T) bool) (T, bool, error) {
	var zero T
	start := time.Now()
	found, err := b.Store.Get(ctx, key, into)
	if err != nil {
		b.recordCache(operation, observability.CacheError, start)
		b.Logger.Warn("cache: read failed", zap.String("key", key), zap.Error(err))
		return zero, false, err
	}
	if !found || (accept != nil && !accept(*into)) {
		b.recordCache(operation, observability.CacheMiss, start)
		return zero, false, nil
	}
	b.recordCache(operation, observability.CacheHit, start)
	return *into, true, nil
}

// ReadThrough is the shared cache-aside skeleton: negative-marker check,
// cache-hit test, then the same checks again under the resource lock
// before falling through to fetch and save.
func ReadThrough[T any](
	ctx context.Context,
	b *Base,
	resource string,
	missErr error,
	tryCache func(context.Context) (T, bool),
	fetch func(context.Context) (T, error),
	save func(context.Context, T),
	shouldMarkMissing func(error) bool,
) (T, error) {
	var zero T
	if b.Missing(ctx, resource) {
		return zero, missErr
	}
	if value, ok := tryCache(ctx); ok {
		return value, nil
	}

	return lock.Execute(ctx, b.Locker, keys.LockKey(resource), b.Policy, b.Logger, func(ctx context.Context) (T, error) {
		if b.Missing(ctx, resource) {
			return zero, missErr
		}
		if value, ok := tryCache(ctx); ok {
			return value, nil
		}

		value, err := Within(ctx, b.QueryTimeout, fetch)
		if err != nil {
			if shouldMarkMissing(err) {
				b.MarkMissing(ctx, resource)
			}
			return zero, err
		}
		save(ctx, value)
		return value, nil
	})
}
