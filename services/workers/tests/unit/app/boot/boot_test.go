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

	"github.com/aws/aws-lambda-go/events"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/boot"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
)

const paymentsARN = "arn:aws:sqs:ap-southeast-2:000000000000:payment_events.fifo"

var errLifecycle = errors.New("drain failed")

func setDevEnv(t *testing.T, baseURL string) {
	t.Helper()
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("USERS_BASE_URL", baseURL)
	t.Setenv("USERS_API_KEY", "local-dev-api-key-16-chars")
	t.Setenv("PAYMENTS_QUEUE_URL", "http://localhost:9324/000000000000/payment_events.fifo")
	t.Setenv("PAYMENTS_QUEUE_ARN", paymentsARN)
}

func strPtr(s string) *string { return &s }

func sqsEvent(arn string) events.SQSEvent {
	return events.SQSEvent{Records: []events.SQSMessage{{
		MessageId:      "m1",
		EventSourceARN: arn,
		Body:           `{"data":{"id":"sub_1","status":"active"}}`,
		MessageAttributes: map[string]events.SQSMessageAttribute{
			"event_id":        {StringValue: strPtr("evt_1")},
			"event_type":      {StringValue: strPtr("subscription.created")},
			"occurred_at":     {StringValue: strPtr("2026-12-07T10:00:00Z")},
			"subscription_id": {StringValue: strPtr("sub_1")},
		},
	}}}
}

func TestLambdaHandlerProcessesKnownQueue(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`{"inserted":true}`))
	}))
	defer server.Close()
	setDevEnv(t, server.URL)

	handler := boot.LambdaHandler()
	resp, err := handler(context.Background(), sqsEvent(paymentsARN))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 0 {
		t.Fatalf("failures = %+v, want none", resp.BatchItemFailures)
	}
	if hits != 1 {
		t.Fatalf("users hits = %d, want 1", hits)
	}
}

func TestLambdaHandlerUnknownQueueFailsAllItems(t *testing.T) {
	setDevEnv(t, "http://localhost:8090")
	handler := boot.LambdaHandler()
	resp, err := handler(context.Background(), sqsEvent("arn:aws:sqs:elsewhere:unknown"))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 1 || resp.BatchItemFailures[0].ItemIdentifier != "m1" {
		t.Fatalf("failures = %+v, want [m1]", resp.BatchItemFailures)
	}
}

func TestLambdaHandlerEmptyBatchIsNoop(t *testing.T) {
	setDevEnv(t, "http://localhost:8090")
	resp, err := boot.LambdaHandler()(context.Background(), events.SQSEvent{})
	if err != nil || len(resp.BatchItemFailures) != 0 {
		t.Fatalf("empty batch = (%+v, %v)", resp, err)
	}
}

func TestLambdaHandlerReportsBootFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	if _, err := boot.LambdaHandler()(context.Background(), sqsEvent(paymentsARN)); err == nil {
		t.Fatal("a bad flick must fail the handler")
	}
}

func TestLambdaHandlerReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("USERS_BASE_URL", "")
	t.Setenv("USERS_API_KEY", "local-dev-api-key-16-chars")
	t.Setenv("PAYMENTS_QUEUE_URL", "http://localhost:9324/000000000000/payment_events.fifo")
	if _, err := boot.LambdaHandler()(context.Background(), sqsEvent(paymentsARN)); err == nil {
		t.Fatal("a missing users URL must fail the handler")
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
	t.Setenv("AWS_REGION", "ap-southeast-2")
	t.Setenv("AWS_ACCESS_KEY_ID", "x")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "x")
	t.Setenv("AWS_ENDPOINT_URL_SQS", "http://127.0.0.1:1")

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
		return errLifecycle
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
