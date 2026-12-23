// Package password hashes and verifies passwords with Argon2id.
package password

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

// Params holds the tunable Argon2id cost knobs for new hashes. Memory is
// in kibibytes, as encoded in the hash (m=19456 for the defaults).
type Params struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
}

// DefaultParams is the OWASP-baseline cost applied when a field is unset.
var DefaultParams = Params{
	Memory:      19 * 1024,
	Iterations:  2,
	Parallelism: 1,
}

type argon2Hasher struct {
	params *argon2id.Params
}

var _ Hasher = (*argon2Hasher)(nil)

func New() Hasher {
	return NewWithParams(DefaultParams)
}

// NewWithParams builds a hasher for new hashes at the given cost; a zero
// field falls back to its default. Callers are expected to pass values
// within the same bounds Verify enforces (see withinBounds) — the boot
// config is the gate that guarantees this in production.
func NewWithParams(p Params) Hasher {
	if p.Memory == 0 {
		p.Memory = DefaultParams.Memory
	}
	if p.Iterations == 0 {
		p.Iterations = DefaultParams.Iterations
	}
	if p.Parallelism == 0 {
		p.Parallelism = DefaultParams.Parallelism
	}
	return &argon2Hasher{params: &argon2id.Params{
		Memory:      p.Memory,
		Iterations:  p.Iterations,
		Parallelism: p.Parallelism,
		SaltLength:  saltLength,
		KeyLength:   keyLength,
	}}
}

func checkLength(password string) error {
	if len(password) > MaxPasswordBytes {
		return ErrTooLong
	}
	return nil
}

func (h *argon2Hasher) Hash(password string) (string, error) {
	if err := checkLength(password); err != nil {
		return "", err
	}
	hash, err := argon2id.CreateHash(password, h.params)
	if err != nil {
		return "", fmt.Errorf("password: create hash: %w", err)
	}
	return hash, nil
}

func (*argon2Hasher) Verify(hash, password string) (bool, error) {
	if err := checkLength(password); err != nil {
		return false, err
	}
	decoded, _, _, err := argon2id.DecodeHash(hash)
	if err != nil {
		return false, fmt.Errorf("password: %w: %w", ErrInvalidHash, err)
	}
	// Stored hashes carry their own params; reject out-of-range values so a
	// corrupt or hostile hash cannot force an oversized allocation.
	if !withinBounds(decoded) {
		return false, ErrInvalidHash
	}
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("password: compare hash: %w", err)
	}
	return match, nil
}

func withinBounds(p *argon2id.Params) bool {
	return p.Memory > 0 && p.Memory <= MaxMemoryKiB &&
		p.Iterations > 0 && p.Iterations <= MaxIterations &&
		p.Parallelism > 0 && p.Parallelism <= MaxParallelism &&
		p.SaltLength > 0 && p.SaltLength <= maxSaltLength &&
		p.KeyLength > 0 && p.KeyLength <= maxKeyLength
}
