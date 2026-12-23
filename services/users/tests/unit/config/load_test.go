package config_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgresql://users:local-dev-password-16-chars@localhost:5432/users_db?sslmode=disable")
	t.Setenv("REDIS_ENDPOINT", "redis://localhost:6379")
	t.Setenv("API_KEY", "local-dev-api-key-16-chars")
	t.Setenv("GOOGLE_CLIENT_ID", "test-google-client-id")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
}

func TestDeploymentFlick(t *testing.T) {
	t.Setenv("ENV_TYPE", "")
	flick, err := config.DeploymentFlick()
	if err != nil || flick != "dev" {
		t.Fatalf("DeploymentFlick unset = (%q, %v), want dev", flick, err)
	}

	t.Setenv("ENV_TYPE", "prod")
	flick, err = config.DeploymentFlick()
	if err != nil || flick != "prod" {
		t.Fatalf("DeploymentFlick prod = (%q, %v)", flick, err)
	}

	t.Setenv("ENV_TYPE", "staging")
	if _, err := config.DeploymentFlick(); err == nil {
		t.Fatal("DeploymentFlick(staging) succeeded, want error")
	}
}

func TestLoadDev(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("FACTORY_MARKER", "x")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != 8090 || cfg.DatabaseURL == "" || cfg.APIKey == "" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.DeploymentEnvironment != "dev" {
		t.Fatalf("DeploymentEnvironment = %q, want dev", cfg.DeploymentEnvironment)
	}
}

func TestLoadDefaultsDeploymentEnvironmentToDev(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("ENV_TYPE", "")
	t.Setenv("FACTORY_MARKER", "x")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DeploymentEnvironment != "dev" {
		t.Fatalf("DeploymentEnvironment = %q, want dev default", cfg.DeploymentEnvironment)
	}
}

func TestLoadProdWithoutRegionFailsTyped(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("ENV_TYPE", "prod")
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_DEFAULT_REGION", "")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent/aws-config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent/aws-credentials")

	_, err := config.Load()
	if err == nil {
		t.Fatal("Load(prod) succeeded without region, want error")
	}
	var configErr *config.ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("Load error type = %T, want *ConfigError", err)
	}
	if !strings.Contains(err.Error(), "AWS_REGION") {
		t.Fatalf("Load error = %v, want AWS_REGION mention", err)
	}
	if !errors.Is(err, configErr.Unwrap()) {
		t.Fatal("ConfigError.Unwrap does not return its cause")
	}
}
