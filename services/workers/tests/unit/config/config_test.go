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
		"USERS_BASE_URL":        "http://localhost:8090",
		"USERS_API_KEY":         "local-dev-api-key-16-chars",
		"PAYMENTS_QUEUE_URL":    "http://localhost:9324/000000000000/payment_events.fifo",
		"PAYMENTS_QUEUE_ARN":    "arn:aws:sqs:ap-southeast-2:000000000000:payment_events.fifo",
		"NEW_RELIC_LICENSE_KEY": "dummy-dev-license-key-16",
	}
}

func TestResolveDefaults(t *testing.T) {
	cfg, err := config.Resolve(validSource())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8096 || cfg.DrainTimeout != 5*time.Second || cfg.PollWait != 20*time.Second ||
		cfg.PollBatchSize != 10 || cfg.IngestTimeout != 30*time.Second {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.OTelName != "workers" || cfg.OTelSampleRatio != 1.0 {
		t.Fatalf("unexpected observability defaults: %+v", cfg)
	}
	if cfg.UsersBaseURL != "http://localhost:8090" || cfg.SQSEndpoint != "" {
		t.Fatalf("unexpected resolved values: %+v", cfg)
	}
	if cfg.PaddleEnvironment != "sandbox" {
		t.Fatalf("unset PADDLE_ENVIRONMENT = %q, want sandbox default", cfg.PaddleEnvironment)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("unset LOG_LEVEL = %q, want info default", cfg.LogLevel)
	}
}

func TestResolveOverrides(t *testing.T) {
	source := validSource()
	source["PORT"] = "9123"
	source["POLL_WAIT"] = "5s"
	source["POLL_BATCH_SIZE"] = "3"
	source["INGEST_TIMEOUT"] = "12s"
	source["AWS_ENDPOINT_URL_SQS"] = "http://localhost:9324/"
	source["PADDLE_ENVIRONMENT"] = "production"
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9123 || cfg.PollWait != 5*time.Second || cfg.PollBatchSize != 3 || cfg.IngestTimeout != 12*time.Second {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
	if cfg.SQSEndpoint != "http://localhost:9324" {
		t.Fatalf("endpoint = %q, want trimmed slog", cfg.SQSEndpoint)
	}
	if cfg.PaddleEnvironment != "production" {
		t.Fatalf("PADDLE_ENVIRONMENT = %q, want production", cfg.PaddleEnvironment)
	}
}

func TestResolveRejects(t *testing.T) {
	cases := map[string]func(mapSource){
		"missing users url":      func(s mapSource) { s["USERS_BASE_URL"] = "" },
		"bad users url":          func(s mapSource) { s["USERS_BASE_URL"] = "localhost" },
		"missing api key":        func(s mapSource) { s["USERS_API_KEY"] = "" },
		"short api key":          func(s mapSource) { s["USERS_API_KEY"] = "short" },
		"missing queue url":      func(s mapSource) { s["PAYMENTS_QUEUE_URL"] = "" },
		"bad queue url":          func(s mapSource) { s["PAYMENTS_QUEUE_URL"] = "nope" },
		"bad port":               func(s mapSource) { s["PORT"] = "99999" },
		"bad duration":           func(s mapSource) { s["POLL_WAIT"] = "later" },
		"negative duration":      func(s mapSource) { s["INGEST_TIMEOUT"] = "-1s" },
		"poll wait over ceiling": func(s mapSource) { s["POLL_WAIT"] = "21s" },
		"bad sqs endpoint":       func(s mapSource) { s["AWS_ENDPOINT_URL_SQS"] = "nope" },
		"bad paddle environment": func(s mapSource) { s["PADDLE_ENVIRONMENT"] = "staging" },
		"bad log level":          func(s mapSource) { s["LOG_LEVEL"] = "verbose" },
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

func TestResolvePollBatchFallback(t *testing.T) {
	for _, raw := range []string{"0", "11", "many"} {
		source := validSource()
		source["POLL_BATCH_SIZE"] = raw
		cfg, err := config.Resolve(source)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.PollBatchSize != 10 {
			t.Fatalf("POLL_BATCH_SIZE=%q resolved %d, want fallback 10", raw, cfg.PollBatchSize)
		}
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

func TestResolvePaddleEnvironmentBlankKeepsDefault(t *testing.T) {
	source := validSource()
	source["PADDLE_ENVIRONMENT"] = "  "
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaddleEnvironment != "sandbox" {
		t.Fatalf("blank PADDLE_ENVIRONMENT = %q, want sandbox default", cfg.PaddleEnvironment)
	}
}
