package adapters_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config/adapters"
)

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	return path
}

func TestDotEnvParse(t *testing.T) {
	path := writeEnvFile(t, "# comment\n\nPORT=8090\nEMPTY=\nSPACED = value \nPORT=9090\n")
	adapter, err := adapters.NewDotEnvAdapter(path)
	if err != nil {
		t.Fatalf("NewDotEnvAdapter: %v", err)
	}
	values := adapter.Fetch()
	if values["PORT"] != "9090" {
		t.Fatalf("PORT = %q, want last assignment 9090", values["PORT"])
	}
	if _, present := values["EMPTY"]; present {
		t.Fatalf("blank value should drop, got %q", values["EMPTY"])
	}
	if values["SPACED"] != "value" {
		t.Fatalf("SPACED = %q, want trimmed value", values["SPACED"])
	}
}

func TestDotEnvMalformedAndMissing(t *testing.T) {
	malformed := writeEnvFile(t, "NOT_A_PAIR\n")
	if _, err := adapters.NewDotEnvAdapter(malformed); err == nil {
		t.Fatal("malformed dotenv accepted, want error")
	}
	if _, err := adapters.NewDotEnvAdapter(filepath.Join(t.TempDir(), "absent.env")); err == nil {
		t.Fatal("missing explicit dotenv accepted, want error")
	}
	adapter, err := adapters.NewDotEnvAdapter("")
	if err != nil {
		t.Fatalf("default missing dotenv: %v", err)
	}
	if len(adapter.Fetch()) != 0 {
		t.Fatalf("default missing dotenv = %v, want empty plane", adapter.Fetch())
	}
}

func TestDotEnvDefaultPath(t *testing.T) {
	dir := t.TempDir()
	envDir := filepath.Join(dir, "infra", "environments")
	if err := os.MkdirAll(envDir, 0o755); err != nil {
		t.Fatalf("mkdir env dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(envDir, ".env"), []byte("PORT=8091\n"), 0o600); err != nil {
		t.Fatalf("write default dotenv: %v", err)
	}
	t.Chdir(dir)
	adapter, err := adapters.NewDotEnvAdapter("")
	if err != nil {
		t.Fatalf("NewDotEnvAdapter default: %v", err)
	}
	if got := adapter.Fetch()["PORT"]; got != "8091" {
		t.Fatalf("default dotenv PORT = %q, want 8091 from infra/environments/.env", got)
	}
}

type fakeSecretsClient struct {
	output *secretsmanager.GetSecretValueOutput
	err    error
}

func (f fakeSecretsClient) GetSecretValue(context.Context, *secretsmanager.GetSecretValueInput, ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	return f.output, f.err
}

func TestSecretsManagerAdapter(t *testing.T) {
	blob := `{"API_KEY":"k","DATABASE_URL":"postgres://x"}`
	adapter := adapters.NewSecretsManagerAdapter(fakeSecretsClient{
		output: &secretsmanager.GetSecretValueOutput{SecretString: &blob},
	})
	values, err := adapter.Fetch()
	if err != nil || values["API_KEY"] != "k" || values["DATABASE_URL"] != "postgres://x" {
		t.Fatalf("Fetch = (%v, %v)", values, err)
	}

	errorCases := []struct {
		name   string
		client fakeSecretsClient
	}{
		{"transport error", fakeSecretsClient{err: errors.New("aws down")}},
		{"nil secret string", fakeSecretsClient{output: &secretsmanager.GetSecretValueOutput{}}},
		{"invalid json", fakeSecretsClient{output: &secretsmanager.GetSecretValueOutput{SecretString: aws.String("nope")}}},
		{"non object", fakeSecretsClient{output: &secretsmanager.GetSecretValueOutput{SecretString: aws.String(`[1,2]`)}}},
		{"non string value", fakeSecretsClient{output: &secretsmanager.GetSecretValueOutput{SecretString: aws.String(`{"N":42}`)}}},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := adapters.NewSecretsManagerAdapter(tc.client).Fetch(); err == nil {
				t.Fatalf("Fetch(%s) succeeded, want error", tc.name)
			}
		})
	}
}

type fakeParametersClient struct {
	pages []ssm.GetParametersByPathOutput
	err   error
	calls int
}

func (f *fakeParametersClient) GetParametersByPath(_ context.Context, input *ssm.GetParametersByPathInput, _ ...func(*ssm.Options)) (*ssm.GetParametersByPathOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	page := f.pages[f.calls]
	f.calls++
	if f.calls < len(f.pages) {
		page.NextToken = aws.String("next")
	}
	return &page, nil
}

func TestParameterStoreAdapter(t *testing.T) {
	param := func(name, value string, typ ssmtypes.ParameterType) ssmtypes.Parameter {
		return ssmtypes.Parameter{Name: aws.String(name), Value: aws.String(value), Type: typ}
	}
	client := &fakeParametersClient{pages: []ssm.GetParametersByPathOutput{
		{Parameters: []ssmtypes.Parameter{
			param("/detectai/users/PORT", "8090", ssmtypes.ParameterTypeString),
			param("/other/PATH", "skip-me", ssmtypes.ParameterTypeString),
		}},
		{Parameters: []ssmtypes.Parameter{
			param("/detectai/users/REDIS_ENDPOINT", "redis://x", ssmtypes.ParameterTypeString),
		}},
	}}

	values, err := adapters.NewParameterStoreAdapter(client).Fetch()
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if values["PORT"] != "8090" || values["REDIS_ENDPOINT"] != "redis://x" {
		t.Fatalf("values = %v, want prefix-stripped merged pages", values)
	}
	if _, leaked := values["/other/PATH"]; leaked {
		t.Fatalf("outside-prefix parameter leaked: %v", values)
	}
	if client.calls != 2 {
		t.Fatalf("pagination calls = %d, want 2", client.calls)
	}
}

func TestParameterStoreAdapterErrors(t *testing.T) {
	if _, err := adapters.NewParameterStoreAdapter(&fakeParametersClient{err: errors.New("aws down")}).Fetch(); err == nil {
		t.Fatal("transport error accepted, want error")
	}

	secure := &fakeParametersClient{pages: []ssm.GetParametersByPathOutput{{
		Parameters: []ssmtypes.Parameter{{
			Name: aws.String("/detectai/users/API_KEY"), Value: aws.String("x"),
			Type: ssmtypes.ParameterTypeSecureString,
		}},
	}}}
	if _, err := adapters.NewParameterStoreAdapter(secure).Fetch(); err == nil {
		t.Fatal("SecureString parameter accepted, want error")
	}
}

func TestSecretsManagerAdapterNonStringShapes(t *testing.T) {
	for _, blob := range []string{`{"B":true}`, `{"N":1.5}`, `{"A":[]}`, `{"O":{}}`, `{"Z":null}`} {
		adapter := adapters.NewSecretsManagerAdapter(fakeSecretsClient{
			output: &secretsmanager.GetSecretValueOutput{SecretString: &blob},
		})
		if _, err := adapter.Fetch(); err == nil {
			t.Errorf("Fetch(%s) succeeded, want non-string value error", blob)
		}
	}
}
