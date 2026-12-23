package factories_test

import (
	"context"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config/factories"
)

func TestCreateDevSource(t *testing.T) {
	t.Setenv("FACTORY_TEST_MARKER", "present")
	source, err := factories.ConfigFactory{}.Create("dev")
	if err != nil {
		t.Fatalf("Create(dev): %v", err)
	}
	if value, _ := source.Get("FACTORY_TEST_MARKER"); value != "present" {
		t.Fatalf("marker = %q, want process env value", value)
	}
}

func TestCreateProdRequiresRegion(t *testing.T) {
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_DEFAULT_REGION", "")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent/aws-config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent/aws-credentials")

	factory := factories.ConfigFactory{}
	if _, err := factory.Create("prod"); err == nil || !strings.Contains(err.Error(), "AWS_REGION") {
		t.Fatalf("Create(prod) error = %v, want AWS_REGION error", err)
	}
}

func TestCreateUnknownFlick(t *testing.T) {
	factory := factories.ConfigFactory{}
	if _, err := factory.Create("staging"); err == nil || !strings.Contains(err.Error(), "unknown flick") {
		t.Fatalf("Create(staging) error = %v, want unknown flick", err)
	}
}

func TestAWSClientFactoryWithRegion(t *testing.T) {
	t.Setenv("AWS_REGION", "ap-southeast-2")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent/aws-config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent/aws-credentials")

	factory, err := factories.NewAWSClientFactory(context.Background())
	if err != nil {
		t.Fatalf("NewAWSClientFactory: %v", err)
	}
	if factory.NewSecretsManagerAdapter() == nil || factory.NewParameterStoreAdapter() == nil {
		t.Fatal("factory returned a nil adapter")
	}
}

func TestCreateProdFetchFailure(t *testing.T) {
	t.Setenv("AWS_REGION", "ap-southeast-2")
	t.Setenv("AWS_ENDPOINT_URL_SECRETS_MANAGER", "http://127.0.0.1:1")
	t.Setenv("AWS_ENDPOINT_URL_SSM", "http://127.0.0.1:1")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent/aws-config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent/aws-credentials")

	factory := factories.ConfigFactory{}
	if _, err := factory.Create("prod"); err == nil {
		t.Fatal("Create(prod) against closed endpoints succeeded, want fetch error")
	}
}
