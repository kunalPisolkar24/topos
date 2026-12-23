package inference_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	inferenceservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/inference"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

var testUserID = uuid.MustParse("11111111-1111-1111-1111-111111111111")

type fakeStream struct {
	events []*inferencev1.AnalyzeDocumentEvent
	err    error
	idx    int
}

func (s *fakeStream) Recv() (*inferencev1.AnalyzeDocumentEvent, error) {
	if s.idx < len(s.events) {
		event := s.events[s.idx]
		s.idx++
		return event, nil
	}
	if s.err != nil {
		return nil, s.err
	}
	return nil, io.EOF
}

func (s *fakeStream) Close() error { return nil }

type fakeClient struct {
	detectCalled  bool
	analyzeCalled bool
	detectErr     error
	stream        *fakeStream
}

func (f *fakeClient) Detect(context.Context, *inferencev1.DetectRequest) (*inferencev1.DetectionResult, error) {
	f.detectCalled = true
	if f.detectErr != nil {
		return nil, f.detectErr
	}
	return &inferencev1.DetectionResult{ModelId: "spark"}, nil
}

func (f *fakeClient) AnalyzeDocument(context.Context, *inferencev1.AnalyzeDocumentRequest) (inferenceclient.Stream, error) {
	f.analyzeCalled = true
	return f.stream, nil
}

type fakeGate struct {
	checkErr error
	checked  int
	charged  int
}

func (g *fakeGate) Check(context.Context, uuid.UUID) error { g.checked++; return g.checkErr }
func (g *fakeGate) Charge(context.Context, uuid.UUID)      { g.charged++ }

func startedEvent() *inferencev1.AnalyzeDocumentEvent {
	return &inferencev1.AnalyzeDocumentEvent{Event: &inferencev1.AnalyzeDocumentEvent_Started{Started: &inferencev1.AnalyzeDocumentStarted{TotalChars: 5, TotalChunks: 1}}}
}

func resultEvent() *inferencev1.AnalyzeDocumentEvent {
	return &inferencev1.AnalyzeDocumentEvent{Event: &inferencev1.AnalyzeDocumentEvent_Result{Result: &inferencev1.DetectionResult{ModelId: "spark"}}}
}

func TestDetectGateAndCharge(t *testing.T) {
	ctx := context.Background()
	req := &inferencev1.DetectRequest{Text: "hello", ModelId: "spark"}

	t.Run("gate refusal skips downstream", func(t *testing.T) {
		client := &fakeClient{}
		gate := &fakeGate{checkErr: errors.New("exhausted")}
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: gate})
		if _, err := svc.Detect(ctx, testUserID, req); err == nil {
			t.Fatal("Detect error = nil, want gate error")
		}
		if client.detectCalled || gate.charged != 0 {
			t.Fatalf("detectCalled=%v charged=%d", client.detectCalled, gate.charged)
		}
	})

	t.Run("success charges once", func(t *testing.T) {
		client := &fakeClient{}
		gate := &fakeGate{}
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: gate})
		if _, err := svc.Detect(ctx, testUserID, req); err != nil {
			t.Fatalf("Detect: %v", err)
		}
		if gate.checked != 1 || gate.charged != 1 {
			t.Fatalf("checked=%d charged=%d, want 1/1", gate.checked, gate.charged)
		}
	})

	t.Run("downstream error does not charge", func(t *testing.T) {
		client := &fakeClient{detectErr: connect.NewError(connect.CodeUnavailable, errors.New("down"))}
		gate := &fakeGate{}
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: gate})
		if _, err := svc.Detect(ctx, testUserID, req); err == nil {
			t.Fatal("Detect error = nil, want downstream error")
		}
		if gate.charged != 0 {
			t.Fatalf("charged = %d, want 0", gate.charged)
		}
	})

	t.Run("nil gate passes through", func(t *testing.T) {
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: &fakeClient{}, Gate: nil})
		if _, err := svc.Detect(ctx, testUserID, req); err != nil {
			t.Fatalf("Detect: %v", err)
		}
	})
}

func TestAnalyzeDocumentChargeOnResult(t *testing.T) {
	ctx := context.Background()
	req := &inferencev1.AnalyzeDocumentRequest{Text: "hello", ModelId: "spark"}

	t.Run("result event charges exactly once before EOF", func(t *testing.T) {
		client := &fakeClient{stream: &fakeStream{events: []*inferencev1.AnalyzeDocumentEvent{startedEvent(), resultEvent(), resultEvent()}}}
		gate := &fakeGate{}
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: gate})

		stream, err := svc.AnalyzeDocument(ctx, testUserID, req)
		if err != nil {
			t.Fatalf("AnalyzeDocument: %v", err)
		}
		defer stream.Close()
		for {
			_, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatalf("Recv: %v", err)
			}
		}
		if gate.charged != 1 {
			t.Fatalf("charged = %d, want exactly 1", gate.charged)
		}
	})

	t.Run("stream error does not charge", func(t *testing.T) {
		boom := errors.New("inference blew up")
		client := &fakeClient{stream: &fakeStream{events: []*inferencev1.AnalyzeDocumentEvent{startedEvent()}, err: boom}}
		gate := &fakeGate{}
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: gate})

		stream, err := svc.AnalyzeDocument(ctx, testUserID, req)
		if err != nil {
			t.Fatalf("AnalyzeDocument: %v", err)
		}
		defer stream.Close()
		if _, err := stream.Recv(); err != nil {
			t.Fatalf("Recv started: %v", err)
		}
		if _, err := stream.Recv(); !errors.Is(err, boom) {
			t.Fatalf("Recv error = %v, want %v", err, boom)
		}
		if gate.charged != 0 {
			t.Fatalf("charged = %d, want 0", gate.charged)
		}
	})

	t.Run("gate refusal skips downstream", func(t *testing.T) {
		client := &fakeClient{}
		gate := &fakeGate{checkErr: errors.New("exhausted")}
		svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: gate})
		if _, err := svc.AnalyzeDocument(ctx, testUserID, req); err == nil {
			t.Fatal("AnalyzeDocument error = nil, want gate error")
		}
		if client.analyzeCalled {
			t.Fatal("downstream called despite gate refusal")
		}
	})
}

func TestAnalyzeDocumentNilGatePassthrough(t *testing.T) {
	client := &fakeClient{stream: &fakeStream{events: []*inferencev1.AnalyzeDocumentEvent{startedEvent(), resultEvent()}}}
	svc := inferenceservice.NewService(inferenceservice.Dependencies{Client: client, Gate: nil})

	stream, err := svc.AnalyzeDocument(context.Background(), testUserID, &inferencev1.AnalyzeDocumentRequest{Text: "x", ModelId: "spark"})
	if err != nil {
		t.Fatalf("AnalyzeDocument nil gate: %v", err)
	}
	defer stream.Close()
	count := 0
	for {
		_, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Recv: %v", err)
		}
		count++
	}
	if count != 2 {
		t.Fatalf("events = %d, want 2", count)
	}
}
