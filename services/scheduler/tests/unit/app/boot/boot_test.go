package boot_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/app/boot"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/content"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/users"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/runner"
)

type fakePublisher struct{}

func (*fakePublisher) Publish(context.Context, jobs.Message) error { return nil }

func testRunner(url string) *runner.Runner {
	params := jobs.Parameters{
		SessionCleanupBatchLimit: 1000,
		OutboxBatchLimit:         100,
		OutboxClaimLease:         2 * time.Minute,
	}
	return runner.New(runner.Dependencies{
		Clients: jobs.Clients{
			Users: users.New(users.Dependencies{
				BaseURL:   url,
				APIKey:    "local-dev-api-key-16-chars",
				Telemetry: observability.NullTelemetry{},
			}),
			Content: content.New(content.Dependencies{
				BaseURL:   url,
				APIKey:    "local-dev-api-key-16-chars",
				Telemetry: observability.NullTelemetry{},
			}),
			Publisher: &fakePublisher{},
		},
		Registry:   jobs.NewRegistry(),
		Params:     params,
		Telemetry:  observability.NullTelemetry{},
		JobTimeout: time.Second,
	})
}

func TestNewSchedulerWithNoSpecs(t *testing.T) {
	scheduler, err := boot.NewScheduler(config.Config{}, testRunner("http://localhost:8090"))
	if err != nil {
		t.Fatal(err)
	}
	defer scheduler.Stop()
	if len(scheduler.Entries()) != 0 {
		t.Fatalf("unset specs must not register entries: %d", len(scheduler.Entries()))
	}
}

func TestNewSchedulerRejectsBadSpec(t *testing.T) {
	cfg := config.Config{SessionCleanupSpec: "not a cron spec"}
	if _, err := boot.NewScheduler(cfg, testRunner("http://localhost:8090")); err == nil {
		t.Fatal("an invalid cron spec must fail the boot")
	}
}

func TestNewSchedulerRunsConfiguredJob(t *testing.T) {
	calls := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		calls <- r.URL.Path
		_, _ = io.WriteString(w, `{"deleted":0}`)
	}))
	defer server.Close()

	cfg := config.Config{SessionCleanupSpec: "@every 1s"}
	scheduler, err := boot.NewScheduler(cfg, testRunner(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer scheduler.Stop()

	select {
	case path := <-calls:
		if path != "/api/v1/sessions/cleanup" {
			t.Fatalf("unexpected path: %s", path)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the configured job never fired")
	}
}

func setDevEnv(t *testing.T, baseURL string) {
	t.Helper()
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("USERS_BASE_URL", baseURL)
	t.Setenv("USERS_API_KEY", "local-dev-api-key-16-chars")
	t.Setenv("CONTENT_BASE_URL", baseURL)
	t.Setenv("CONTENT_API_KEY", "local-dev-api-key-16-chars")
	t.Setenv("AI_BASE_URL", baseURL)
	t.Setenv("AI_API_KEY", "local-dev-api-key-16-chars")
	t.Setenv("KAFKA_BROKERS", "localhost:9092")
}

func TestLambdaHandlerRequiresJob(t *testing.T) {
	setDevEnv(t, "http://localhost:8090")
	handler := boot.LambdaHandler()
	if err := handler(context.Background(), boot.Event{}); err == nil {
		t.Fatal("a missing job must fail")
	}
	if err := handler(context.Background(), boot.Event{Job: "unknown"}); err == nil {
		t.Fatal("an unknown job must fail")
	}
}

func TestLambdaHandlerRunsKnownJob(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = io.WriteString(w, `{"deleted":4}`)
	}))
	defer server.Close()
	setDevEnv(t, server.URL)

	handler := boot.LambdaHandler()
	if err := handler(context.Background(), boot.Event{Job: jobs.SessionCleanupName}); err != nil {
		t.Fatal(err)
	}
	if hits != 1 {
		t.Fatalf("expected one users call, got %d", hits)
	}
}

func TestLambdaHandlerRunsKnownJobWithIAMAuth(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = io.WriteString(w, `{"deleted":1}`)
	}))
	defer server.Close()
	setDevEnv(t, server.URL)
	t.Setenv("KAFKA_AUTH", "iam")
	t.Setenv("AWS_REGION", "ap-southeast-2")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")

	handler := boot.LambdaHandler()
	if err := handler(context.Background(), boot.Event{Job: jobs.SessionCleanupName}); err != nil {
		t.Fatal(err)
	}
	if hits != 1 {
		t.Fatalf("expected one users call, got %d", hits)
	}
}

func TestLambdaHandlerReportsBootFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	if err := boot.LambdaHandler()(context.Background(), boot.Event{Job: jobs.SessionCleanupName}); err == nil {
		t.Fatal("a bad flick must fail the handler")
	}
}

func TestLambdaHandlerReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("USERS_BASE_URL", "")
	if err := boot.LambdaHandler()(context.Background(), boot.Event{Job: jobs.SessionCleanupName}); err == nil {
		t.Fatal("a missing users URL must fail the handler")
	}
}

func TestLambdaHandlerReportsTelemetryFailure(t *testing.T) {
	setDevEnv(t, "http://localhost:8090")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "://bad")
	t.Setenv("NEW_RELIC_LICENSE_KEY", "unit-test-license-key-16")
	if err := boot.LambdaHandler()(context.Background(), boot.Event{Job: jobs.SessionCleanupName}); err == nil {
		t.Fatal("a bad telemetry endpoint must fail the handler")
	}
}

func TestRunReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("USERS_BASE_URL", "")
	if err := boot.Run(); err == nil {
		t.Fatal("Run must fail when the config is incomplete")
	}
}

func TestRunReportsBootFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	if err := boot.Run(); err == nil {
		t.Fatal("Run must fail on a bad flick")
	}
}

func TestRunRejectsBadCronSpec(t *testing.T) {
	setDevEnv(t, "http://localhost:8090")
	t.Setenv("SESSION_CLEANUP_SPEC", "not a spec")
	if err := boot.Run(); err == nil {
		t.Fatal("Run must fail on an invalid cron spec")
	}
}

func TestRunServesUntilTermination(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	setDevEnv(t, "http://localhost:8090")
	t.Setenv("PORT", strconv.Itoa(port))

	done := make(chan error, 1)
	go func() { done <- boot.Run() }()

	for range 100 {
		conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not drain after SIGTERM")
	}
}

func TestIsLambdaEnvironment(t *testing.T) {
	t.Setenv("AWS_LAMBDA_RUNTIME_API", "127.0.0.1:9001")
	if !boot.IsLambdaEnvironment() {
		t.Fatal("a set AWS_LAMBDA_RUNTIME_API must select Lambda mode")
	}
	t.Setenv("AWS_LAMBDA_RUNTIME_API", "")
	if boot.IsLambdaEnvironment() {
		t.Fatal("an empty AWS_LAMBDA_RUNTIME_API must select service mode")
	}
}

func TestLifecycleDrainsInOrder(t *testing.T) {
	lifecycle := boot.NewLifecycle(nil)
	var order []string
	lifecycle.Add("first", time.Second, func(context.Context) error {
		order = append(order, "first")
		return nil
	})
	lifecycle.Add("second", time.Second, func(context.Context) error {
		order = append(order, "second")
		return errors.New("logged, not fatal")
	})
	lifecycle.Drain()
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Fatalf("unexpected drain order: %v", order)
	}
}

func TestNewHTTPServer(t *testing.T) {
	srv := boot.NewHTTPServer(config.Config{Port: 9123}, http.NewServeMux())
	if srv.Addr != ":9123" {
		t.Fatalf("unexpected address: %s", srv.Addr)
	}
}
