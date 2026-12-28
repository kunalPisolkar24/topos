package utils_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config/utils"
)

type mapSource map[string]string

func (m mapSource) Get(key string) (string, bool) {
	value, ok := m[key]
	return value, ok
}

func TestDuration(t *testing.T) {
	target := 5 * time.Second
	if err := utils.Duration(mapSource{}, "DRAIN_TIMEOUT", &target); err != nil {
		t.Fatal(err)
	}
	if target != 5*time.Second {
		t.Fatalf("missing key changed target to %v", target)
	}
	if err := utils.Duration(mapSource{"DRAIN_TIMEOUT": " 9s "}, "DRAIN_TIMEOUT", &target); err != nil {
		t.Fatal(err)
	}
	if target != 9*time.Second {
		t.Fatalf("target = %v, want 9s", target)
	}
	for raw := range map[string]bool{"": true, " later ": true, "-1s": true, "0s": true} {
		err := utils.Duration(mapSource{"DRAIN_TIMEOUT": raw}, "DRAIN_TIMEOUT", &target)
		if err == nil {
			t.Fatalf("Duration(%q) succeeded, want error", raw)
		}
		want := "config: DRAIN_TIMEOUT must be a positive Go duration; got " + `"` + raw + `"`
		if err.Error() != want {
			t.Fatalf("Duration(%q) error = %q, want %q", raw, err.Error(), want)
		}
	}
}

func TestBrokers(t *testing.T) {
	brokers, err := utils.Brokers(mapSource{"KAFKA_BROKERS": " b-1:9098, b-2:9098,, "}, "KAFKA_BROKERS")
	if err != nil {
		t.Fatal(err)
	}
	if len(brokers) != 2 || brokers[0] != "b-1:9098" || brokers[1] != "b-2:9098" {
		t.Fatalf("brokers = %v", brokers)
	}
	for _, source := range []mapSource{{}, {"KAFKA_BROKERS": ""}, {"KAFKA_BROKERS": " , ,"}} {
		_, err := utils.Brokers(source, "KAFKA_BROKERS")
		if err == nil {
			t.Fatalf("Brokers(%v) succeeded, want error", source)
		}
		want := "config: KAFKA_BROKERS is required; set it in infra/environments/.env (dev) or the SSM plane (prod)"
		if err.Error() != want {
			t.Fatalf("Brokers error = %q, want %q", err.Error(), want)
		}
	}
}

func TestPositiveInt(t *testing.T) {
	for _, source := range []mapSource{{}, {"KAFKA_MAX_ATTEMPTS": ""}, {"KAFKA_MAX_ATTEMPTS": "  "}} {
		value, err := utils.PositiveInt(source, "KAFKA_MAX_ATTEMPTS", 3)
		if err != nil || value != 3 {
			t.Fatalf("PositiveInt(%v) = %d, %v; want fallback 3", source, value, err)
		}
	}
	value, err := utils.PositiveInt(mapSource{"KAFKA_MAX_ATTEMPTS": " 5 "}, "KAFKA_MAX_ATTEMPTS", 3)
	if err != nil || value != 5 {
		t.Fatalf("PositiveInt = %d, %v; want 5", value, err)
	}
	_, err = utils.PositiveInt(mapSource{"KAFKA_MAX_ATTEMPTS": " 0 "}, "KAFKA_MAX_ATTEMPTS", 3)
	if err == nil || !strings.Contains(err.Error(), `got " 0 "`) {
		t.Fatalf("PositiveInt error = %v, want raw value quoted", err)
	}
}

func TestTrimmed(t *testing.T) {
	if got := utils.Trimmed(mapSource{}, "KAFKA_GROUP_ID"); got != "" {
		t.Fatalf("Trimmed(missing) = %q, want empty", got)
	}
	if got := utils.Trimmed(mapSource{"KAFKA_GROUP_ID": " workers "}, "KAFKA_GROUP_ID"); got != "workers" {
		t.Fatalf("Trimmed = %q, want workers", got)
	}
}
