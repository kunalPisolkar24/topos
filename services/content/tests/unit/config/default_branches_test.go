package config_test

import (
	"testing"

	"github.com/kunalPisolkar24/topos/services/content/internal/config"
)

func TestBlankRateLimitAndServiceNameStayBlank(t *testing.T) {
	cfg, err := config.Resolve(with(map[string]string{
		"RATE_LIMIT_READ_MAX":   "   ",
		"RATE_LIMIT_CREATE_MAX": "   ",
		"RATE_LIMIT_WRITE_MAX":  "  ",
		"OTEL_SERVICE_NAME":     "   ",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.RateLimitReadMax != 600 || cfg.RateLimitCreateMax != 10 || cfg.RateLimitWriteMax != 60 {
		t.Errorf("rate limits = %d/%d/%d, want the defaults", cfg.RateLimitReadMax, cfg.RateLimitCreateMax, cfg.RateLimitWriteMax)
	}
	if cfg.OTelName != "" {
		t.Errorf("OTelName = %q, want blank for the otel boot default", cfg.OTelName)
	}
}

func TestResolveAppliesServiceNameAndRejectsBogusDurations(t *testing.T) {
	cfg, err := config.Resolve(with(map[string]string{"OTEL_SERVICE_NAME": "custom-content"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OTelName != "custom-content" {
		t.Errorf("OTelName = %q, want the configured service name", cfg.OTelName)
	}

	if _, err := config.Resolve(with(map[string]string{"QUERY_TIMEOUT": "soon"})); err == nil {
		t.Error("Resolve(QUERY_TIMEOUT=soon) err = nil, want a duration refusal")
	}
	if _, err := config.Resolve(with(map[string]string{"MONGO_MIN_POOL_SIZE": "soon"})); err == nil {
		t.Error("Resolve(MONGO_MIN_POOL_SIZE=soon) err = nil, want an integer refusal")
	}
}
