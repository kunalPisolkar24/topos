package config_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config/factories"
)

func TestConfigFactoryDevPlane(t *testing.T) {
	t.Setenv("PORT", "9090")
	source, err := (factories.ConfigFactory{}).Create("dev")
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := source.Get("PORT"); !ok || value != "9090" {
		t.Fatalf("process env must override the dev plane: %q %v", value, ok)
	}
}

func TestAWSClientFactoryRejectsMalformedConfigFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aws-config")
	if err := os.WriteFile(path, []byte("[default\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", path)
	if _, err := factories.NewAWSClientFactory(context.Background()); err == nil {
		t.Fatal("a malformed AWS config file must fail the factory")
	}
}

func TestConfigFactoryRejectsUnknownFlick(t *testing.T) {
	if _, err := (factories.ConfigFactory{}).Create("staging"); err == nil {
		t.Fatal("an unknown flick must fail")
	}
}

func TestConfigFactoryProdPlane(t *testing.T) {
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_ACCESS_KEY_ID", "x")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "x")
	t.Setenv("AWS_REGION", "")
	if _, err := (factories.ConfigFactory{}).Create("prod"); err == nil {
		t.Fatal("the prod plane needs AWS_REGION")
	}

	t.Setenv("AWS_REGION", "ap-southeast-2")
	plane := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		_, _ = w.Write([]byte(`{"SecretString":"{}","Parameters":[]}`))
	}))
	defer plane.Close()
	t.Setenv("AWS_ENDPOINT_URL_SECRETS_MANAGER", plane.URL)
	t.Setenv("AWS_ENDPOINT_URL_SSM", plane.URL)
	source, err := (factories.ConfigFactory{}).Create("prod")
	if err != nil {
		t.Fatal(err)
	}
	if source == nil {
		t.Fatal("the prod source must be built")
	}
}

func TestLoadWrapsConfigErrors(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	_, err := config.Load()
	if err == nil {
		t.Fatal("an unknown flick must fail the load")
	}
	var wrapped *config.ConfigError
	if !errors.As(err, &wrapped) || wrapped.Error() != err.Error() || wrapped.Unwrap() == nil {
		t.Fatalf("expected a wrapped ConfigError: %v", err)
	}
}

func TestLoadSuccess(t *testing.T) {
	setEnv := map[string]string{
		"ENV_TYPE":         "dev",
		"USERS_BASE_URL":   "http://localhost:8090",
		"USERS_API_KEY":    "local-dev-api-key-16-chars",
		"CONTENT_BASE_URL": "http://localhost:8091",
		"CONTENT_API_KEY":  "local-dev-api-key-16-chars",
		"AI_BASE_URL":      "http://localhost:8000",
		"AI_API_KEY":       "local-dev-api-key-16-chars",
		"KAFKA_BROKERS":    "localhost:9092",
	}
	for key, value := range setEnv {
		t.Setenv(key, value)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UsersBaseURL != "http://localhost:8090" || cfg.Port != 8095 || cfg.DeploymentEnvironment != "dev" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestDeploymentFlickDefaultsToDev(t *testing.T) {
	t.Setenv("ENV_TYPE", "")
	flick, err := config.DeploymentFlick()
	if err != nil || flick != "dev" {
		t.Fatalf("unexpected flick: %q %v", flick, err)
	}
}
