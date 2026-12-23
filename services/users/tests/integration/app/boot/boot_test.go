package boot_test

import (
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/app/boot"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestRunReportsServerFailure(t *testing.T) {
	pg := support.Postgres(t)
	rd := support.Redis(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port

	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("DATABASE_URL", pg.DSN)
	t.Setenv("REDIS_ENDPOINT", rd.Endpoint)
	t.Setenv("API_KEY", "boot-test-api-key-1234")
	t.Setenv("GOOGLE_CLIENT_ID", "boot-test-google-client-id")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	err = boot.Run()
	if err == nil || !strings.Contains(err.Error(), "server exited:") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunWithDownstreamAndGeoConfigured(t *testing.T) {
	pg := support.Postgres(t)
	rd := support.Redis(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port

	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("DATABASE_URL", pg.DSN)
	t.Setenv("REDIS_ENDPOINT", rd.Endpoint)
	t.Setenv("API_KEY", "boot-test-api-key-1234")
	t.Setenv("GOOGLE_CLIENT_ID", "boot-test-google-client-id")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("GEO_TRACKING_ENABLED", "true")
	t.Setenv("IPGEOLOCATION_API_KEY", "geo-test-key-0123456789")
	t.Setenv("CHATS_URL", "http://127.0.0.1:9")
	t.Setenv("CHATS_API_KEY", "chats-test-api-key-16")
	t.Setenv("INFERENCE_URL", "http://127.0.0.1:9")
	t.Setenv("INFERENCE_API_KEY", "inference-test-key-16")

	err = boot.Run()
	if err == nil || !strings.Contains(err.Error(), "server exited:") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunReportsDatabaseFailure(t *testing.T) {
	rd := support.Redis(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port

	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("DATABASE_URL", "postgresql://users:local-dev-password-16-chars@127.0.0.1:1/users_db?sslmode=disable")
	t.Setenv("REDIS_ENDPOINT", rd.Endpoint)
	t.Setenv("API_KEY", "boot-test-api-key-1234")
	t.Setenv("GOOGLE_CLIENT_ID", "boot-test-google-client-id")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	err = boot.Run()
	if err == nil || !strings.Contains(err.Error(), "boot: connect postgres:") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunWithTelemetryEndpointDown(t *testing.T) {
	pg := support.Postgres(t)
	rd := support.Redis(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port

	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("DATABASE_URL", pg.DSN)
	t.Setenv("REDIS_ENDPOINT", rd.Endpoint)
	t.Setenv("API_KEY", "boot-test-api-key-1234")
	t.Setenv("GOOGLE_CLIENT_ID", "boot-test-google-client-id")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	t.Setenv("NEW_RELIC_LICENSE_KEY", "boot-test-license-key-16")

	err = boot.Run()
	if err == nil || !strings.Contains(err.Error(), "server exited:") {
		t.Fatalf("unexpected error: %v", err)
	}
}
