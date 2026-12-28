package boot_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/boot"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
)

const queueARN = "arn:aws:sqs:ap-southeast-2:000000000000:events.fifo"

var errLifecycle = errors.New("drain failed")

func setDevEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ENV_TYPE", "dev")
}

func sqsEvent(arn string) events.SQSEvent {
	return events.SQSEvent{Records: []events.SQSMessage{{
		MessageId:      "m1",
		EventSourceARN: arn,
		Body:           `{}`,
	}}}
}

func TestLambdaHandlerUnregisteredQueueFailsAllItems(t *testing.T) {
	setDevEnv(t)
	handler := boot.LambdaHandler()
	resp, err := handler(context.Background(), sqsEvent(queueARN))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 1 || resp.BatchItemFailures[0].ItemIdentifier != "m1" {
		t.Fatalf("failures = %+v, want [m1]", resp.BatchItemFailures)
	}
}

func TestLambdaHandlerEmptyBatchIsNoop(t *testing.T) {
	setDevEnv(t)
	resp, err := boot.LambdaHandler()(context.Background(), events.SQSEvent{})
	if err != nil || len(resp.BatchItemFailures) != 0 {
		t.Fatalf("empty batch = (%+v, %v)", resp, err)
	}
}

func TestLambdaHandlerReportsBootFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	if _, err := boot.LambdaHandler()(context.Background(), sqsEvent(queueARN)); err == nil {
		t.Fatal("a bad flick must fail the handler")
	}
}

func TestLambdaHandlerReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("POLL_WAIT", "30s")
	if _, err := boot.LambdaHandler()(context.Background(), sqsEvent(queueARN)); err == nil {
		t.Fatal("an invalid config must fail the handler")
	}
}

func TestRunReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", "99999")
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
	setDevEnv(t)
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
