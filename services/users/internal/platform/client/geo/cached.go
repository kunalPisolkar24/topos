package geo

import (
	"context"
	"net/netip"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type Cached struct {
	locator   Locator
	store     store.Store
	ttl       time.Duration
	telemetry observability.Telemetry
	logger    *zap.Logger
}

func NewCached(locator Locator, cache store.Store, ttl time.Duration, telemetry observability.Telemetry, logger *zap.Logger) *Cached {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Cached{locator: locator, store: cache, ttl: ttl, telemetry: telemetry, logger: logger}
}

func (c *Cached) recordCache(operation string, result observability.CacheResult, start time.Time) {
	if c.telemetry != nil {
		c.telemetry.RecordCacheOp(operation, result, time.Since(start))
	}
}

func (c *Cached) Locate(ctx context.Context, ip netip.Addr) (Location, error) {
	if !Public(ip) {
		return Location{}, nil
	}
	key := keys.DataKey(keys.GeoIPResource(ip.String()))

	var location Location
	getStart := time.Now()
	found, err := c.store.Get(ctx, key, &location)
	switch {
	case err != nil:
		c.recordCache(observability.CacheOperationGeoGet, observability.CacheError, getStart)
		observability.FromContext(ctx, c.logger).Warn("geo: cache read failed", zap.Error(err))
	case found:
		c.recordCache(observability.CacheOperationGeoGet, observability.CacheHit, getStart)
		return location, nil
	default:
		c.recordCache(observability.CacheOperationGeoGet, observability.CacheMiss, getStart)
	}

	location, err = c.locator.Locate(ctx, ip)
	if err != nil {
		return Location{}, err
	}
	setStart := time.Now()
	if err := c.store.Set(ctx, key, location, c.ttl); err != nil {
		c.recordCache(observability.CacheOperationGeoPut, observability.CacheError, setStart)
		observability.FromContext(ctx, c.logger).Warn("geo: cache write failed", zap.Error(err))
	} else {
		c.recordCache(observability.CacheOperationGeoPut, observability.CacheOK, setStart)
	}
	return location, nil
}
