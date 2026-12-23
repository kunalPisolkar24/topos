package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

var testUserID = uuid.MustParse("11111111-1111-1111-1111-111111111111")

func authedRequest[T any](req *connect.Request[T]) *connect.Request[T] {
	req.Header().Set("x-api-key", "test-api-key-0123456789")
	req.Header().Set("X-Session-Id", uuid.NewString())
	return req
}

type modeSessions struct {
	mode string
}

func (m modeSessions) GetSessionByID(_ context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	session := authmodels.Session{
		ID: id, UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour),
	}
	switch m.mode {
	case "revoked":
		session.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
	case "expired":
		session.ExpiresAt = time.Now().Add(-time.Hour)
	case "internal":
		return authmodels.SessionLookup{}, errors.New("db down")
	case "notfound":
		return authmodels.SessionLookup{}, models.ErrNotFound
	}
	return authmodels.SessionLookup{Session: session}, nil
}

type recordingTelemetry struct {
	observability.NullTelemetry
	authRefusals []string
}

func (r *recordingTelemetry) RecordAuthRefusal(reason string) {
	r.authRefusals = append(r.authRefusals, reason)
}

type stubUserHandler struct{}

func (stubUserHandler) GetMe(context.Context, *connect.Request[userv1.GetMeRequest]) (*connect.Response[userv1.User], error) {
	return connect.NewResponse(&userv1.User{Id: testUserID.String()}), nil
}

func (stubUserHandler) GetUsage(context.Context, *connect.Request[userv1.GetUsageRequest]) (*connect.Response[userv1.Usage], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) Logout(context.Context, *connect.Request[userv1.LogoutRequest]) (*connect.Response[emptypb.Empty], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) LogoutAll(context.Context, *connect.Request[userv1.LogoutAllRequest]) (*connect.Response[emptypb.Empty], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) ListSessions(context.Context, *connect.Request[userv1.ListSessionsRequest]) (*connect.Response[userv1.ListSessionsResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) RevokeSession(context.Context, *connect.Request[userv1.RevokeSessionRequest]) (*connect.Response[emptypb.Empty], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) Cleanup(context.Context, *connect.Request[userv1.CleanupRequest]) (*connect.Response[userv1.CleanupResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) UpdateProfile(context.Context, *connect.Request[userv1.UpdateProfileRequest]) (*connect.Response[userv1.User], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) ListLinkedAccounts(context.Context, *connect.Request[userv1.ListLinkedAccountsRequest]) (*connect.Response[userv1.ListLinkedAccountsResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func (stubUserHandler) LinkOAuthAccount(context.Context, *connect.Request[userv1.LinkOAuthAccountRequest]) (*connect.Response[userv1.ListLinkedAccountsResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unused"))
}

func TestSessionInterceptorModes(t *testing.T) {
	cases := []struct {
		name        string
		mode        string
		wantCode    connect.Code
		ok          bool
		wantRefusal bool
	}{
		{"valid", "valid", connect.Code(0), true, false},
		{"revoked", "revoked", connect.CodeUnauthenticated, false, true},
		{"expired", "expired", connect.CodeUnauthenticated, false, true},
		{"notfound", "notfound", connect.CodeUnauthenticated, false, true},
		{"internal", "internal", connect.CodeInternal, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &recordingTelemetry{}
			interceptors := connect.WithInterceptors(
				auth.NewAPIKeyInterceptor("test-api-key-0123456789", observability.NullTelemetry{}),
				auth.NewUserAuthInterceptor(modeSessions{mode: tc.mode}, recorder),
			)
			path, handler := userconnect.NewUserServiceHandler(stubUserHandler{}, interceptors)
			mux := http.NewServeMux()
			mux.Handle(path, handler)
			server := httptest.NewServer(mux)
			defer server.Close()

			client := userconnect.NewUserServiceClient(server.Client(), server.URL)
			req := connect.NewRequest(&userv1.GetMeRequest{})
			req.Header().Set("x-api-key", "test-api-key-0123456789")
			req.Header().Set("X-Session-Id", uuid.NewString())
			_, err := client.GetMe(context.Background(), req)
			if tc.ok {
				if err != nil {
					t.Fatalf("GetMe: %v", err)
				}
			} else if connect.CodeOf(err) != tc.wantCode {
				t.Fatalf("GetMe code = %v, want %v (err=%v)", connect.CodeOf(err), tc.wantCode, err)
			}
			wantRefusals := 0
			if tc.wantRefusal {
				wantRefusals = 1
			}
			if len(recorder.authRefusals) != wantRefusals {
				t.Fatalf("auth refusals = %v, want %d session refusals", recorder.authRefusals, wantRefusals)
			}
		})
	}
}

func TestSessionInterceptorNilLookup(t *testing.T) {
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor("test-api-key-0123456789", observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(nil, observability.NullTelemetry{}),
	)
	path, handler := userconnect.NewUserServiceHandler(stubUserHandler{}, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	client := userconnect.NewUserServiceClient(server.Client(), server.URL)
	req := connect.NewRequest(&userv1.GetMeRequest{})
	req.Header().Set("x-api-key", "test-api-key-0123456789")
	req.Header().Set("X-Session-Id", uuid.NewString())
	if _, err := client.GetMe(context.Background(), req); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("nil lookup GetMe error = %v, want unauthenticated", err)
	}
}

func TestSessionInterceptorProtectsProfileProcedures(t *testing.T) {
	build := func(t *testing.T, mode string) userconnect.UserServiceClient {
		t.Helper()
		interceptors := connect.WithInterceptors(
			auth.NewAPIKeyInterceptor("test-api-key-0123456789", observability.NullTelemetry{}),
			auth.NewUserAuthInterceptor(modeSessions{mode: mode}, observability.NullTelemetry{}),
		)
		path, handler := userconnect.NewUserServiceHandler(stubUserHandler{}, interceptors)
		mux := http.NewServeMux()
		mux.Handle(path, handler)
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		return userconnect.NewUserServiceClient(server.Client(), server.URL)
	}
	revoked := build(t, "revoked")
	if _, err := revoked.UpdateProfile(context.Background(), authedRequest(connect.NewRequest(&userv1.UpdateProfileRequest{}))); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("UpdateProfile with revoked session error = %v, want unauthenticated", err)
	}
	if _, err := revoked.ListLinkedAccounts(context.Background(), authedRequest(connect.NewRequest(&userv1.ListLinkedAccountsRequest{}))); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("ListLinkedAccounts with revoked session error = %v, want unauthenticated", err)
	}
	if _, err := revoked.LinkOAuthAccount(context.Background(), authedRequest(connect.NewRequest(&userv1.LinkOAuthAccountRequest{}))); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("LinkOAuthAccount with revoked session error = %v, want unauthenticated", err)
	}

	valid := build(t, "valid")
	if _, err := valid.UpdateProfile(context.Background(), authedRequest(connect.NewRequest(&userv1.UpdateProfileRequest{}))); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("UpdateProfile with valid session error = %v, want stub unimplemented", err)
	}
	if _, err := valid.ListLinkedAccounts(context.Background(), authedRequest(connect.NewRequest(&userv1.ListLinkedAccountsRequest{}))); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("ListLinkedAccounts with valid session error = %v, want stub unimplemented", err)
	}
	if _, err := valid.LinkOAuthAccount(context.Background(), authedRequest(connect.NewRequest(&userv1.LinkOAuthAccountRequest{}))); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("LinkOAuthAccount with valid session error = %v, want stub unimplemented", err)
	}
}

func TestStreamingInterceptorsPassThrough(t *testing.T) {
	apiKeyInterceptor := auth.NewAPIKeyStreamingInterceptor("k", observability.NullTelemetry{})

	clientCalled := false
	clientNext := connect.StreamingClientFunc(func(context.Context, connect.Spec) connect.StreamingClientConn {
		clientCalled = true
		return fakeConn{}
	})
	_ = apiKeyInterceptor.WrapStreamingClient(clientNext)(context.Background(), connect.Spec{Procedure: "/x/Y"})
	if !clientCalled {
		t.Fatal("api-key WrapStreamingClient did not delegate")
	}

	unaryNext := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) { return nil, nil })
	if _, err := apiKeyInterceptor.WrapUnary(unaryNext)(context.Background(), connect.NewRequest(&userv1.GetMeRequest{})); err != nil {
		t.Fatalf("api-key WrapUnary delegate: %v", err)
	}

	sessionInterceptor := auth.NewUserAuthStreamingInterceptor(modeSessions{mode: "valid"}, observability.NullTelemetry{})
	clientCalled = false
	_ = sessionInterceptor.WrapStreamingClient(clientNext)(context.Background(), connect.Spec{Procedure: "/x/Y"})
	if !clientCalled {
		t.Fatal("session WrapStreamingClient did not delegate")
	}
	if _, err := sessionInterceptor.WrapUnary(unaryNext)(context.Background(), connect.NewRequest(&userv1.GetMeRequest{})); err != nil {
		t.Fatalf("session WrapUnary delegate: %v", err)
	}
}

type fakeConn struct{}

func (fakeConn) Spec() connect.Spec         { return connect.Spec{Procedure: "/x/Y"} }
func (fakeConn) Peer() connect.Peer         { return connect.Peer{} }
func (fakeConn) Receive(any) error          { return nil }
func (fakeConn) RequestHeader() http.Header { return http.Header{} }
func (fakeConn) Send(any) error             { return nil }
func (fakeConn) ResponseHeader() http.Header {
	return http.Header{}
}
func (fakeConn) ResponseTrailer() http.Header { return http.Header{} }
func (fakeConn) CloseRequest() error          { return nil }
func (fakeConn) CloseResponse() error         { return nil }

var _ connect.StreamingClientConn = fakeConn{}
