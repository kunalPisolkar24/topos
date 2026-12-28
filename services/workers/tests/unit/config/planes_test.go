package config_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config/adapters"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config/planes"
)

type fakeSecrets struct {
	body      string
	err       error
	secret    string
	nilSecret bool
}

func (f *fakeSecrets) GetSecretValue(_ context.Context, in *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.secret = aws.ToString(in.SecretId)
	if f.nilSecret {
		return &secretsmanager.GetSecretValueOutput{}, nil
	}
	return &secretsmanager.GetSecretValueOutput{SecretString: aws.String(f.body)}, nil
}

type fakeParameters struct {
	pages []*ssm.GetParametersByPathOutput
	index int
	err   error
}

func (f *fakeParameters) GetParametersByPath(_ context.Context, _ *ssm.GetParametersByPathInput, _ ...func(*ssm.Options)) (*ssm.GetParametersByPathOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	page := f.pages[f.index]
	f.index++
	return page, nil
}

func parameterFake() *fakeParameters {
	return &fakeParameters{pages: []*ssm.GetParametersByPathOutput{
		{
			Parameters: []ssmtypes.Parameter{{
				Name:  aws.String("/topos/workers/PORT"),
				Value: aws.String("8095"),
				Type:  ssmtypes.ParameterTypeString,
			}},
			NextToken: aws.String("next"),
		},
		{
			Parameters: []ssmtypes.Parameter{{
				Name:  aws.String("/topos/workers/JOB_TIMEOUT"),
				Value: aws.String("20s"),
				Type:  ssmtypes.ParameterTypeString,
			}},
		},
	}}
}

func TestDotEnvAdapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comment\n\nKEY=one\nKEY=two\nEMPTY=\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	adapter, err := adapters.NewDotEnvAdapter(path)
	if err != nil {
		t.Fatal(err)
	}
	values := adapter.Fetch()
	if values["KEY"] != "two" || len(values) != 1 {
		t.Fatalf("unexpected dotenv values: %v", values)
	}
	if _, err := adapters.NewDotEnvAdapter(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("an explicit missing path must fail")
	}
	if err := os.WriteFile(path, []byte("BROKEN\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := adapters.NewDotEnvAdapter(path); err == nil {
		t.Fatal("a malformed line must fail")
	}
}

func TestDevSourceEnvironmentWins(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("PORT=8095\nSHARED=file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dotenv, err := adapters.NewDotEnvAdapter(path)
	if err != nil {
		t.Fatal(err)
	}
	source, err := planes.NewDevSource(dotenv, []string{"SHARED=env", "EXTRA=process"})
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"PORT": "8095", "SHARED": "env", "EXTRA": "process"} {
		if got, ok := source.Get(key); !ok || got != want {
			t.Fatalf("%s: got %q (present %v), want %q", key, got, ok, want)
		}
	}
	if _, ok := source.Get("MISSING"); ok {
		t.Fatal("missing key reported as present")
	}
}

func TestProdSourceMergeAndOverlap(t *testing.T) {
	secretBlob := `{"EXAMPLE_SECRET":"local-dev-api-key-16-chars"}`
	secrets := adapters.NewSecretsManagerAdapter(&fakeSecrets{body: secretBlob})
	values, err := secrets.Fetch()
	if err != nil {
		t.Fatal(err)
	}
	if values["EXAMPLE_SECRET"] != "local-dev-api-key-16-chars" {
		t.Fatalf("unexpected secret values: %v", values)
	}
	parameters := adapters.NewParameterStoreAdapter(parameterFake())
	tree, err := parameters.Fetch()
	if err != nil {
		t.Fatal(err)
	}
	if tree["PORT"] != "8095" || tree["JOB_TIMEOUT"] != "20s" {
		t.Fatalf("unexpected parameter values: %v", tree)
	}
	source, err := planes.NewProdSource(adapters.NewParameterStoreAdapter(parameterFake()), secrets)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := source.Get("PORT"); got != "8095" {
		t.Fatalf("merged PORT: %q", got)
	}
	if got, _ := source.Get("EXAMPLE_SECRET"); got != "local-dev-api-key-16-chars" {
		t.Fatalf("merged key: %q", got)
	}

	conflict := adapters.NewSecretsManagerAdapter(&fakeSecrets{body: `{"PORT":"9000"}`})
	if _, err := planes.NewProdSource(adapters.NewParameterStoreAdapter(parameterFake()), conflict); err == nil || !strings.Contains(strings.ToLower(err.Error()), "port") {
		t.Fatalf("expected a disjoint-plane error: %v", err)
	} else if !strings.Contains(err.Error(), "orbit apply") || !strings.Contains(err.Error(), "workers-secrets") || strings.Contains(err.Error(), "make secrets-") {
		t.Fatalf("overlap error must name the Orbit command, got: %v", err)
	}
}

func TestSecretsRejectNonStringValues(t *testing.T) {
	for _, body := range []string{`{"KEY":true}`, `{"KEY":42}`, `{"KEY":[]}`, `{"KEY":null}`, `{"KEY":{}}`} {
		if _, err := adapters.NewSecretsManagerAdapter(&fakeSecrets{body: body}).Fetch(); err == nil {
			t.Fatalf("a non-string value in %s must fail", body)
		}
	}
}

func TestAdapterFailures(t *testing.T) {
	if _, err := adapters.NewSecretsManagerAdapter(&fakeSecrets{nilSecret: true}).Fetch(); err == nil {
		t.Fatal("a secret without SecretString must fail")
	}
	for _, body := range []string{`"hello"`, `[]`, `42`} {
		if _, err := adapters.NewSecretsManagerAdapter(&fakeSecrets{body: body}).Fetch(); err == nil {
			t.Fatalf("a non-object secrets blob %s must fail", body)
		}
	}
	if _, err := adapters.NewSecretsManagerAdapter(&fakeSecrets{body: "not-json"}).Fetch(); err == nil {
		t.Fatal("a non-JSON secrets blob must fail")
	}
	if _, err := adapters.NewSecretsManagerAdapter(&fakeSecrets{body: `{"KEY":42}`}).Fetch(); err == nil {
		t.Fatal("a non-string secret must fail")
	}
	if _, err := adapters.NewSecretsManagerAdapter(&fakeSecrets{err: context.Canceled}).Fetch(); err == nil {
		t.Fatal("a fetch error must propagate")
	} else if !strings.Contains(err.Error(), "orbit apply") || !strings.Contains(err.Error(), "workers-secrets") {
		t.Fatalf("fetch error must name the Orbit command, got: %v", err)
	}
	if _, err := adapters.NewParameterStoreAdapter(&fakeParameters{err: context.Canceled}).Fetch(); err == nil {
		t.Fatal("a parameter fetch error must propagate")
	}
	secure := &fakeParameters{pages: []*ssm.GetParametersByPathOutput{{Parameters: []ssmtypes.Parameter{{
		Name: aws.String("/topos/workers/KEY"), Value: aws.String("v"), Type: ssmtypes.ParameterTypeSecureString,
	}}}}}
	if _, err := adapters.NewParameterStoreAdapter(secure).Fetch(); err == nil {
		t.Fatal("a SecureString must fail")
	}
}
