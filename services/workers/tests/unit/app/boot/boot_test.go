package boot_test

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/boot"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
)

var errLifecycle = errors.New("drain failed")

func setDevEnv(t *testing.T) {
	t.Helper()
	downstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(req.URL.Path, "/ai/summary"):
			_, _ = w.Write([]byte(`{"summary":"Generated summary."}`))
		case strings.Contains(req.URL.Path, "/posts/"):
			_, _ = w.Write([]byte(`{"id":"post-1","title":"Hello","body":"Body text","tags":["go"],"summary":"Stored summary.","summary_status":"COMPLETED","created_at":"2026-12-27T10:00:00Z","updated_at":"2026-12-27T10:00:00Z"}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(downstream.Close)
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("KAFKA_BROKERS", "localhost:9092")
	t.Setenv("CONTENT_BASE_URL", downstream.URL)
	t.Setenv("CONTENT_API_KEY", "content-api-key-0123456789")
	t.Setenv("AI_BASE_URL", downstream.URL)
	t.Setenv("AI_API_KEY", "ai-api-key-0123456789abcde")
}

func kafkaEvent(topic string, partition int64, offset int64) events.KafkaEvent {
	return events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		topic + "-" + strconv.FormatInt(partition, 10): {{
			Topic:     topic,
			Partition: partition,
			Offset:    offset,
			Key:       base64.StdEncoding.EncodeToString([]byte("post-1")),
			Value:     base64.StdEncoding.EncodeToString([]byte(`{}`)),
			Headers: []map[string]events.JSONNumberBytes{
				{"outbox_id": []byte("evt-1")},
				{"event_type": []byte("post.created")},
				{"aggregate_id": []byte("post-1")},
			},
		}},
	}}
}

func TestLambdaHandlerProcessesKnownTopic(t *testing.T) {
	setDevEnv(t)
	resp, err := boot.LambdaHandler()(context.Background(), kafkaEvent("posts", 0, 7))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 0 {
		t.Fatalf("failures = %+v, want none", resp.BatchItemFailures)
	}
}

func interactedKafkaEvent() events.KafkaEvent {
	return events.KafkaEvent{Records: map[string][]events.KafkaRecord{
		"user-interacted-0": {{
			Topic:     "user-interacted",
			Partition: 0,
			Offset:    3,
			Key:       base64.StdEncoding.EncodeToString([]byte("user-1")),
			Value:     base64.StdEncoding.EncodeToString([]byte(`{"userId":"user-1","postId":"post-1","kind":"like"}`)),
			Headers: []map[string]events.JSONNumberBytes{
				{"outbox_id": []byte("evt-2")},
				{"event_type": []byte("user.interacted")},
				{"aggregate_id": []byte("user-1")},
			},
		}},
	}}
}

func TestLambdaHandlerProcessesUserInteractedTopic(t *testing.T) {
	setDevEnv(t)
	resp, err := boot.LambdaHandler()(context.Background(), interactedKafkaEvent())
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 0 {
		t.Fatalf("failures = %+v, want none", resp.BatchItemFailures)
	}
}

func TestLambdaHandlerUnknownTopicFailsPartition(t *testing.T) {
	setDevEnv(t)
	resp, err := boot.LambdaHandler()(context.Background(), kafkaEvent("unknown", 2, 11))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 1 {
		t.Fatalf("failures = %+v, want one entry", resp.BatchItemFailures)
	}
	failure := resp.BatchItemFailures[0].ItemIdentifier
	if failure.Partition != "unknown-2" || failure.Offset != 11 {
		t.Fatalf("failure = %+v, want unknown-2 @ 11", failure)
	}
}

func TestLambdaHandlerWithIAMAuth(t *testing.T) {
	setDevEnv(t)
	t.Setenv("KAFKA_AUTH", "iam")
	t.Setenv("AWS_REGION", "ap-southeast-2")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIDEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	// The dev plane dotenv may carry a profile-less config; force env credentials only.
	t.Setenv("AWS_PROFILE", "")
	resp, err := boot.LambdaHandler()(context.Background(), kafkaEvent("posts", 0, 3))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.BatchItemFailures) != 0 {
		t.Fatalf("failures = %+v, want none", resp.BatchItemFailures)
	}
}

func TestLambdaHandlerEmptyBatchIsNoop(t *testing.T) {
	setDevEnv(t)
	resp, err := boot.LambdaHandler()(context.Background(), events.KafkaEvent{})
	if err != nil || len(resp.BatchItemFailures) != 0 {
		t.Fatalf("empty batch = (%+v, %v)", resp, err)
	}
}

func TestLambdaHandlerReportsBootFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	if _, err := boot.LambdaHandler()(context.Background(), kafkaEvent("posts", 0, 1)); err == nil {
		t.Fatal("a bad flick must fail the handler")
	}
}

func TestLambdaHandlerReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("KAFKA_BROKERS", "localhost:9092")
	t.Setenv("KAFKA_AUTH", "oauth")
	if _, err := boot.LambdaHandler()(context.Background(), kafkaEvent("posts", 0, 1)); err == nil {
		t.Fatal("an invalid config must fail the handler")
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
