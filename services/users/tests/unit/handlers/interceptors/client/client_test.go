package client_test

import (
	"context"
	"net/http"
	"testing"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/client"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
)

func headerWith(pairs ...string) http.Header {
	header := http.Header{}
	for i := 0; i+1 < len(pairs); i += 2 {
		header.Set(pairs[i], pairs[i+1])
	}
	return header
}

func TestIPFromBranches(t *testing.T) {
	cases := []struct {
		name   string
		header http.Header
		peer   string
		want   string
	}{
		{"custom header wins", headerWith("X-Client-IP", "9.9.9.9", "X-Forwarded-For", "1.1.1.1"), "10.0.0.1:1234", "9.9.9.9"},
		{"forwarded first hop", headerWith("X-Forwarded-For", "1.1.1.1, 2.2.2.2"), "10.0.0.1:1234", "1.1.1.1"},
		{"real ip", headerWith("X-Real-IP", "3.3.3.3"), "10.0.0.1:1234", "3.3.3.3"},
		{"peer host port", http.Header{}, "5.5.5.5:9999", "5.5.5.5"},
		{"peer bare", http.Header{}, "5.5.5.5", "5.5.5.5"},
		{"empty", http.Header{}, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := client.IPFrom(tc.header, tc.peer); got != tc.want {
				t.Fatalf("IPFrom = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClientIPViaRequest(t *testing.T) {
	req := connect.NewRequest(&userv1.GetMeRequest{})
	req.Header().Set("X-Client-IP", "7.7.7.7")
	if got := client.ClientIP(req); got != "7.7.7.7" {
		t.Fatalf("ClientIP = %q, want 7.7.7.7", got)
	}
}

func TestClientInfoFromEmptyContext(t *testing.T) {
	if got := client.ClientInfoFrom(context.Background()); got != (authmodels.ClientInfo{}) {
		t.Fatalf("ClientInfoFrom(empty) = %+v, want zero", got)
	}
}

type fakeConn struct {
	header http.Header
	peer   connect.Peer
}

func (c fakeConn) Spec() connect.Spec {
	return connect.Spec{Procedure: "/users.v1.InferenceService/Detect"}
}
func (c fakeConn) Peer() connect.Peer         { return c.peer }
func (c fakeConn) Receive(any) error          { return nil }
func (c fakeConn) RequestHeader() http.Header { return c.header }
func (c fakeConn) Send(any) error             { return nil }
func (c fakeConn) ResponseHeader() http.Header {
	return http.Header{}
}
func (c fakeConn) ResponseTrailer() http.Header { return http.Header{} }

var _ connect.StreamingHandlerConn = fakeConn{}

func TestStreamingClientInfoInterceptor(t *testing.T) {
	header := headerWith(
		"User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/126.0.0.0 Safari/537.36",
		"X-Client-IP", "8.8.8.8",
	)
	conn := fakeConn{header: header, peer: connect.Peer{Addr: "10.0.0.1:443"}}

	var captured authmodels.ClientInfo
	next := connect.StreamingHandlerFunc(func(ctx context.Context, _ connect.StreamingHandlerConn) error {
		captured = client.ClientInfoFrom(ctx)
		return nil
	})
	interceptor := client.NewClientInfoStreamingInterceptor()
	wrapped := interceptor.(interface {
		WrapStreamingHandler(connect.StreamingHandlerFunc) connect.StreamingHandlerFunc
	}).WrapStreamingHandler(next)

	if err := wrapped(context.Background(), conn); err != nil {
		t.Fatalf("streaming interceptor: %v", err)
	}
	if captured.IPAddress.String() != "8.8.8.8" {
		t.Fatalf("client IP = %v, want 8.8.8.8", captured.IPAddress)
	}
	if captured.UserAgent == "" {
		t.Fatal("user agent was not captured")
	}
}

func TestStreamingClientInfoPassThroughs(t *testing.T) {
	interceptor := client.NewClientInfoStreamingInterceptor()

	clientCalled := false
	clientNext := connect.StreamingClientFunc(func(context.Context, connect.Spec) connect.StreamingClientConn {
		clientCalled = true
		return fakeClientConn{}
	})
	_ = interceptor.WrapStreamingClient(clientNext)(context.Background(), connect.Spec{Procedure: "/x/Y"})
	if !clientCalled {
		t.Fatal("client-info WrapStreamingClient did not delegate")
	}

	unaryNext := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) { return nil, nil })
	if _, err := interceptor.WrapUnary(unaryNext)(context.Background(), connect.NewRequest(&userv1.GetMeRequest{})); err != nil {
		t.Fatalf("client-info WrapUnary delegate: %v", err)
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
