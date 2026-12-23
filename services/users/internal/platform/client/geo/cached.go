package geo

import (
	"context"
	"net/netip"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type Cached struct {
	locator Locator
	ttl     time.Duration
	decorator.Base
}

func NewCached(locator Locator, cache store.Store, ttl time.Duration, telemetry observability.Telemetry, logger *zap.Logger) *Cached {
	return &Cached{
		locator: locator,
		ttl:     ttl,
		Base: decorator.New(
			decorator.Config{Store: cache, Telemetry: telemetry, Logger: logger},
			decorator.Operations{
				Get: observability.CacheOperationGeoGet,
				Put: observability.CacheOperationGeoPut,
			},
		),
	}
}

func (c *Cached) Locate(ctx context.Context, ip netip.Addr) (Location, error) {
	if !Public(ip) {
		return Location{}, nil
	}
	key := keys.DataKey(keys.GeoIPResource(ip.String()))

	var location Location
	if _, ok, _ := decorator.TryGet(ctx, &c.Base, c.Ops.Get, key, &location, nil); ok {
		return location, nil
	}

	location, err := c.locator.Locate(ctx, ip)
	if err != nil {
		return Location{}, err
	}
	c.Put(ctx, key, location, c.ttl)
	return location, nil
}
