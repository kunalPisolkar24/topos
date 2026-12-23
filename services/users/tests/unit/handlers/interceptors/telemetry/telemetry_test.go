package telemetry_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"

	telemetryintercept "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/telemetry"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	inferencev1 "github.com/kunalPisolkar24/detectAI/services/users/proto/inference"
)

type rpcRecord struct {
	procedure string
	code      observability.RPCStatus
}

type fakeTelemetry struct {
	observability.NullTelemetry
	rpc      []rpcRecord
	statuses []observability.RPCStatus
}

func (f *fakeTelemetry) TrackRPC(ctx context.Context, _ string) (context.Context, func(observability.RPCStatus)) {
	return ctx, func(status observability.RPCStatus) {
		f.statuses = append(f.statuses, status)
	}
}

func (f *fakeTelemetry) RecordRPC(procedure string, code observability.RPCStatus, _ time.Duration) {
	f.rpc = append(f.rpc, rpcRecord{procedure: procedure, code: code})
}

type fakeConn struct {
	spec connect.Spec
}

func (c fakeConn) Spec() connect.Spec           { return c.spec }
func (c fakeConn) Peer() connect.Peer           { return connect.Peer{} }
func (c fakeConn) Receive(any) error            { return nil }
func (c fakeConn) RequestHeader() http.Header   { return http.Header{} }
func (c fakeConn) Send(any) error               { return nil }
func (c fakeConn) ResponseHeader() http.Header  { return http.Header{} }
func (c fakeConn) ResponseTrailer() http.Header { return http.Header{} }
func (c fakeConn) CloseRequest() error          { return nil }
func (c fakeConn) CloseResponse() error         { return nil }

var _ connect.StreamingHandlerConn = fakeConn{}

func TestUnaryInterceptorRecordsOutcome(t *testing.T) {
	fake := &fakeTelemetry{}
	interceptor := telemetryintercept.NewTelemetryInterceptor(fake)
	req := connect.NewRequest(&inferencev1.DetectRequest{})

	okNext := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&inferencev1.DetectionResult{}), nil
	})
	if _, err := interceptor(okNext)(context.Background(), req); err != nil {
		t.Fatalf("ok call: %v", err)
	}

	failNext := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("missing"))
	})
	if _, err := interceptor(failNext)(context.Background(), req); err == nil {
		t.Fatal("expected error")
	}

	if len(fake.rpc) != 2 || fake.rpc[0].code != observability.RPCStatusOK || fake.rpc[1].code != observability.RPCStatus("not_found") {
		t.Fatalf("recorded rpc = %+v", fake.rpc)
	}
	if len(fake.statuses) != 2 || fake.statuses[0] != observability.RPCStatusOK || fake.statuses[1] != observability.RPCStatus("not_found") {
		t.Fatalf("span statuses = %+v", fake.statuses)
	}
}

func TestUnaryInterceptorRecordsPanicAndRepanics(t *testing.T) {
	fake := &fakeTelemetry{}
	interceptor := telemetryintercept.NewTelemetryInterceptor(fake)
	req := connect.NewRequest(&inferencev1.DetectRequest{})

	panicking := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		panic("kaboom")
	})

	defer func() {
		if recovered := recover(); recovered != "kaboom" {
			t.Fatalf("recovered = %v, want kaboom re-panicked", recovered)
		}
		if len(fake.rpc) != 1 || fake.rpc[0].code != observability.RPCStatusInternal {
			t.Fatalf("recorded rpc = %+v, want one internal", fake.rpc)
		}
	}()
	_, _ = interceptor(panicking)(context.Background(), req)
	t.Fatal("expected panic to propagate")
}

func TestStreamingInterceptorRecordsOutcome(t *testing.T) {
	fake := &fakeTelemetry{}
	interceptor := telemetryintercept.NewTelemetryStreamingInterceptor(fake)
	conn := fakeConn{spec: connect.Spec{Procedure: "/users.v1.InferenceService/AnalyzeDocument"}}

	next := connect.StreamingHandlerFunc(func(context.Context, connect.StreamingHandlerConn) error {
		return connect.NewError(connect.CodeUnavailable, errors.New("down"))
	})
	wrapped := interceptor.(interface {
		WrapStreamingHandler(connect.StreamingHandlerFunc) connect.StreamingHandlerFunc
	}).WrapStreamingHandler(next)

	if err := wrapped(context.Background(), conn); err == nil {
		t.Fatal("expected error")
	}
	if len(fake.rpc) != 1 || fake.rpc[0].procedure != "/users.v1.InferenceService/AnalyzeDocument" || fake.rpc[0].code != observability.RPCStatus("unavailable") {
		t.Fatalf("recorded rpc = %+v", fake.rpc)
	}
}

func TestStreamingInterceptorPanicRepanics(t *testing.T) {
	fake := &fakeTelemetry{}
	interceptor := telemetryintercept.NewTelemetryStreamingInterceptor(fake)
	conn := fakeConn{spec: connect.Spec{Procedure: "/users.v1.InferenceService/AnalyzeDocument"}}

	next := connect.StreamingHandlerFunc(func(context.Context, connect.StreamingHandlerConn) error {
		panic("stream boom")
	})
	wrapped := interceptor.(interface {
		WrapStreamingHandler(connect.StreamingHandlerFunc) connect.StreamingHandlerFunc
	}).WrapStreamingHandler(next)

	defer func() {
		if recovered := recover(); recovered != "stream boom" {
			t.Fatalf("recovered = %v, want stream boom", recovered)
		}
		if len(fake.rpc) != 1 || fake.rpc[0].code != observability.RPCStatusInternal {
			t.Fatalf("recorded rpc = %+v, want one internal", fake.rpc)
		}
	}()
	_ = wrapped(context.Background(), conn)
	t.Fatal("expected panic to propagate")
}

func TestNilTelemetryFallsBackToNull(t *testing.T) {
	interceptor := telemetryintercept.NewTelemetryInterceptor(nil)
	req := connect.NewRequest(&inferencev1.DetectRequest{})
	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&inferencev1.DetectionResult{}), nil
	})
	if _, err := interceptor(next)(context.Background(), req); err != nil {
		t.Fatalf("nil telemetry interceptor: %v", err)
	}
	if got := telemetryintercept.NewTelemetryStreamingInterceptor(nil); got == nil {
		t.Fatal("streaming interceptor with nil telemetry returned nil")
	}
}

func TestStreamingInterceptorClientAndUnaryPassThrough(t *testing.T) {
	interceptor := telemetryintercept.NewTelemetryStreamingInterceptor(&fakeTelemetry{})

	clientCalled := false
	clientNext := connect.StreamingClientFunc(func(context.Context, connect.Spec) connect.StreamingClientConn {
		clientCalled = true
		return fakeConn{}
	})
	conn := interceptor.WrapStreamingClient(clientNext)(context.Background(), connect.Spec{Procedure: "/x/Y"})
	if conn == nil || !clientCalled {
		t.Fatalf("WrapStreamingClient did not delegate (called=%v)", clientCalled)
	}

	unaryNext := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) { return nil, nil })
	if _, err := interceptor.WrapUnary(unaryNext)(context.Background(), connect.NewRequest(&inferencev1.DetectRequest{})); err != nil {
		t.Fatalf("WrapUnary delegate: %v", err)
	}
}
