package config_test

import (
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
)

func TestResolveFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(mapSource)
		want   string
	}{
		{"missing database url", func(m mapSource) { delete(m, "DATABASE_URL") }, "DATABASE_URL is required"},
		{"bad database url", func(m mapSource) { m["DATABASE_URL"] = "mysql://localhost/db" }, "must be a postgres://"},
		{"missing redis", func(m mapSource) { delete(m, "REDIS_ENDPOINT") }, "REDIS_ENDPOINT is required"},
		{"bad redis endpoint", func(m mapSource) { m["REDIS_ENDPOINT"] = "http://localhost:6379" }, "must be a redis://"},
		{"short api key", func(m mapSource) { m["API_KEY"] = "short" }, "API_KEY must be at least"},
		{"missing google client", func(m mapSource) { delete(m, "GOOGLE_CLIENT_ID") }, "GOOGLE_CLIENT_ID is required"},
		{"bad session ttl", func(m mapSource) { m["SESSION_TTL"] = "soon" }, "SESSION_TTL"},
		{"session max lifetime below ttl", func(m mapSource) { m["SESSION_TTL"] = "400h" }, "SESSION_MAX_LIFETIME"},
		{"lock ttl too close to query timeout", func(m mapSource) { m["LOCK_TTL"] = "3500ms" }, "LOCK_TTL must exceed QUERY_TIMEOUT"},
		{"zero rate limit", func(m mapSource) { m["RATE_LIMIT_READ_MAX"] = "0" }, "RATE_LIMIT_READ_MAX"},
		{"non-numeric rate limit", func(m mapSource) { m["RATE_LIMIT_WRITE_MAX"] = "many" }, "RATE_LIMIT_WRITE_MAX"},
		{"geo flag not boolean", func(m mapSource) { m["GEO_TRACKING_ENABLED"] = "yes-please" }, "GEO_TRACKING_ENABLED must be a boolean"},
		{"geo enabled without key", func(m mapSource) { m["GEO_TRACKING_ENABLED"] = "true"; delete(m, "IPGEOLOCATION_API_KEY") }, "IPGEOLOCATION_API_KEY is required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := baseSource()
			tc.mutate(source)
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Resolve error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestResolveGeoEnabled(t *testing.T) {
	source := baseSource()
	source["GEO_TRACKING_ENABLED"] = "true"
	source["IPGEOLOCATION_API_KEY"] = "geo-key-0123456789"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !cfg.GeoTrackingEnabled || cfg.IPGeolocationAPIKey != "geo-key-0123456789" {
		t.Fatalf("geo cfg = %+v", cfg)
	}
}

func TestResolveRateLimitsAndBadDurations(t *testing.T) {
	source := baseSource()
	source["RATE_LIMIT_READ_MAX"] = "300"
	source["RATE_LIMIT_WRITE_MAX"] = "5"
	source["DRAIN_TIMEOUT"] = "not-a-duration"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.RateLimitReadMax != 300 || cfg.RateLimitWriteMax != 5 {
		t.Fatalf("rate limits = %d/%d, want 300/5", cfg.RateLimitReadMax, cfg.RateLimitWriteMax)
	}
	if cfg.DrainTimeout != 5*1000000000 {
		t.Fatalf("DrainTimeout = %v, want safe default fallback", cfg.DrainTimeout)
	}
}

func TestResolveMoreBranches(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(mapSource)
		want   string
	}{
		{"port not numeric", func(m mapSource) { m["PORT"] = "abc" }, "PORT must be an integer"},
		{"port zero", func(m mapSource) { m["PORT"] = "0" }, "PORT must be an integer"},
		{"port too large", func(m mapSource) { m["PORT"] = "99999" }, "PORT must be an integer"},
		{"blank google client", func(m mapSource) { m["GOOGLE_CLIENT_ID"] = "   " }, "GOOGLE_CLIENT_ID is required"},
		{"bad session max lifetime", func(m mapSource) { m["SESSION_MAX_LIFETIME"] = "later" }, "SESSION_MAX_LIFETIME"},
		{"bad query timeout", func(m mapSource) { m["QUERY_TIMEOUT"] = "soon" }, "QUERY_TIMEOUT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := baseSource()
			tc.mutate(source)
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Resolve error = %v, want substring %q", err, tc.want)
			}
		})
	}

	source := baseSource()
	source["DATABASE_URL"] = "  postgresql://users:local-dev-password-16-chars@localhost:5432/users_db?sslmode=disable  "
	source["REDIS_ENDPOINT"] = "rediss://cache.example.com:6379"
	source["SESSION_TTL"] = "30m"
	source["SESSION_MAX_LIFETIME"] = "48h"
	source["QUERY_TIMEOUT"] = "2s"
	source["LOCK_TTL"] = "10s"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve valid variants: %v", err)
	}
	if cfg.SessionTTL != 30*60*1000000000 || cfg.SessionMaxLifetime != 48*60*60*1000000000 || cfg.QueryTimeout != 2*1000000000 {
		t.Fatalf("ttls = %v/%v/%v, want 30m/48h/2s", cfg.SessionTTL, cfg.SessionMaxLifetime, cfg.QueryTimeout)
	}
}

func TestResolveTrimAndBoundaries(t *testing.T) {
	source := baseSource()
	source["API_KEY"] = "  local-dev-api-key-16-chars  "
	source["PORT"] = "65535"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve trimmed/boundary: %v", err)
	}
	if cfg.APIKey != "local-dev-api-key-16-chars" || cfg.Port != 65535 {
		t.Fatalf("cfg port/key = %d/%q", cfg.Port, cfg.APIKey)
	}

	source = baseSource()
	source["INFERENCE_URL"] = "http://localhost:50051"
	if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "INFERENCE_API_KEY is required") {
		t.Fatalf("inference url without key error = %v, want INFERENCE_API_KEY required", err)
	}

	source = baseSource()
	source["INFERENCE_API_KEY"] = "local-dev-inference-key16c"
	if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "INFERENCE_API_KEY is set without INFERENCE_URL") {
		t.Fatalf("inference key without url error = %v, want pairing error", err)
	}
}
