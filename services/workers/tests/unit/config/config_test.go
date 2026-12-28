package config_test

import (
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
)

type mapSource map[string]string

func (m mapSource) Get(key string) (string, bool) {
	value, ok := m[key]
	return value, ok
}

func validSource() mapSource {
	return mapSource{
		"CONTENT_BASE_URL":      "http://localhost:8091",
		"CONTENT_API_KEY":       "content-api-key-0123456789",
		"AI_BASE_URL":           "http://localhost:8000",
		"AI_API_KEY":            "ai-api-key-0123456789abcde",
		"KAFKA_BROKERS":         "localhost:9092",
		"NEW_RELIC_LICENSE_KEY": "dummy-dev-license-key-16",
	}
}

func TestResolveDefaults(t *testing.T) {
	cfg, err := config.Resolve(validSource())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8096 || cfg.DrainTimeout != 5*time.Second {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.ContentBaseURL != "http://localhost:8091" || cfg.ContentAPIKey != "content-api-key-0123456789" ||
		cfg.AIBaseURL != "http://localhost:8000" || cfg.AIAPIKey != "ai-api-key-0123456789abcde" {
		t.Fatalf("unexpected upstream defaults: %+v", cfg)
	}
	if len(cfg.KafkaBrokers) != 1 || cfg.KafkaBrokers[0] != "localhost:9092" || cfg.KafkaAuth != "plain" ||
		cfg.KafkaDLQTopic != "posts-dlq" || cfg.KafkaGroupID != "workers" || cfg.KafkaUserInteractedGroupID != "workers-user-interacted" ||
		cfg.KafkaProcessTimeout != 120*time.Second || cfg.KafkaMaxAttempts != 3 || cfg.KafkaRetryBackoff != time.Second {
		t.Fatalf("unexpected kafka defaults: %+v", cfg)
	}
	if cfg.OTelName != "workers" || cfg.OTelSampleRatio != 1.0 {
		t.Fatalf("unexpected observability defaults: %+v", cfg)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("unset LOG_LEVEL = %q, want info default", cfg.LogLevel)
	}
}

func TestResolveOverrides(t *testing.T) {
	source := validSource()
	source["PORT"] = "9123"
	source["DRAIN_TIMEOUT"] = "9s"
	source["KAFKA_BROKERS"] = " b-1:9098, b-2:9098,, "
	source["KAFKA_AUTH"] = "IAM"
	source["KAFKA_DLQ_TOPIC"] = "custom-dlq"
	source["KAFKA_GROUP_ID"] = "custom-group"
	source["KAFKA_USER_INTERACTED_GROUP_ID"] = " custom-interacted-group "
	source["KAFKA_PROCESS_TIMEOUT"] = "9s"
	source["KAFKA_MAX_ATTEMPTS"] = "5"
	source["KAFKA_RETRY_BACKOFF"] = "2s"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9123 || cfg.DrainTimeout != 9*time.Second {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
	if len(cfg.KafkaBrokers) != 2 || cfg.KafkaBrokers[0] != "b-1:9098" || cfg.KafkaBrokers[1] != "b-2:9098" ||
		cfg.KafkaAuth != "iam" || cfg.KafkaDLQTopic != "custom-dlq" || cfg.KafkaGroupID != "custom-group" ||
		cfg.KafkaUserInteractedGroupID != "custom-interacted-group" ||
		cfg.KafkaProcessTimeout != 9*time.Second || cfg.KafkaMaxAttempts != 5 || cfg.KafkaRetryBackoff != 2*time.Second {
		t.Fatalf("kafka overrides not applied: %+v", cfg)
	}
}

func TestResolveRejects(t *testing.T) {
	cases := map[string]func(mapSource){
		"bad port":               func(s mapSource) { s["PORT"] = "99999" },
		"bad duration":           func(s mapSource) { s["DRAIN_TIMEOUT"] = "later" },
		"negative duration":      func(s mapSource) { s["DRAIN_TIMEOUT"] = "-1s" },
		"bad log level":          func(s mapSource) { s["LOG_LEVEL"] = "verbose" },
		"missing content url":    func(s mapSource) { s["CONTENT_BASE_URL"] = "" },
		"bad ai url scheme":      func(s mapSource) { s["AI_BASE_URL"] = "ftp://localhost:8000" },
		"short content key":      func(s mapSource) { s["CONTENT_API_KEY"] = "short" },
		"missing ai key":         func(s mapSource) { delete(s, "AI_API_KEY") },
		"missing brokers":        func(s mapSource) { s["KAFKA_BROKERS"] = "" },
		"blank brokers":          func(s mapSource) { s["KAFKA_BROKERS"] = " , ," },
		"bad kafka auth":         func(s mapSource) { s["KAFKA_AUTH"] = "oauth" },
		"zero kafka attempts":    func(s mapSource) { s["KAFKA_MAX_ATTEMPTS"] = "0" },
		"negative kafka timeout": func(s mapSource) { s["KAFKA_PROCESS_TIMEOUT"] = "-1s" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			source := validSource()
			mutate(source)
			if _, err := config.Resolve(source); err == nil {
				t.Fatal("Resolve succeeded, want error")
			}
		})
	}
}

func TestResolveObservabilityRequiresLicenseKey(t *testing.T) {
	source := validSource()
	source["OTEL_EXPORTER_OTLP_ENDPOINT"] = "https://otlp.example.com"
	source["NEW_RELIC_LICENSE_KEY"] = "short"
	if _, err := config.Resolve(source); err == nil {
		t.Fatal("a set endpoint with a short license key must fail")
	}
	source["NEW_RELIC_LICENSE_KEY"] = "dummy-dev-license-key-16"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OTelEndpoint == "" || cfg.NewRelicKey == "" {
		t.Fatalf("observability not resolved: %+v", cfg)
	}
}

func TestResolveLogLevel(t *testing.T) {
	for raw, want := range map[string]string{
		"debug": "debug", "DEBUG": "debug", " warn ": "warn", "error": "error", "": "info", "  ": "info",
	} {
		source := validSource()
		source["LOG_LEVEL"] = raw
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatalf("LOG_LEVEL=%q: %v", raw, err)
		}
		if cfg.LogLevel != want {
			t.Fatalf("LOG_LEVEL=%q resolved %q, want %q", raw, cfg.LogLevel, want)
		}
	}
}
