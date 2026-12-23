package password_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
)

func TestHashAndVerify(t *testing.T) {
	hasher := password.NewWithParams(password.DefaultParams)

	hash, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if hash == "" {
		t.Fatal("Hash returned empty")
	}

	match, err := hasher.Verify(hash, "correct horse battery staple")
	if err != nil || !match {
		t.Fatalf("Verify correct = (%v, %v), want match", match, err)
	}

	match, err = hasher.Verify(hash, "wrong password")
	if err != nil || match {
		t.Fatalf("Verify wrong = (%v, %v), want no match without error", match, err)
	}
}

func TestNewWithParamsCustomCost(t *testing.T) {
	custom := password.NewWithParams(password.Params{Memory: 8 * 1024, Iterations: 3, Parallelism: 2})

	hash, err := custom.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.Contains(hash, "$m=8192,t=3,p=2$") {
		t.Fatalf("hash = %q, want encoded m=8192,t=3,p=2", hash)
	}

	// Stored hashes carry their own params, so any hasher verifies them.
	for name, hasher := range map[string]password.Hasher{"custom": custom, "default": password.NewWithParams(password.DefaultParams)} {
		match, err := hasher.Verify(hash, "correct horse battery staple")
		if err != nil || !match {
			t.Fatalf("Verify via %s hasher = (%v, %v), want match", name, match, err)
		}
	}
}

func TestNewWithParamsZeroUsesDefaults(t *testing.T) {
	hasher := password.NewWithParams(password.Params{})

	hash, err := hasher.Hash("pw")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.Contains(hash, "$m=19456,t=2,p=1$") {
		t.Fatalf("hash = %q, want default m=19456,t=2,p=1", hash)
	}
}

func TestTooLongRejected(t *testing.T) {
	hasher := password.NewWithParams(password.DefaultParams)
	long := strings.Repeat("a", password.MaxPasswordBytes+1)

	if _, err := hasher.Hash(long); !errors.Is(err, password.ErrTooLong) {
		t.Fatalf("Hash error = %v, want ErrTooLong", err)
	}
	hash, err := hasher.Hash("short")
	if err != nil {
		t.Fatalf("Hash short: %v", err)
	}
	if _, err := hasher.Verify(hash, long); !errors.Is(err, password.ErrTooLong) {
		t.Fatalf("Verify error = %v, want ErrTooLong", err)
	}
}

func TestMalformedAndHostileHashesRejected(t *testing.T) {
	hasher := password.NewWithParams(password.DefaultParams)

	if _, err := hasher.Verify("not-a-hash", "pw"); !errors.Is(err, password.ErrInvalidHash) {
		t.Fatalf("Verify malformed error = %v, want ErrInvalidHash", err)
	}

	hash, err := hasher.Hash("pw")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	hostile := strings.Replace(hash, "m=19456", "m=999999999", 1)
	if hostile == hash {
		t.Fatalf("expected memory param in hash %q", hash)
	}
	if _, err := hasher.Verify(hostile, "pw"); !errors.Is(err, password.ErrInvalidHash) {
		t.Fatalf("Verify hostile error = %v, want ErrInvalidHash", err)
	}
}

func TestVerifyCorruptHashPayload(t *testing.T) {
	hasher := password.NewWithParams(password.DefaultParams)
	hash, err := hasher.Hash("pw")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	// Corrupt the encoded hash tail so argon2id comparison fails to decode it.
	corrupt := hash[:len(hash)-2] + "AA"
	match, err := hasher.Verify(corrupt, "pw")
	if match {
		t.Fatal("corrupt hash unexpectedly matched")
	}
	t.Logf("corrupt verify err = %v", err)
}
