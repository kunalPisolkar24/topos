package lock

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
)

func Execute[T any](
	ctx context.Context,
	locker Locker,
	key string,
	policy Policy,
	logger *zap.Logger,
	fn func(context.Context) (T, error),
) (T, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}

	token, err := locker.Acquire(ctx, key, policy.TTL)
	if err == nil {
		return runLocked(ctx, locker, key, token, logger, fn)
	}
	if !errors.Is(err, ErrLockHeld) {
		observability.FromContext(ctx, logger).Warn("cache: lock unavailable; running without lock", zap.String("key", key), zap.Error(err))
		return fn(ctx)
	}

	delay := policy.BaseDelay
	for attempt := 1; attempt < policy.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(jitter(delay, policy.MaxDelay)):
		}

		token, err := locker.Acquire(ctx, key, policy.TTL)
		if err == nil {
			return runLocked(ctx, locker, key, token, logger, fn)
		}
		if !errors.Is(err, ErrLockHeld) {
			observability.FromContext(ctx, logger).Warn("cache: lock unavailable; running without lock", zap.String("key", key), zap.Error(err))
			return fn(ctx)
		}
		delay = min(delay*2, policy.MaxDelay)
	}

	observability.FromContext(ctx, logger).Warn("cache: lock contended; running without lock", zap.String("key", key), zap.Int("attempts", policy.MaxAttempts))
	return fn(ctx)
}

func runLocked[T any](
	ctx context.Context,
	locker Locker,
	key, token string,
	logger *zap.Logger,
	fn func(context.Context) (T, error),
) (T, error) {
	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), releaseTimeout)
		defer cancel()
		if err := locker.Release(releaseCtx, key, token); err != nil {
			observability.FromContext(ctx, logger).Warn("cache: lock release failed", zap.String("key", key), zap.Error(err))
		}
	}()
	return fn(ctx)
}

func jitter(delay, limit time.Duration) time.Duration {
	if limit <= 0 {
		limit = delay
	}
	if delay <= 0 {
		return 0
	}
	bound := min(delay, limit)
	return time.Duration(rand.Int64N(int64(bound)))
}
