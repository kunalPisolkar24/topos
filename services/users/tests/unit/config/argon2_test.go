package config_test

import (
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
)

func TestResolveArgon2Defaults(t *testing.T) {
	cfg, err := config.Resolve(baseSource())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.Argon2MemoryKiB != 19456 || cfg.Argon2Iterations != 2 || cfg.Argon2Parallelism != 1 {
		t.Fatalf("argon2 defaults = %d/%d/%d, want 19456/2/1",
			cfg.Argon2MemoryKiB, cfg.Argon2Iterations, cfg.Argon2Parallelism)
	}

	source := baseSource()
	source["ARGON2_MEMORY_KIB"] = "   "
	source["ARGON2_ITERATIONS"] = ""
	cfg, err = config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve blank: %v", err)
	}
	if cfg.Argon2MemoryKiB != 19456 || cfg.Argon2Iterations != 2 {
		t.Fatalf("blank argon2 = %d/%d, want defaults 19456/2", cfg.Argon2MemoryKiB, cfg.Argon2Iterations)
	}
}

func TestResolveArgon2Overrides(t *testing.T) {
	source := baseSource()
	source["ARGON2_MEMORY_KIB"] = "47104"
	source["ARGON2_ITERATIONS"] = "1"
	source["ARGON2_PARALLELISM"] = "2"

	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.Argon2MemoryKiB != 47104 || cfg.Argon2Iterations != 1 || cfg.Argon2Parallelism != 2 {
		t.Fatalf("argon2 overrides = %d/%d/%d, want 47104/1/2",
			cfg.Argon2MemoryKiB, cfg.Argon2Iterations, cfg.Argon2Parallelism)
	}

	// Boundary values at the caps are accepted.
	source["ARGON2_MEMORY_KIB"] = "65536"
	source["ARGON2_ITERATIONS"] = "10"
	source["ARGON2_PARALLELISM"] = "4"
	if _, err := config.Resolve(source); err != nil {
		t.Fatalf("Resolve at caps: %v", err)
	}
}

func TestResolveArgon2Failures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(mapSource)
		want   string
	}{
		{"memory zero", func(m mapSource) { m["ARGON2_MEMORY_KIB"] = "0" }, "ARGON2_MEMORY_KIB"},
		{"memory non-numeric", func(m mapSource) { m["ARGON2_MEMORY_KIB"] = "lots" }, "ARGON2_MEMORY_KIB"},
		{"memory above cap", func(m mapSource) { m["ARGON2_MEMORY_KIB"] = "65537" }, "ARGON2_MEMORY_KIB must not exceed 65536"},
		{"iterations zero", func(m mapSource) { m["ARGON2_ITERATIONS"] = "0" }, "ARGON2_ITERATIONS"},
		{"iterations non-numeric", func(m mapSource) { m["ARGON2_ITERATIONS"] = "few" }, "ARGON2_ITERATIONS"},
		{"iterations above cap", func(m mapSource) { m["ARGON2_ITERATIONS"] = "11" }, "ARGON2_ITERATIONS must not exceed 10"},
		{"parallelism negative", func(m mapSource) { m["ARGON2_PARALLELISM"] = "-1" }, "ARGON2_PARALLELISM"},
		{"parallelism non-numeric", func(m mapSource) { m["ARGON2_PARALLELISM"] = "many" }, "ARGON2_PARALLELISM"},
		{"parallelism above cap", func(m mapSource) { m["ARGON2_PARALLELISM"] = "5" }, "ARGON2_PARALLELISM must not exceed 4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := baseSource()
			tc.mutate(source)
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Resolve error = %v, want substring %q", err, tc.want)
			}
		})
	}
}
