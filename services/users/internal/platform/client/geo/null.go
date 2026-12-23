package geo

import (
	"context"
	"net/netip"
)

type Null struct{}

func (Null) Locate(context.Context, netip.Addr) (Location, error) {
	return Location{}, nil
}
