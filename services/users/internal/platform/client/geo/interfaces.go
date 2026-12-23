package geo

import (
	"context"
	"net/netip"
)

type Locator interface {
	Locate(ctx context.Context, ip netip.Addr) (Location, error)
}
