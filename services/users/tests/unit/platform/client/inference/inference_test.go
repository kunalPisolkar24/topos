package inference_test

import (
	"context"
	"errors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/proto/inference/inferencev1connect"
)

type fakeInference struct {
	apiKey string
}

var _ inferencev1connect.InferenceServiceHandler = (*fakeInference)(nil)

func (f *fakeInference) Detect(_ context.Context, req *connect.Request[inferencev1.DetectRequest]) (*connect.Response[inferencev1.DetectionResult], error) {
	f.apiKey = req.Header().Get("x-api-key")
	if req.Msg.GetText() == "reject" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("bad text"))
	}
	return connect.NewResponse(&inferencev1.DetectionResult{ModelId: req.Msg.GetModelId(), IsAiGenerated: true}), nil
}

func (f *fakeInference) AnalyzeDocument(_ context.Context, req *connect.Request[inferencev1.AnalyzeDocumentRequest], stream *connect.ServerStream[inferencev1.AnalyzeDocumentEvent]) error {
	f.apiKey = req.Header().Get("x-api-key")
	if err := stream.Send(&inferencev1.AnalyzeDocumentEvent{Event: &inferencev1.AnalyzeDocumentEvent_Started{Started: &inferencev1.AnalyzeDocumentStarted{TotalChars: 5, TotalChunks: 1}}}); err != nil {
		return err
	}
	return stream.Send(&inferencev1.AnalyzeDocumentEvent{Event: &inferencev1.AnalyzeDocumentEvent_Result{Result: &inferencev1.DetectionResult{ModelId: req.Msg.GetModelId()}}})
}

func newFakeServer(t *testing.T, fake *fakeInference) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	path, handler := inferencev1connect.NewInferenceServiceHandler(fake)
	mux.Handle(path, handler)
	srv := httptest.NewUnstartedServer(h2c.NewHandler(mux, &http2.Server{}))
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

type downstreamCall struct {
	service, procedure, code string
}

type recordingTelemetry struct {
	observability.NullTelemetry
	downstream []downstreamCall
}

func (r *recordingTelemetry) RecordDownstream(service, procedure, code string, _ time.Duration) {
	r.downstream = append(r.downstream, downstreamCall{service: service, procedure: procedure, code: code})
}

func TestClientDetectAndStream(t *testing.T) {
	fake := &fakeInference{}
	srv := newFakeServer(t, fake)
	recorder := &recordingTelemetry{}

	client, err := inferenceclient.New(srv.URL, "inference-secret-16", 5*time.Second, recorder)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	result, err := client.Detect(ctx, &inferencev1.DetectRequest{Text: "hello", ModelId: "spark"})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if !result.GetIsAiGenerated() || fake.apiKey != "inference-secret-16" {
		t.Fatalf("unexpected result or header: %+v apiKey=%q", result, fake.apiKey)
	}

	if _, err := client.Detect(ctx, &inferencev1.DetectRequest{Text: "reject", ModelId: "spark"}); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("reject error = %v, want invalid_argument", err)
	}

	stream, err := client.AnalyzeDocument(ctx, &inferencev1.AnalyzeDocumentRequest{Text: "hello", ModelId: "flare"})
	if err != nil {
		t.Fatalf("AnalyzeDocument: %v", err)
	}
	defer stream.Close()

	var kinds []string
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Recv: %v", err)
		}
		switch event.GetEvent().(type) {
		case *inferencev1.AnalyzeDocumentEvent_Started:
			kinds = append(kinds, "started")
		case *inferencev1.AnalyzeDocumentEvent_Result:
			kinds = append(kinds, "result")
		}
	}
	if len(kinds) != 2 || kinds[0] != "started" || kinds[1] != "result" {
		t.Fatalf("stream events = %v, want [started result]", kinds)
	}
	if fake.apiKey != "inference-secret-16" {
		t.Fatalf("stream apiKey header = %q", fake.apiKey)
	}

	wantDownstream := []downstreamCall{
		{service: "inference", procedure: "Detect", code: "ok"},
		{service: "inference", procedure: "Detect", code: "invalid_argument"},
		{service: "inference", procedure: "AnalyzeDocument", code: "ok"},
	}
	if len(recorder.downstream) != len(wantDownstream) {
		t.Fatalf("downstream calls = %+v, want %+v", recorder.downstream, wantDownstream)
	}
	for i := range wantDownstream {
		if recorder.downstream[i] != wantDownstream[i] {
			t.Fatalf("downstream[%d] = %+v, want %+v", i, recorder.downstream[i], wantDownstream[i])
		}
	}
}

func TestNullClientUnavailable(t *testing.T) {
	var client inferenceclient.Client = inferenceclient.Null{}
	if _, err := client.Detect(context.Background(), &inferencev1.DetectRequest{}); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("Null.Detect error = %v, want unavailable", err)
	}
	if _, err := client.AnalyzeDocument(context.Background(), &inferencev1.AnalyzeDocumentRequest{}); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("Null.AnalyzeDocument error = %v, want unavailable", err)
	}
}

func TestAnalyzeDocumentCallError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer server.Close()

	client, err := inferenceclient.New(server.URL, "inference-secret-16", 5*time.Second, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	stream, err := client.AnalyzeDocument(context.Background(), &inferencev1.AnalyzeDocumentRequest{Text: "x", ModelId: "spark"})
	if err == nil {
		defer stream.Close()
		_, err = stream.Recv()
	}
	if err == nil {
		t.Fatal("AnalyzeDocument against 500 server succeeded, want error")
	}
}

func TestDetectTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	client, err := inferenceclient.New(server.URL, "inference-secret-16", 30*time.Millisecond, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := client.Detect(context.Background(), &inferencev1.DetectRequest{Text: "x", ModelId: "spark"}); err == nil {
		t.Fatal("Detect against slow server succeeded, want timeout error")
	}
}

func TestNewRejectsBadScheme(t *testing.T) {
	if _, err := inferenceclient.New("ftp://example.com", "key", time.Second, observability.NullTelemetry{}); err == nil {
		t.Fatal("New with ftp scheme succeeded, want error")
	}
}
