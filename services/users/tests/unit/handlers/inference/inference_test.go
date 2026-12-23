package inference_test

import (
	"context"
	"errors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"go.uber.org/zap"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	inferencehandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	cachelimiter "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	inferenceclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	inferenceservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/inference"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
	inferenceconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/inference/usersv1connect"
)

const testAPIKey = "users-inbound-key-16"

var (
	testUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

type fakeSessions struct{}

func (fakeSessions) GetSessionByID(_ context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	if id != testSessionID {
		return authmodels.SessionLookup{}, models.ErrNotFound
	}
	return authmodels.SessionLookup{Session: authmodels.Session{UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour)}}, nil
}

type allowLimiter struct{}

func (allowLimiter) Consume(_ context.Context, _, _ string, limit int) (cachelimiter.Decision, error) {
	return cachelimiter.Decision{Allowed: true, Limit: limit, Remaining: limit, ResetAfter: time.Minute}, nil
}

type fakeStream struct {
	events   []*inferencev1.AnalyzeDocumentEvent
	idx      int
	errAfter error
}

func (s *fakeStream) Recv() (*inferencev1.AnalyzeDocumentEvent, error) {
	if s.idx >= len(s.events) {
		if s.errAfter != nil {
			return nil, s.errAfter
		}
		return nil, io.EOF
	}
	event := s.events[s.idx]
	s.idx++
	return event, nil
}

func (s *fakeStream) Close() error { return nil }

type fakeInferenceClient struct {
	called    bool
	streamErr error
}

func (f *fakeInferenceClient) Detect(context.Context, *inferencev1.DetectRequest) (*inferencev1.DetectionResult, error) {
	f.called = true
	return &inferencev1.DetectionResult{ModelId: "spark", IsAiGenerated: true}, nil
}

func (f *fakeInferenceClient) AnalyzeDocument(context.Context, *inferencev1.AnalyzeDocumentRequest) (inferenceclient.Stream, error) {
	f.called = true
	return &fakeStream{errAfter: f.streamErr, events: []*inferencev1.AnalyzeDocumentEvent{
		{Event: &inferencev1.AnalyzeDocumentEvent_Started{Started: &inferencev1.AnalyzeDocumentStarted{TotalChars: 5, TotalChunks: 1}}},
		{Event: &inferencev1.AnalyzeDocumentEvent_Result{Result: &inferencev1.DetectionResult{ModelId: "spark"}}},
	}}, nil
}

type fakeGate struct {
	checkErr error
	checked  int
	charged  int
}

func (g *fakeGate) Check(context.Context, uuid.UUID) error { g.checked++; return g.checkErr }
func (g *fakeGate) Charge(context.Context, uuid.UUID)      { g.charged++ }

func newClient(t *testing.T, downstream *fakeInferenceClient, gate *fakeGate) inferenceconnect.InferenceServiceClient {
	t.Helper()
	var serviceGate inferenceservice.UsageGate
	if gate != nil {
		serviceGate = gate
	}
	handler := inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: inferenceservice.NewService(inferenceservice.Dependencies{Client: downstream, Gate: serviceGate})})
	limiter := ratelimit.NewRateLimiter(allowLimiter{}, ratelimit.Limits{Read: 100, Write: 100}, zap.NewNop(), observability.NullTelemetry{})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewAPIKeyStreamingInterceptor(testAPIKey, observability.NullTelemetry{}),
		client.NewClientInfoInterceptor(),
		client.NewClientInfoStreamingInterceptor(),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		auth.NewUserAuthStreamingInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		limiter.Unary(),
		limiter.Streaming(),
	)
	path, h := inferenceconnect.NewInferenceServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return inferenceconnect.NewInferenceServiceClient(srv.Client(), srv.URL)
}

func detectRequest(apiKey string, sessionID uuid.UUID) *connect.Request[inferencev1.DetectRequest] {
	req := connect.NewRequest(&inferencev1.DetectRequest{Text: "hello", ModelId: "spark"})
	if apiKey != "" {
		req.Header().Set("x-api-key", apiKey)
	}
	if sessionID != uuid.Nil {
		req.Header().Set("X-Session-Id", sessionID.String())
	}
	return req
}

func analyzeRequest(apiKey string, sessionID uuid.UUID) *connect.Request[inferencev1.AnalyzeDocumentRequest] {
	req := connect.NewRequest(&inferencev1.AnalyzeDocumentRequest{Text: "hello", ModelId: "spark"})
	if apiKey != "" {
		req.Header().Set("x-api-key", apiKey)
	}
	if sessionID != uuid.Nil {
		req.Header().Set("X-Session-Id", sessionID.String())
	}
	return req
}

func collectStream(stream *connect.ServerStreamForClient[inferencev1.AnalyzeDocumentEvent]) ([]string, error) {
	var kinds []string
	for stream.Receive() {
		switch stream.Msg().GetEvent().(type) {
		case *inferencev1.AnalyzeDocumentEvent_Started:
			kinds = append(kinds, "started")
		case *inferencev1.AnalyzeDocumentEvent_Result:
			kinds = append(kinds, "result")
		}
	}
	return kinds, stream.Err()
}

func TestInferenceHandlerStreamingOverHTTP1(t *testing.T) {
	downstream := &fakeInferenceClient{}
	client := newClient(t, downstream, nil)
	ctx := context.Background()

	// Unary Detect with valid credentials.
	resp, err := client.Detect(ctx, detectRequest(testAPIKey, testSessionID))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if !resp.Msg.GetIsAiGenerated() {
		t.Fatalf("unexpected Detect result: %+v", resp.Msg)
	}

	// Streaming AnalyzeDocument with valid credentials over HTTP/1.1.
	stream, err := client.AnalyzeDocument(ctx, analyzeRequest(testAPIKey, testSessionID))
	if err != nil {
		t.Fatalf("AnalyzeDocument: %v", err)
	}
	kinds, err := collectStream(stream)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if len(kinds) != 2 || kinds[0] != "started" || kinds[1] != "result" {
		t.Fatalf("stream events = %v, want [started result]", kinds)
	}

	// Missing API key: streaming interceptor must refuse before downstream.
	downstream.called = false
	stream, err = client.AnalyzeDocument(ctx, analyzeRequest("", testSessionID))
	if err == nil {
		_, err = collectStream(stream)
	}
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("missing api key stream error = %v, want unauthenticated", err)
	}
	if downstream.called {
		t.Fatal("downstream called despite missing api key")
	}

	// Unknown session: refusal must happen before downstream too.
	unknownSession := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	stream, err = client.AnalyzeDocument(ctx, analyzeRequest(testAPIKey, unknownSession))
	if err == nil {
		_, err = collectStream(stream)
	}
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("unknown session stream error = %v, want unauthenticated", err)
	}
	if downstream.called {
		t.Fatal("downstream called despite unknown session")
	}

	// Unknown session on unary Detect is refused as well.
	if _, err := client.Detect(ctx, detectRequest(testAPIKey, unknownSession)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("unknown session Detect error = %v, want unauthenticated", err)
	}
}

type denyLimiter struct{}

func (denyLimiter) Consume(_ context.Context, _, _ string, limit int) (cachelimiter.Decision, error) {
	return cachelimiter.Decision{Allowed: false, Limit: limit, Remaining: 0, RetryAfter: time.Minute, ResetAfter: 0}, nil
}

type recordingTelemetry struct {
	observability.NullTelemetry
	rateLimitRefusals []string
}

func (r *recordingTelemetry) RecordRateLimitRefusal(scope string) {
	r.rateLimitRefusals = append(r.rateLimitRefusals, scope)
}

func TestStreamingRateLimitRefusal(t *testing.T) {
	downstream := &fakeInferenceClient{}
	recorder := &recordingTelemetry{}
	rateLimiter := ratelimit.NewRateLimiter(denyLimiter{}, ratelimit.Limits{Read: 100, Write: 100}, zap.NewNop(), recorder)
	handler := inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: inferenceservice.NewService(inferenceservice.Dependencies{Client: downstream, Gate: nil})})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewAPIKeyStreamingInterceptor(testAPIKey, observability.NullTelemetry{}),
		client.NewClientInfoStreamingInterceptor(),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		auth.NewUserAuthStreamingInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		rateLimiter.Unary(),
		rateLimiter.Streaming(),
	)
	path, h := inferenceconnect.NewInferenceServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	server := httptest.NewServer(mux)
	defer server.Close()

	client := inferenceconnect.NewInferenceServiceClient(server.Client(), server.URL)
	stream, err := client.AnalyzeDocument(context.Background(), analyzeRequest(testAPIKey, testSessionID))
	if err == nil {
		_, err = collectStream(stream)
	}
	if connect.CodeOf(err) != connect.CodeResourceExhausted {
		t.Fatalf("stream error = %v, want resource_exhausted", err)
	}
	if downstream.called {
		t.Fatal("downstream called despite rate-limit refusal")
	}
	if len(recorder.rateLimitRefusals) != 1 || recorder.rateLimitRefusals[0] != "write" {
		t.Fatalf("rate limit refusals = %v, want [write]", recorder.rateLimitRefusals)
	}
}

func TestInferenceHandlerUsageExhausted(t *testing.T) {
	downstream := &fakeInferenceClient{}
	gate := &fakeGate{checkErr: services.ErrLimitExceeded}
	client := newClient(t, downstream, gate)
	ctx := context.Background()

	if _, err := client.Detect(ctx, detectRequest(testAPIKey, testSessionID)); connect.CodeOf(err) != connect.CodeResourceExhausted {
		t.Fatalf("Detect error = %v, want resource_exhausted", err)
	}
	if downstream.called {
		t.Fatal("downstream Detect called despite exhausted usage")
	}

	stream, err := client.AnalyzeDocument(ctx, analyzeRequest(testAPIKey, testSessionID))
	if err == nil {
		_, err = collectStream(stream)
	}
	if connect.CodeOf(err) != connect.CodeResourceExhausted {
		t.Fatalf("AnalyzeDocument error = %v, want resource_exhausted", err)
	}
	if downstream.called {
		t.Fatal("downstream AnalyzeDocument called despite exhausted usage")
	}
	if gate.charged != 0 {
		t.Fatalf("charged = %d, want 0", gate.charged)
	}
}

func TestNilInferenceServiceUnimplemented(t *testing.T) {
	handler := inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: nil})
	ctx := context.Background()
	if _, err := handler.Detect(ctx, connect.NewRequest(&inferencev1.DetectRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Detect error = %v, want unimplemented", err)
	}
	stream := (*connect.ServerStream[inferencev1.AnalyzeDocumentEvent])(nil)
	if err := handler.AnalyzeDocument(ctx, connect.NewRequest(&inferencev1.AnalyzeDocumentRequest{}), stream); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("AnalyzeDocument error = %v, want unimplemented", err)
	}
}

func TestAnalyzeDocumentStreamError(t *testing.T) {
	downstream := &fakeInferenceClient{streamErr: connect.NewError(connect.CodeUnavailable, errors.New("inference down"))}
	client := newClient(t, downstream, nil)

	stream, err := client.AnalyzeDocument(context.Background(), analyzeRequest(testAPIKey, testSessionID))
	if err != nil {
		t.Fatalf("AnalyzeDocument call: %v", err)
	}
	_, err = collectStream(stream)
	if connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("stream error = %v, want unavailable preserved", err)
	}
}

func TestStreamingRateLimitIPIdentity(t *testing.T) {
	downstream := &fakeInferenceClient{}
	recorder := &recordingTelemetry{}
	rateLimiter := ratelimit.NewRateLimiter(denyLimiter{}, ratelimit.Limits{Read: 100, Write: 100}, zap.NewNop(), recorder)
	handler := inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: inferenceservice.NewService(inferenceservice.Dependencies{Client: downstream, Gate: nil})})
	// No session interceptor: identity must fall back to the client IP.
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyStreamingInterceptor(testAPIKey, observability.NullTelemetry{}),
		rateLimiter.Streaming(),
	)
	path, h := inferenceconnect.NewInferenceServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	server := httptest.NewServer(mux)
	defer server.Close()

	client := inferenceconnect.NewInferenceServiceClient(server.Client(), server.URL)
	req := analyzeRequest(testAPIKey, testSessionID)
	req.Header().Set("X-Client-IP", "203.0.113.7")
	stream, err := client.AnalyzeDocument(context.Background(), req)
	if err == nil {
		_, err = collectStream(stream)
	}
	if connect.CodeOf(err) != connect.CodeResourceExhausted {
		t.Fatalf("stream error = %v, want resource_exhausted", err)
	}
	// Second refusal exercises the log-suppression window in the gate.
	stream, err = client.AnalyzeDocument(context.Background(), req)
	if err == nil {
		_, err = collectStream(stream)
	}
	if connect.CodeOf(err) != connect.CodeResourceExhausted {
		t.Fatalf("second stream error = %v, want resource_exhausted", err)
	}
	if len(recorder.rateLimitRefusals) != 2 {
		t.Fatalf("refusals = %v, want 2 recorded", recorder.rateLimitRefusals)
	}
}

type errLimiter struct{}

func (errLimiter) Consume(context.Context, string, string, int) (cachelimiter.Decision, error) {
	return cachelimiter.Decision{}, errors.New("redis down")
}

func TestUnaryRateLimitFailsOpen(t *testing.T) {
	downstream := &fakeInferenceClient{}
	rateLimiter := ratelimit.NewRateLimiter(errLimiter{}, ratelimit.Limits{Read: 100, Write: 100}, zap.NewNop(), observability.NullTelemetry{})
	handler := inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: inferenceservice.NewService(inferenceservice.Dependencies{Client: downstream, Gate: nil})})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
		rateLimiter.Unary(),
	)
	path, h := inferenceconnect.NewInferenceServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	server := httptest.NewServer(mux)
	defer server.Close()

	client := inferenceconnect.NewInferenceServiceClient(server.Client(), server.URL)
	resp, err := client.Detect(context.Background(), detectRequest(testAPIKey, testSessionID))
	if err != nil {
		t.Fatalf("Detect with failing limiter: %v (want fail-open success)", err)
	}
	if !resp.Msg.GetIsAiGenerated() || !downstream.called {
		t.Fatalf("resp = %+v called=%v, want downstream reached", resp.Msg, downstream.called)
	}
}

func TestRateLimitStreamingPassThroughs(t *testing.T) {
	streaming := ratelimit.NewRateLimiter(allowLimiter{}, ratelimit.Limits{Read: 10, Write: 10}, zap.NewNop(), observability.NullTelemetry{}).Streaming()

	clientCalled := false
	clientNext := connect.StreamingClientFunc(func(context.Context, connect.Spec) connect.StreamingClientConn {
		clientCalled = true
		return fakeClientConn{}
	})
	_ = streaming.WrapStreamingClient(clientNext)(context.Background(), connect.Spec{Procedure: "/x/Y"})
	if !clientCalled {
		t.Fatal("rate-limit WrapStreamingClient did not delegate")
	}

	unaryNext := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) { return nil, nil })
	if _, err := streaming.WrapUnary(unaryNext)(context.Background(), connect.NewRequest(&inferencev1.DetectRequest{})); err != nil {
		t.Fatalf("rate-limit WrapUnary delegate: %v", err)
	}
}

type fakeClientConn struct{}

func (fakeClientConn) Spec() connect.Spec         { return connect.Spec{Procedure: "/x/Y"} }
func (fakeClientConn) Peer() connect.Peer         { return connect.Peer{} }
func (fakeClientConn) Send(any) error             { return nil }
func (fakeClientConn) RequestHeader() http.Header { return http.Header{} }
func (fakeClientConn) CloseRequest() error        { return nil }
func (fakeClientConn) Receive(any) error          { return nil }
func (fakeClientConn) ResponseHeader() http.Header {
	return http.Header{}
}
func (fakeClientConn) ResponseTrailer() http.Header { return http.Header{} }
func (fakeClientConn) CloseResponse() error         { return nil }

var _ connect.StreamingClientConn = fakeClientConn{}

func TestDirectUnauthenticatedBranches(t *testing.T) {
	handler := inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: inferenceservice.NewService(inferenceservice.Dependencies{Client: &fakeInferenceClient{}, Gate: nil})})
	ctx := context.Background()
	if _, err := handler.Detect(ctx, connect.NewRequest(&inferencev1.DetectRequest{Text: "x", ModelId: "spark"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("Detect without user error = %v, want unauthenticated", err)
	}
}
