package mskauth_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/segmentio/kafka-go/sasl"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka/mskauth"
)

const (
	testHost  = "b-1.topos.abc123.ap-southeast-2.amazonaws.com"
	testStamp = "20261226T100000Z"
	// Golden signature for the fixed inputs below, computed independently
	// (Python) from the AWS MSK IAM SigV4 spec.
	testSignature = "c32ab2f4381d2d9ed3026165fe278934f58501b145e33c2a746cf72fc56e6633"
)

func fixedNow() time.Time {
	return time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
}

func staticProvider(credentials aws.Credentials) aws.CredentialsProvider {
	return aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return credentials, nil
	})
}

func testCredentials() aws.Credentials {
	return aws.Credentials{
		AccessKeyID:     "AKIDEXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	}
}

func newMechanism(t *testing.T, provider aws.CredentialsProvider) *mskauth.Mechanism {
	t.Helper()
	mechanism, err := mskauth.NewWithOptions(mskauth.Options{
		Region:      "ap-southeast-2",
		Credentials: provider,
		Now:         fixedNow,
		UserAgent:   "topos-workers/test/host",
	})
	if err != nil {
		t.Fatal(err)
	}
	return mechanism
}

func metadataContext() context.Context {
	return sasl.WithMetadata(context.Background(), &sasl.Metadata{Host: testHost, Port: 9098})
}

func decodeChallenge(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	challenge := map[string]string{}
	if err := json.Unmarshal(raw, &challenge); err != nil {
		t.Fatalf("challenge is not JSON: %v (%s)", err, raw)
	}
	return challenge
}

func TestMechanismName(t *testing.T) {
	mechanism := newMechanism(t, staticProvider(testCredentials()))
	if mechanism.Name() != "AWS_MSK_IAM" {
		t.Fatalf("mechanism name = %q, want AWS_MSK_IAM", mechanism.Name())
	}
}

func TestStartBuildsGoldenChallenge(t *testing.T) {
	mechanism := newMechanism(t, staticProvider(testCredentials()))

	session, initial, err := mechanism.Start(metadataContext())
	if err != nil {
		t.Fatal(err)
	}
	if session == nil {
		t.Fatal("session must not be nil")
	}

	challenge := decodeChallenge(t, initial)
	want := map[string]string{
		"action":              "kafka-cluster:Connect",
		"x-amz-algorithm":     "AWS4-HMAC-SHA256",
		"x-amz-credential":    "AKIDEXAMPLE/20261226/ap-southeast-2/kafka-cluster/aws4_request",
		"x-amz-date":          testStamp,
		"x-amz-expires":       "300",
		"x-amz-signedheaders": "host",
		"x-amz-signature":     testSignature,
		"host":                testHost,
		"version":             "2020_10_22",
		"user-agent":          "topos-workers/test/host",
	}
	for key, wantValue := range want {
		if challenge[key] != wantValue {
			t.Fatalf("challenge[%q] = %q, want %q (full: %v)", key, challenge[key], wantValue, challenge)
		}
	}
	if _, present := challenge["x-amz-security-token"]; present {
		t.Fatalf("session token key must be absent without a token: %v", challenge)
	}

	done, response, err := session.Next(context.Background(), []byte("broker-ok"))
	if err != nil || !done || response != nil {
		t.Fatalf("unexpected session next: done=%v response=%q err=%v", done, response, err)
	}
}

func TestStartIncludesSessionToken(t *testing.T) {
	credentials := testCredentials()
	credentials.SessionToken = "session-token-123"
	mechanism := newMechanism(t, staticProvider(credentials))

	_, initial, err := mechanism.Start(metadataContext())
	if err != nil {
		t.Fatal(err)
	}
	challenge := decodeChallenge(t, initial)
	if challenge["x-amz-security-token"] != "session-token-123" {
		t.Fatalf("session token missing: %v", challenge)
	}
	if challenge["x-amz-signature"] == testSignature {
		t.Fatal("signature must change when a session token is signed")
	}
}

func TestStartRequiresBrokerMetadata(t *testing.T) {
	mechanism := newMechanism(t, staticProvider(testCredentials()))
	if _, _, err := mechanism.Start(context.Background()); err == nil {
		t.Fatal("missing sasl metadata must fail")
	}
}

func TestStartPropagatesCredentialError(t *testing.T) {
	provider := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{}, errors.New("no credentials")
	})
	mechanism := newMechanism(t, provider)
	if _, _, err := mechanism.Start(metadataContext()); err == nil {
		t.Fatal("credential failure must propagate")
	}
}

func TestSessionRejectsEmptyResponse(t *testing.T) {
	mechanism := newMechanism(t, staticProvider(testCredentials()))
	session, _, err := mechanism.Start(metadataContext())
	if err != nil {
		t.Fatal(err)
	}
	done, _, err := session.Next(context.Background(), nil)
	if err == nil || done {
		t.Fatalf("empty response must fail: done=%v err=%v", done, err)
	}
}

func TestNewWithOptionsDefaultsUserAgent(t *testing.T) {
	mechanism, err := mskauth.NewWithOptions(mskauth.Options{
		Region:      "ap-southeast-2",
		Credentials: staticProvider(testCredentials()),
		Now:         fixedNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := mechanism.Start(metadataContext())
	if err != nil {
		t.Fatal(err)
	}
	challenge := decodeChallenge(t, initial)
	if got := challenge["user-agent"]; !strings.HasPrefix(got, "topos-workers/") {
		t.Fatalf("default user-agent = %q, want topos-workers/ prefix", got)
	}
}

func TestNewLoadsDefaultAWSConfig(t *testing.T) {
	t.Setenv("AWS_REGION", "ap-southeast-2")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIDEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	mechanism, err := mskauth.New(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if mechanism.Name() != "AWS_MSK_IAM" {
		t.Fatalf("mechanism name = %q, want AWS_MSK_IAM", mechanism.Name())
	}
}

func TestNewWithOptionsValidation(t *testing.T) {
	if _, err := mskauth.NewWithOptions(mskauth.Options{
		Credentials: staticProvider(testCredentials()),
	}); err == nil {
		t.Fatal("empty region must fail")
	}
	if _, err := mskauth.NewWithOptions(mskauth.Options{
		Region: "ap-southeast-2",
	}); err == nil {
		t.Fatal("nil credentials provider must fail")
	}
}
