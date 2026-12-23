package inference_test

import (
	"context"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"io"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"

	inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

// TestInferenceClientAgainstPythonServer exercises the connect gRPC-protocol
// client against a real grpcio server. It is opt-in: set INFERENCE_SPIKE_URL
// (and INFERENCE_SPIKE_API_KEY) to a running Python InferenceService.
func TestInferenceClientAgainstPythonServer(t *testing.T) {
	baseURL := os.Getenv("INFERENCE_SPIKE_URL")
	if baseURL == "" {
		t.Skip("INFERENCE_SPIKE_URL not set")
	}
	apiKey := os.Getenv("INFERENCE_SPIKE_API_KEY")

	client, err := inferenceclient.New(baseURL, apiKey, 10*time.Second, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	result, err := client.Detect(ctx, &inferencev1.DetectRequest{Text: "hello world", ModelId: "spark"})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if result.GetModelId() != "spark" || !result.GetIsAiGenerated() {
		t.Fatalf("unexpected Detect result: %+v", result)
	}

	stream, err := client.AnalyzeDocument(ctx, &inferencev1.AnalyzeDocumentRequest{Text: "hello world", ModelId: "spark"})
	if err != nil {
		t.Fatalf("AnalyzeDocument: %v", err)
	}
	defer stream.Close()

	var kinds []string
	for {
		event, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("stream Recv: %v", err)
		}
		switch event.GetEvent().(type) {
		case *inferencev1.AnalyzeDocumentEvent_Started:
			kinds = append(kinds, "started")
		case *inferencev1.AnalyzeDocumentEvent_Progress:
			kinds = append(kinds, "progress")
		case *inferencev1.AnalyzeDocumentEvent_Result:
			kinds = append(kinds, "result")
		}
	}
	want := []string{"started", "progress", "result"}
	if len(kinds) != len(want) {
		t.Fatalf("stream events = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("stream events = %v, want %v", kinds, want)
		}
	}

	wrongKey, err := inferenceclient.New(baseURL, "wrong-key-0123456789", 10*time.Second, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New wrong-key: %v", err)
	}
	if _, err := wrongKey.Detect(ctx, &inferencev1.DetectRequest{Text: "x", ModelId: "spark"}); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("wrong key error = %v, want unauthenticated", err)
	}
}
