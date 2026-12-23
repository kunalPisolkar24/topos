package config_test

import (
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
)

type mapSource map[string]string

func (m mapSource) Get(key string) (string, bool) {
	value, ok := m[key]
	return value, ok
}

func baseSource() mapSource {
	return mapSource{
		"DATABASE_URL":     "postgresql://users:local-dev-password-16-chars@localhost:5432/users_db?sslmode=disable",
		"REDIS_ENDPOINT":   "redis://localhost:6379",
		"API_KEY":          "local-dev-api-key-16-chars",
		"GOOGLE_CLIENT_ID": "local-dev-google-client-id",
	}
}

func TestUsageDailyLimit(t *testing.T) {
	t.Run("default is 100", func(t *testing.T) {
		cfg, err := config.Resolve(baseSource())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.UsageDailyLimit != 100 {
			t.Fatalf("UsageDailyLimit = %d, want 100", cfg.UsageDailyLimit)
		}
	})

	t.Run("zero means unlimited", func(t *testing.T) {
		source := baseSource()
		source["USAGE_DAILY_LIMIT"] = "0"
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.UsageDailyLimit != 0 {
			t.Fatalf("UsageDailyLimit = %d, want 0", cfg.UsageDailyLimit)
		}
	})

	t.Run("explicit value", func(t *testing.T) {
		source := baseSource()
		source["USAGE_DAILY_LIMIT"] = "25"
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if cfg.UsageDailyLimit != 25 {
			t.Fatalf("UsageDailyLimit = %d, want 25", cfg.UsageDailyLimit)
		}
	})

	for _, raw := range []string{"-1", "abc"} {
		t.Run("invalid "+raw, func(t *testing.T) {
			source := baseSource()
			source["USAGE_DAILY_LIMIT"] = raw
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), "USAGE_DAILY_LIMIT") {
				t.Fatalf("Resolve error = %v, want USAGE_DAILY_LIMIT error", err)
			}
		})
	}
}
