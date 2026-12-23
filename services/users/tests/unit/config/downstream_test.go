package config_test

import (
	"strings"
	"testing"
	"time"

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

func TestDownstreamsUnsetByDefault(t *testing.T) {
	cfg, err := config.Resolve(baseSource())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.ChatsURL != "" || cfg.InferenceURL != "" {
		t.Fatalf("expected empty downstream URLs, got chats=%q inference=%q", cfg.ChatsURL, cfg.InferenceURL)
	}
	if cfg.ChatsTimeout != 10*time.Second || cfg.InferenceTimeout != 60*time.Second {
		t.Fatalf("unexpected default timeouts: chats=%s inference=%s", cfg.ChatsTimeout, cfg.InferenceTimeout)
	}
}

func TestDownstreamPairing(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(mapSource)
		wantErr string
	}{
		{
			name: "chats url without key",
			mutate: func(m mapSource) {
				m["CHATS_URL"] = "http://localhost:8091"
			},
			wantErr: "CHATS_API_KEY is required",
		},
		{
			name: "chats key without url",
			mutate: func(m mapSource) {
				m["CHATS_API_KEY"] = "local-dev-chats-key-16c"
			},
			wantErr: "CHATS_API_KEY is set without CHATS_URL",
		},
		{
			name: "short inference key",
			mutate: func(m mapSource) {
				m["INFERENCE_URL"] = "http://localhost:50051"
				m["INFERENCE_API_KEY"] = "short"
			},
			wantErr: "INFERENCE_API_KEY must be at least 16 characters",
		},
		{
			name: "unsupported scheme",
			mutate: func(m mapSource) {
				m["CHATS_URL"] = "ftp://localhost:8091"
				m["CHATS_API_KEY"] = "local-dev-chats-key-16c"
			},
			wantErr: "must be an http:// or https:// URL",
		},
		{
			name: "url without host",
			mutate: func(m mapSource) {
				m["INFERENCE_URL"] = "http:///50051"
				m["INFERENCE_API_KEY"] = "local-dev-inference-key16c"
			},
			wantErr: "must be an http:// or https:// URL",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := baseSource()
			tc.mutate(source)
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Resolve error = %v, want substring %q", err, tc.wantErr)
			}
		})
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

func TestDownstreamsResolved(t *testing.T) {
	source := baseSource()
	source["CHATS_URL"] = "http://chats:8091"
	source["CHATS_API_KEY"] = "local-dev-chats-key-16c"
	source["CHATS_TIMEOUT"] = "3s"
	source["INFERENCE_URL"] = "https://inference:50051"
	source["INFERENCE_API_KEY"] = "local-dev-inference-key16c"
	source["INFERENCE_TIMEOUT"] = "90s"

	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.ChatsURL != "http://chats:8091" || cfg.ChatsAPIKey != "local-dev-chats-key-16c" || cfg.ChatsTimeout != 3*time.Second {
		t.Fatalf("unexpected chats config: %+v", cfg)
	}
	if cfg.InferenceURL != "https://inference:50051" || cfg.InferenceAPIKey != "local-dev-inference-key16c" || cfg.InferenceTimeout != 90*time.Second {
		t.Fatalf("unexpected inference config: %+v", cfg)
	}
}
