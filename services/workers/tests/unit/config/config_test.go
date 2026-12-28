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
	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9123 || cfg.DrainTimeout != 9*time.Second {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestResolveRejects(t *testing.T) {
	cases := map[string]func(mapSource){
		"bad port":          func(s mapSource) { s["PORT"] = "99999" },
		"bad duration":      func(s mapSource) { s["DRAIN_TIMEOUT"] = "later" },
		"negative duration": func(s mapSource) { s["DRAIN_TIMEOUT"] = "-1s" },
		"bad log level":     func(s mapSource) { s["LOG_LEVEL"] = "verbose" },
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
