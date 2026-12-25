package boot_test

import (
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/content/internal/app/boot"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func TestRunReportsServerFailure(t *testing.T) {
	mongo := support.Mongo(t)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	port := listener.Addr().(*net.TCPAddr).Port

	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("MONGO_URI", mongo.URI)
	t.Setenv("MONGO_DATABASE", "boot_test")
	t.Setenv("REDIS_ENDPOINT", "redis://127.0.0.1:1")
	t.Setenv("API_KEY", "boot-test-api-key-1234")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	err = boot.Run()
	if err == nil || !strings.Contains(err.Error(), "server exited:") {
		t.Fatalf("unexpected error: %v", err)
	}
}
