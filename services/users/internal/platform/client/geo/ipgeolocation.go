package geo

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	ipgeolocation "github.com/IPGeolocation/ip-geolocation-go-sdk/v2"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type IPGeolocation struct {
	client    *ipgeolocation.Client
	telemetry observability.Telemetry
}

func NewIPGeolocation(apiKey string, telemetry observability.Telemetry) (*IPGeolocation, error) {
	return NewIPGeolocationWithBaseURL(apiKey, "", telemetry)
}

// NewIPGeolocationWithBaseURL builds the client against an explicit API base
// URL; production wires the SDK default through NewIPGeolocation.
func NewIPGeolocationWithBaseURL(apiKey, baseURL string, telemetry observability.Telemetry) (*IPGeolocation, error) {
	client, err := ipgeolocation.NewClient(&ipgeolocation.Config{APIKey: apiKey, BaseURL: baseURL})
	if err != nil {
		return nil, fmt.Errorf("geo: create ipgeolocation client: %w", err)
	}
	return &IPGeolocation{client: client, telemetry: telemetry}, nil
}

func (l *IPGeolocation) Close() {
	l.client.Close()
}

func (l *IPGeolocation) Locate(ctx context.Context, ip netip.Addr) (location Location, err error) {
	if !Public(ip) {
		return Location{}, nil
	}
	start := time.Now()
	defer func() {
		if l.telemetry == nil {
			return
		}
		code := "ok"
		if err != nil {
			code = "error"
		}
		l.telemetry.RecordDownstream(observability.DownstreamIPGeolocation, "locate", code, time.Since(start))
	}()

	response, err := l.client.LookupIPGeolocation(ctx, &ipgeolocation.LookupRequest{
		IP:     ip.String(),
		Fields: []string{"location.country_code2", "location.city"},
	})
	if err != nil {
		return Location{}, fmt.Errorf("geo: lookup %s: %w", ip, err)
	}

	if response == nil || response.Data == nil || response.Data.Location == nil {
		return location, nil
	}
	if code := response.Data.Location.CountryCode2; code != nil {
		location.CountryCode = *code
	}
	if city := response.Data.Location.City; city != nil {
		location.City = *city
	}
	return location, nil
}
