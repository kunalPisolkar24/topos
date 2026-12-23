package observability_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
)

type downstreamCall struct {
	service, procedure, code string
}

type downstreamRecorder struct {
	observability.NullTelemetry
	downstream []downstreamCall
}

func (r *downstreamRecorder) RecordDownstream(service, procedure, code string, _ time.Duration) {
	r.downstream = append(r.downstream, downstreamCall{service: service, procedure: procedure, code: code})
}

type fakeClientConn struct {
	receiveErr error
}

func (c *fakeClientConn) Spec() connect.Spec {
	return connect.Spec{Procedure: "/users.v1.PaymentWorkerService/Sweep"}
}
func (c *fakeClientConn) Peer() connect.Peer         { return connect.Peer{Addr: "127.0.0.1:8090"} }
func (c *fakeClientConn) Send(any) error             { return nil }
func (c *fakeClientConn) RequestHeader() http.Header { return http.Header{} }
func (c *fakeClientConn) CloseRequest() error        { return nil }
func (c *fakeClientConn) Receive(any) error          { return c.receiveErr }
func (c *fakeClientConn) ResponseHeader() http.Header {
	return http.Header{}
}
func (c *fakeClientConn) ResponseTrailer() http.Header { return http.Header{} }
func (c *fakeClientConn) CloseResponse() error         { return nil }

var _ connect.StreamingClientConn = (*fakeClientConn)(nil)

func TestDownstreamInterceptorUnaryRecords(t *testing.T) {
	recorder := &downstreamRecorder{}
	interceptor := observability.NewDownstreamClientInterceptor(recorder, "paddle")

	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	})
	req := connect.NewRequest(&userv1.GetMeRequest{})
	if _, err := interceptor.WrapUnary(next)(context.Background(), req); err == nil {
		t.Fatal("expected downstream error")
	}
	if len(recorder.downstream) != 1 || recorder.downstream[0] != (downstreamCall{service: "paddle", procedure: "", code: "unavailable"}) {
		t.Fatalf("downstream = %+v, want one unavailable call", recorder.downstream)
	}
}

func TestDownstreamInterceptorStreamingRecordsOnEOF(t *testing.T) {
	recorder := &downstreamRecorder{}
	interceptor := observability.NewDownstreamClientInterceptor(recorder, "inference")

	next := connect.StreamingClientFunc(func(context.Context, connect.Spec) connect.StreamingClientConn {
		return &fakeClientConn{receiveErr: io.EOF}
	})
	spec := connect.Spec{Procedure: "/inference.v1.InferenceService/AnalyzeDocument"}
	conn := interceptor.WrapStreamingClient(next)(context.Background(), spec)

	_ = conn.Spec()
	_ = conn.Peer()
	_ = conn.Send(struct{}{})
	_ = conn.RequestHeader()
	_ = conn.CloseRequest()
	_ = conn.ResponseHeader()
	_ = conn.ResponseTrailer()
	if err := conn.Receive(struct{}{}); !errors.Is(err, io.EOF) {
		t.Fatalf("Receive error = %v, want EOF", err)
	}
	if err := conn.CloseResponse(); err != nil {
		t.Fatalf("CloseResponse: %v", err)
	}

	if len(recorder.downstream) != 1 || recorder.downstream[0] != (downstreamCall{service: "inference", procedure: "AnalyzeDocument", code: "ok"}) {
		t.Fatalf("downstream = %+v, want one ok AnalyzeDocument", recorder.downstream)
	}
}

func TestDownstreamInterceptorStreamingPassThroughs(t *testing.T) {
	recorder := &downstreamRecorder{}
	interceptor := observability.NewDownstreamClientInterceptor(recorder, "inference")

	handler := connect.StreamingHandlerFunc(func(context.Context, connect.StreamingHandlerConn) error { return nil })
	if got := interceptor.WrapStreamingHandler(handler); got == nil {
		t.Fatal("WrapStreamingHandler returned nil")
	}
	unaryProbe := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) { return nil, nil })
	if interceptor.WrapUnary(unaryProbe) == nil {
		t.Fatal("WrapUnary returned nil")
	}
}
