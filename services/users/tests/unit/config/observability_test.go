package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
)

func TestObservabilityUnsetByDefault(t *testing.T) {
	cfg, err := config.Resolve(baseSource())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.OTelEndpoint != "" || cfg.NewRelicKey != "" {
		t.Fatalf("expected telemetry disabled, got endpoint=%q key-set=%v", cfg.OTelEndpoint, cfg.NewRelicKey != "")
	}
}

func TestObservabilityGate(t *testing.T) {
	t.Run("endpoint without license fails", func(t *testing.T) {
		source := baseSource()
		source["OTEL_EXPORTER_OTLP_ENDPOINT"] = "https://otlp.eu01.nr-data.net"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "NEW_RELIC_LICENSE_KEY") {
			t.Fatalf("Resolve error = %v, want NEW_RELIC_LICENSE_KEY error", err)
		}
	})

	t.Run("endpoint with short license fails", func(t *testing.T) {
		source := baseSource()
		source["OTEL_EXPORTER_OTLP_ENDPOINT"] = "https://otlp.eu01.nr-data.net"
		source["NEW_RELIC_LICENSE_KEY"] = "short"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "NEW_RELIC_LICENSE_KEY") {
			t.Fatalf("Resolve error = %v, want NEW_RELIC_LICENSE_KEY error", err)
		}
	})

	t.Run("endpoint with license resolves", func(t *testing.T) {
		source := baseSource()
		source["OTEL_EXPORTER_OTLP_ENDPOINT"] = "https://otlp.eu01.nr-data.net"
		source["NEW_RELIC_LICENSE_KEY"] = "local-dev-newrelic-license-key"
		source["OTEL_SERVICE_NAME"] = "users"
		source["OTEL_SERVICE_VERSION"] = "abc123"
		source["OTEL_TRACE_SAMPLE_RATIO"] = "0.5"

		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.OTelEndpoint == "" || cfg.NewRelicKey == "" || cfg.OTelName != "users" || cfg.OTelVersion != "abc123" || cfg.OTelSampleRatio != 0.5 {
			t.Fatalf("unexpected observability config: %+v", cfg)
		}
	})

	for level, want := range map[string]string{
		"debug":  "debug",
		"INFO":   "info",
		" Warn ": "warn",
		"error":  "error",
	} {
		t.Run("LOG_LEVEL "+level+" resolves normalized", func(t *testing.T) {
			source := baseSource()
			source["LOG_LEVEL"] = level
			cfg, err := config.Resolve(source)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.LogLevel != want {
				t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, want)
			}
		})
	}

	t.Run("a missing or blank LOG_LEVEL drops to the default", func(t *testing.T) {
		for _, plane := range []map[string]string{{}, {"LOG_LEVEL": "   "}} {
			source := baseSource()
			for key, value := range plane {
				source[key] = value
			}
			cfg, err := config.Resolve(source)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.LogLevel != "info" {
				t.Errorf("LogLevel = %q, want the info default", cfg.LogLevel)
			}
		}
	})

	for _, bad := range []string{"verbose", "warning", "0", "inf"} {
		t.Run("LOG_LEVEL "+bad+" fails loud naming the var", func(t *testing.T) {
			source := baseSource()
			source["LOG_LEVEL"] = bad
			_, err := config.Resolve(source)
			if err == nil || !strings.Contains(err.Error(), "LOG_LEVEL must be one of debug, info, warn, error") {
				t.Errorf("err = %v, want the log-level failure", err)
			}
		})
	}

	t.Run("invalid port fails", func(t *testing.T) {
		source := baseSource()
		source["PORT"] = "not-a-port"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "PORT") {
			t.Fatalf("Resolve error = %v, want PORT error", err)
		}
	})

	t.Run("session lifetime below TTL fails", func(t *testing.T) {
		source := baseSource()
		source["SESSION_TTL"] = "100h"
		source["SESSION_MAX_LIFETIME"] = "1h"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "SESSION_MAX_LIFETIME") {
			t.Fatalf("Resolve error = %v, want SESSION_MAX_LIFETIME error", err)
		}
	})

	t.Run("lock TTL within query timeout fails", func(t *testing.T) {
		source := baseSource()
		source["LOCK_TTL"] = "1s"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "LOCK_TTL") {
			t.Fatalf("Resolve error = %v, want LOCK_TTL error", err)
		}
	})

	t.Run("malformed database URL fails", func(t *testing.T) {
		source := baseSource()
		source["DATABASE_URL"] = "http://localhost/db"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
			t.Fatalf("Resolve error = %v, want DATABASE_URL error", err)
		}
	})

	t.Run("malformed duration fails naming the var", func(t *testing.T) {
		source := baseSource()
		source["QUERY_TIMEOUT"] = "soon"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "QUERY_TIMEOUT") {
			t.Fatalf("Resolve error = %v, want QUERY_TIMEOUT error", err)
		}
	})

	t.Run("downstream URL without key fails", func(t *testing.T) {
		source := baseSource()
		source["INFERENCE_URL"] = "http://localhost:50051"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "INFERENCE_API_KEY") {
			t.Fatalf("Resolve error = %v, want INFERENCE_API_KEY error", err)
		}
	})

	t.Run("short paddle key fails", func(t *testing.T) {
		source := baseSource()
		source["PADDLE_API_KEY"] = "short"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "PADDLE_API_KEY") {
			t.Fatalf("Resolve error = %v, want PADDLE_API_KEY error", err)
		}
	})

	t.Run("unknown paddle environment fails", func(t *testing.T) {
		source := baseSource()
		source["PADDLE_ENVIRONMENT"] = "moon"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "PADDLE_ENVIRONMENT") {
			t.Fatalf("Resolve error = %v, want PADDLE_ENVIRONMENT error", err)
		}
	})

	t.Run("production paddle environment resolves", func(t *testing.T) {
		source := baseSource()
		source["PADDLE_ENVIRONMENT"] = "production"
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.PaddleEnvironment != "production" {
			t.Fatalf("PaddleEnvironment = %q, want production", cfg.PaddleEnvironment)
		}
	})

	t.Run("valid drain timeout applies", func(t *testing.T) {
		source := baseSource()
		source["DRAIN_TIMEOUT"] = "9s"
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.DrainTimeout != 9*time.Second {
			t.Fatalf("DrainTimeout = %v, want 9s", cfg.DrainTimeout)
		}
	})

	t.Run("malformed lock TTL fails", func(t *testing.T) {
		source := baseSource()
		source["LOCK_TTL"] = "soon"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "LOCK_TTL") {
			t.Fatalf("Resolve error = %v, want LOCK_TTL error", err)
		}
	})

	t.Run("blank rate limit falls back to default", func(t *testing.T) {
		source := baseSource()
		source["RATE_LIMIT_READ_MAX"] = "   "
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.RateLimitReadMax != 120 {
			t.Fatalf("RateLimitReadMax = %d, want default 120", cfg.RateLimitReadMax)
		}
	})

	t.Run("short API key fails", func(t *testing.T) {
		source := baseSource()
		source["API_KEY"] = "short"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "API_KEY") {
			t.Fatalf("Resolve error = %v, want API_KEY error", err)
		}
	})

	t.Run("malformed inference timeout fails", func(t *testing.T) {
		source := baseSource()
		source["INFERENCE_TIMEOUT"] = "soon"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "INFERENCE_TIMEOUT") {
			t.Fatalf("Resolve error = %v, want INFERENCE_TIMEOUT error", err)
		}
	})

	t.Run("valid paddle key applies", func(t *testing.T) {
		source := baseSource()
		source["PADDLE_API_KEY"] = "local-dev-paddle-key-16c"
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.PaddleAPIKey != "local-dev-paddle-key-16c" {
			t.Fatalf("PaddleAPIKey = %q, want configured key", cfg.PaddleAPIKey)
		}
	})

	t.Run("malformed paddle timeout fails", func(t *testing.T) {
		source := baseSource()
		source["PADDLE_TIMEOUT"] = "soon"
		if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "PADDLE_TIMEOUT") {
			t.Fatalf("Resolve error = %v, want PADDLE_TIMEOUT error", err)
		}
	})

	for _, raw := range []string{"0", "1.5", "NaN", "abc"} {
		t.Run("invalid sample ratio "+raw, func(t *testing.T) {
			source := baseSource()
			source["OTEL_TRACE_SAMPLE_RATIO"] = raw
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "OTEL_TRACE_SAMPLE_RATIO") {
				t.Fatalf("Resolve error = %v, want OTEL_TRACE_SAMPLE_RATIO error", err)
			}
		})
	}
}
