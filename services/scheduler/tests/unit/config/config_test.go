package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
)

type source map[string]string

func (s source) Get(key string) (string, bool) {
	value, ok := s[key]
	return value, ok
}

func valid() source {
	return source{
		"USERS_BASE_URL": "http://localhost:8090/",
		"USERS_API_KEY":  "local-dev-api-key-16-chars",
	}
}

func TestResolveDefaults(t *testing.T) {
	cfg, err := config.Resolve(valid())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8095 || cfg.DrainTimeout != 5*time.Second {
		t.Fatalf("unexpected server defaults: %+v", cfg)
	}
	if cfg.JobTimeout != 30*time.Second || cfg.PaymentBatchTimeout != 90*time.Second {
		t.Fatalf("unexpected timeout defaults: %+v", cfg)
	}
	if cfg.PaymentBatchTimeout >= cfg.PaymentBatchLease {
		t.Fatal("batch timeout must stay below lease")
	}
	if cfg.UsersBaseURL != "http://localhost:8090" {
		t.Fatalf("trailing slash not trimmed: %q", cfg.UsersBaseURL)
	}
	if cfg.PaymentEventsOlderThan != 168*time.Hour || cfg.PaymentBatchLimit != 100 {
		t.Fatalf("unexpected job defaults: %+v", cfg)
	}
	if cfg.OTelName != "scheduler" || cfg.OTelSampleRatio != 1.0 {
		t.Fatalf("unexpected telemetry defaults: %+v", cfg)
	}
	if cfg.PaymentBatchSpec != "" {
		t.Fatal("unset specs must not be scheduled")
	}
	if cfg.PaddleEnvironment != "sandbox" {
		t.Fatalf("unset PADDLE_ENVIRONMENT = %q, want sandbox default", cfg.PaddleEnvironment)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("unset LOG_LEVEL = %q, want info default", cfg.LogLevel)
	}
}

func TestResolveLogLevel(t *testing.T) {
	for raw, want := range map[string]string{
		"debug": "debug", "DEBUG": "debug", " warn ": "warn", "error": "error", "": "info", "  ": "info",
	} {
		input := valid()
		input["LOG_LEVEL"] = raw
		cfg, err := config.Resolve(input)
		if err != nil {
			t.Fatalf("LOG_LEVEL=%q: %v", raw, err)
		}
		if cfg.LogLevel != want {
			t.Fatalf("LOG_LEVEL=%q resolved %q, want %q", raw, cfg.LogLevel, want)
		}
	}
}

func TestResolveRejectsBadMandatoryValues(t *testing.T) {
	cases := map[string]source{
		"missing url":       {"USERS_API_KEY": "local-dev-api-key-16-chars"},
		"bad scheme":        {"USERS_BASE_URL": "ftp://localhost", "USERS_API_KEY": "local-dev-api-key-16-chars"},
		"missing host":      {"USERS_BASE_URL": "http://", "USERS_API_KEY": "local-dev-api-key-16-chars"},
		"missing api key":   {"USERS_BASE_URL": "http://localhost:8090"},
		"short api key":     {"USERS_BASE_URL": "http://localhost:8090", "USERS_API_KEY": "short"},
		"bad port":          validWith("PORT", "not-a-port"),
		"port out of range": validWith("PORT", "70000"),
		"bad duration":      validWith("JOB_TIMEOUT", "later"),
		"negative duration": validWith("PAYMENT_BATCH_LEASE", "-1s"),
		"timeout over lease": func() source {
			s := valid()
			s["PAYMENT_BATCH_TIMEOUT"] = "2m"
			s["PAYMENT_BATCH_LEASE"] = "1m"
			return s
		}(),
		"otlp without license":   validWith("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318"),
		"bad sample ratio":       validWith("OTEL_TRACE_SAMPLE_RATIO", "NaN"),
		"bad paddle environment": validWith("PADDLE_ENVIRONMENT", "staging"),
		"bad log level":          validWith("LOG_LEVEL", "verbose"),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := config.Resolve(input); err == nil {
				t.Fatal("expected a config error")
			}
		})
	}
}

func TestResolveDoesNotEchoSecrets(t *testing.T) {
	input := valid()
	input["USERS_API_KEY"] = "super-secret-value"
	input["PORT"] = "bad"
	_, err := config.Resolve(input)
	if err == nil || strings.Contains(err.Error(), "super-secret-value") {
		t.Fatalf("error must not echo the credential: %v", err)
	}
}

func TestResolveCustomValues(t *testing.T) {
	input := valid()
	input["PORT"] = "9095"
	input["DRAIN_TIMEOUT"] = "7s"
	input["JOB_TIMEOUT"] = "12s"
	input["PAYMENT_BATCH_TIMEOUT"] = "45s"
	input["PAYMENT_BATCH_LEASE"] = "90s"
	input["PAYMENT_EVENTS_OLDER_THAN"] = "24h"
	input["SESSION_CLEANUP_BATCH_LIMIT"] = "2500"
	input["PAYMENT_SWEEP_BATCH_LIMIT"] = "0"
	input["PAYMENT_EVENTS_CLEANUP_BATCH_LIMIT"] = "99999"
	input["PAYMENT_BATCH_LIMIT"] = "40"
	input["SESSION_CLEANUP_SPEC"] = " 0 * * * * "
	input["PAYMENT_SWEEP_SPEC"] = "*/15 * * * *"
	input["PAYMENT_EVENTS_CLEANUP_SPEC"] = "0 3 * * *"
	input["PAYMENT_BATCH_SPEC"] = "@every 1m"
	input["OTEL_EXPORTER_OTLP_ENDPOINT"] = "http://localhost:4318"
	input["NEW_RELIC_LICENSE_KEY"] = "license-key-16-chars"
	input["OTEL_SERVICE_NAME"] = "custom"
	input["OTEL_SERVICE_VERSION"] = "v2"
	input["OTEL_TRACE_SAMPLE_RATIO"] = "0.25"
	input["PADDLE_ENVIRONMENT"] = "production"

	cfg, err := config.Resolve(input)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9095 || cfg.DrainTimeout != 7*time.Second || cfg.JobTimeout != 12*time.Second {
		t.Fatalf("unexpected server values: %+v", cfg)
	}
	if cfg.PaymentBatchTimeout != 45*time.Second || cfg.PaymentBatchLease != 90*time.Second {
		t.Fatalf("unexpected batch values: %+v", cfg)
	}
	if cfg.PaymentEventsOlderThan != 24*time.Hour {
		t.Fatalf("unexpected retention: %v", cfg.PaymentEventsOlderThan)
	}
	if cfg.SessionCleanupBatchLimit != 2500 || cfg.PaymentSweepBatchLimit != 1000 ||
		cfg.PaymentEventsCleanupLimit != 1000 || cfg.PaymentBatchLimit != 40 {
		t.Fatalf("unexpected batch limits: %+v", cfg)
	}
	if cfg.SessionCleanupSpec != "0 * * * *" || cfg.PaymentBatchSpec != "@every 1m" {
		t.Fatalf("unexpected specs: %+v", cfg)
	}
	if cfg.OTelEndpoint != "http://localhost:4318" || cfg.NewRelicKey != "license-key-16-chars" ||
		cfg.OTelName != "custom" || cfg.OTelVersion != "v2" || cfg.OTelSampleRatio != 0.25 {
		t.Fatalf("unexpected telemetry values: %+v", cfg)
	}
	if cfg.PaddleEnvironment != "production" {
		t.Fatalf("PADDLE_ENVIRONMENT = %q, want production", cfg.PaddleEnvironment)
	}
}

func TestResolveOptionalBranches(t *testing.T) {
	input := valid()
	input["DRAIN_TIMEOUT"] = "not-a-duration"
	input["PAYMENT_BATCH_TIMEOUT"] = "not-a-duration"
	input["PAYMENT_EVENTS_OLDER_THAN"] = "not-a-duration"
	input["PAYMENT_BATCH_LEASE"] = "not-a-duration"
	input["PAYMENT_BATCH_LIMIT"] = "not-a-number"
	input["OTEL_SERVICE_NAME"] = "   "
	input["OTEL_SERVICE_VERSION"] = "   "
	input["SESSION_CLEANUP_SPEC"] = "   "
	for _, key := range []string{"PAYMENT_SWEEP_SPEC", "PAYMENT_EVENTS_CLEANUP_SPEC", "PAYMENT_BATCH_SPEC"} {
		input[key] = "  "
	}
	if _, err := config.Resolve(input); err == nil {
		t.Fatal("a malformed duration must fail the resolve")
	}

	for _, key := range []string{"DRAIN_TIMEOUT", "PAYMENT_BATCH_TIMEOUT", "PAYMENT_EVENTS_OLDER_THAN", "PAYMENT_BATCH_LEASE"} {
		delete(input, key)
	}
	cfg, err := config.Resolve(input)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaymentBatchLimit != 100 || cfg.SessionCleanupSpec != "" || cfg.OTelName != "scheduler" {
		t.Fatalf("unexpected fallbacks: %+v", cfg)
	}
}

func TestResolvePaddleEnvironmentBlankKeepsDefault(t *testing.T) {
	cfg, err := config.Resolve(validWith("PADDLE_ENVIRONMENT", "  "))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaddleEnvironment != "sandbox" {
		t.Fatalf("blank PADDLE_ENVIRONMENT = %q, want sandbox default", cfg.PaddleEnvironment)
	}
}

func validWith(key, value string) source {
	s := valid()
	s[key] = value
	return s
}
