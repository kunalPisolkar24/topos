package planes_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config/adapters"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/config/planes"
)

type fakePlane struct {
	values map[string]string
	err    error
}

func (f fakePlane) Fetch() (map[string]string, error) { return f.values, f.err }

func TestDevSourceEnvWins(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.env")
	if err := os.WriteFile(path, []byte("PORT=1111\nONLY_FILE=yes\n"), 0o600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	dotenv, err := adapters.NewDotEnvAdapter(path)
	if err != nil {
		t.Fatalf("NewDotEnvAdapter: %v", err)
	}
	source, err := planes.NewDevSource(dotenv, []string{"PORT=2222", "ONLY_ENV=1", "MALFORMED"})
	if err != nil {
		t.Fatalf("NewDevSource: %v", err)
	}
	if value, _ := source.Get("PORT"); value != "2222" {
		t.Fatalf("PORT = %q, want env to win (2222)", value)
	}
	if value, _ := source.Get("ONLY_FILE"); value != "yes" {
		t.Fatalf("ONLY_FILE = %q, want file value", value)
	}
	if _, ok := source.Get("ABSENT"); ok {
		t.Fatal("absent key reported present")
	}
}

func TestProdSourceMergesDisjointPlanes(t *testing.T) {
	source, err := planes.NewProdSource(
		fakePlane{values: map[string]string{"PORT": "8090"}},
		fakePlane{values: map[string]string{"API_KEY": "secret"}},
	)
	if err != nil {
		t.Fatalf("NewProdSource: %v", err)
	}
	if value, _ := source.Get("PORT"); value != "8090" {
		t.Fatalf("PORT = %q", value)
	}
	if value, _ := source.Get("API_KEY"); value != "secret" {
		t.Fatalf("API_KEY = %q", value)
	}
}

func TestProdSourceRejectsOverlap(t *testing.T) {
	_, err := planes.NewProdSource(
		fakePlane{values: map[string]string{"Shared_Key": "a"}},
		fakePlane{values: map[string]string{"shared_key": "b"}},
	)
	if err == nil {
		t.Fatal("overlapping planes accepted, want error")
	}
}

func TestProdSourcePropagatesFetchErrors(t *testing.T) {
	boom := errors.New("aws down")
	if _, err := planes.NewProdSource(fakePlane{err: boom}, fakePlane{values: map[string]string{}}); !errors.Is(err, boom) {
		t.Fatalf("parameters error = %v, want boom", err)
	}
	if _, err := planes.NewProdSource(fakePlane{values: map[string]string{}}, fakePlane{err: boom}); !errors.Is(err, boom) {
		t.Fatalf("secrets error = %v, want boom", err)
	}
}
