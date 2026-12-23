package decorator

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

// Base holds the cache plumbing shared by the decorators; the operation
// names differ per resource domain and are set at construction.
type Base struct {
	Config
	Ops Operations
}

func New(config Config, ops Operations) Base {
	if config.Logger == nil {
		config.Logger = zap.NewNop()
	}
	return Base{Config: config, Ops: ops}
}

func (b *Base) recordCache(operation string, result observability.CacheResult, start time.Time) {
	if operation == "" || b.Telemetry == nil {
		return
	}
	b.Telemetry.RecordCacheOp(operation, result, time.Since(start))
}

func (b *Base) Write(ctx context.Context, resource string, fn func(context.Context) error) error {
	_, err := lock.Execute(ctx, b.Locker, keys.LockKey(resource), b.Policy, b.Logger, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

// Missing reports whether the negative marker for resource is present. A
// store error is recorded and treated as not marked, so the caller falls
// through to the repository.
func (b *Base) Missing(ctx context.Context, resource string) bool {
	var marker string
	_, ok, _ := TryGet(ctx, b, b.Ops.Negative, keys.MissKey(resource), &marker, func(value string) bool {
		return value == missingMarker
	})
	return ok
}

func (b *Base) MarkMissing(ctx context.Context, resource string) {
	b.Put(ctx, keys.MissKey(resource), missingMarker, keys.NegativeTTL)
}

func (b *Base) Put(ctx context.Context, key string, value any, ttl time.Duration) {
	start := time.Now()
	if err := b.Store.Set(ctx, key, value, ttl); err != nil {
		b.recordCache(b.Ops.Put, observability.CacheError, start)
		b.Logger.Warn("cache: write failed", zap.String("key", key), zap.Error(err))
		return
	}
	b.recordCache(b.Ops.Put, observability.CacheOK, start)
}

func (b *Base) InvalidateKeys(ctx context.Context, cacheKeys ...string) {
	start := time.Now()
	if err := b.Store.Delete(ctx, cacheKeys...); err != nil {
		b.recordCache(b.Ops.Invalidate, observability.CacheError, start)
		b.Logger.Warn(b.Ops.InvalidateWarning, zap.Strings("keys", cacheKeys), zap.Error(err))
		return
	}
	b.recordCache(b.Ops.Invalidate, observability.CacheOK, start)
}

// Query runs a write-only repository call under the query timeout.
func (b *Base) Query(ctx context.Context, fn func(context.Context) error) error {
	_, err := Within(ctx, b.QueryTimeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}
