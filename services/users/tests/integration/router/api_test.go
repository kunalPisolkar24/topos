package router_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"connectrpc.com/connect"

	authv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth"
	authconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth/usersv1connect"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

type stack struct {
	baseURL string
	http    *http.Client
}

func (s stack) auth() authconnect.AuthServiceClient {
	return authconnect.NewAuthServiceClient(s.http, s.baseURL)
}

func (s stack) users() userconnect.UserServiceClient {
	return userconnect.NewUserServiceClient(s.http, s.baseURL)
}

func withAuth[T any](req *connect.Request[T], sessionID string) *connect.Request[T] {
	req.Header().Set("x-api-key", support.TestAPIKey)
	if sessionID != "" {
		req.Header().Set("X-Session-Id", sessionID)
	}
	return req
}

func TestProbes(t *testing.T) {
	stack := newStack(t)

	for _, path := range []string{"/api/v1/health", "/api/v1/ready"} {
		resp, err := stack.http.Get(stack.baseURL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, resp.StatusCode)
		}
	}
}

func newStack(t *testing.T) stack {
	t.Helper()
	s := support.NewStack(t)
	return stack{baseURL: s.BaseURL, http: http.DefaultClient}
}

const testPassword = "correct-horse-battery-staple-1"

func registerUser(t *testing.T, s stack, email string) string {
	t.Helper()
	username, _, _ := strings.Cut(email, "@")
	req := connect.NewRequest(&authv1.RegisterRequest{Email: email, Password: testPassword, Username: username, FirstName: "Ada", LastName: "Lovelace"})
	req.Header().Set("x-api-key", support.TestAPIKey)
	resp, err := s.auth().Register(context.Background(), req)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if resp.Msg.GetUser().GetEmail() != email {
		t.Fatalf("registered user = %+v, want email %s", resp.Msg.GetUser(), email)
	}
	return resp.Msg.GetSessionId()
}

func TestRegisterLoginGetMeLogout(t *testing.T) {
	s := newStack(t)
	ctx := context.Background()

	sessionID := registerUser(t, s, "ada@example.com")

	dupReq := connect.NewRequest(&authv1.RegisterRequest{Email: "ada@example.com", Password: testPassword, Username: "ada_other"})
	dupReq.Header().Set("x-api-key", support.TestAPIKey)
	if _, err := s.auth().Register(ctx, dupReq); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("duplicate Register error = %v, want already_exists", err)
	}

	dupUsernameReq := connect.NewRequest(&authv1.RegisterRequest{Email: "other@example.com", Password: testPassword, Username: "ada"})
	dupUsernameReq.Header().Set("x-api-key", support.TestAPIKey)
	if _, err := s.auth().Register(ctx, dupUsernameReq); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("duplicate username Register error = %v, want already_exists", err)
	}

	badUsernameReq := connect.NewRequest(&authv1.RegisterRequest{Email: "third@example.com", Password: testPassword, Username: "no!"})
	badUsernameReq.Header().Set("x-api-key", support.TestAPIKey)
	if _, err := s.auth().Register(ctx, badUsernameReq); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid username Register error = %v, want invalid_argument", err)
	}

	loginReq := connect.NewRequest(&authv1.LoginRequest{Email: "ada@example.com", Password: testPassword})
	loginReq.Header().Set("x-api-key", support.TestAPIKey)
	loginResp, err := s.auth().Login(ctx, loginReq)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if loginResp.Msg.GetSessionId() == "" {
		t.Fatal("Login returned empty session id")
	}

	badReq := connect.NewRequest(&authv1.LoginRequest{Email: "ada@example.com", Password: "wrong-password-here"})
	badReq.Header().Set("x-api-key", support.TestAPIKey)
	if _, err := s.auth().Login(ctx, badReq); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("bad Login error = %v, want unauthenticated", err)
	}

	meReq := withAuth(connect.NewRequest(&userv1.GetMeRequest{}), loginResp.Msg.GetSessionId())
	meResp, err := s.users().GetMe(ctx, meReq)
	if err != nil || meResp.Msg.GetEmail() != "ada@example.com" {
		t.Fatalf("GetMe = (%+v, %v)", meResp.Msg, err)
	}

	noKey := connect.NewRequest(&userv1.GetMeRequest{})
	noKey.Header().Set("X-Session-Id", loginResp.Msg.GetSessionId())
	if _, err := s.users().GetMe(ctx, noKey); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe without api key error = %v, want unauthenticated", err)
	}

	if _, err := s.users().GetMe(ctx, withAuth(connect.NewRequest(&userv1.GetMeRequest{}), "")); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe without session error = %v, want unauthenticated", err)
	}

	sessionsReq := withAuth(connect.NewRequest(&userv1.ListSessionsRequest{}), loginResp.Msg.GetSessionId())
	sessionsResp, err := s.users().ListSessions(ctx, sessionsReq)
	if err != nil || len(sessionsResp.Msg.GetSessions()) < 2 {
		t.Fatalf("ListSessions = (%+v, %v), want both sessions", sessionsResp.Msg, err)
	}

	logoutReq := withAuth(connect.NewRequest(&userv1.LogoutRequest{}), loginResp.Msg.GetSessionId())
	if _, err := s.users().Logout(ctx, logoutReq); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := s.users().GetMe(ctx, meReq); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetMe after logout error = %v, want unauthenticated", err)
	}
	_ = sessionID
}

func TestUpdateProfileAndLinkedAccountsRouter(t *testing.T) {
	s := newStack(t)
	ctx := context.Background()
	sessionID := registerUser(t, s, "rename@example.com")

	listed, err := s.users().ListLinkedAccounts(ctx, withAuth(connect.NewRequest(&userv1.ListLinkedAccountsRequest{}), sessionID))
	if err != nil || len(listed.Msg.GetAccounts()) != 0 {
		t.Fatalf("ListLinkedAccounts = (%+v, %v), want empty for credential user", listed.Msg, err)
	}

	updated, err := s.users().UpdateProfile(ctx, withAuth(connect.NewRequest(&userv1.UpdateProfileRequest{
		FirstName: "Grace", LastName: "Hopper", Username: "grace_hopper",
		AvatarUrl: "https://example.com/a.png", Bio: "compiler pioneer", BannerUrl: "https://example.com/b.png",
	}), sessionID))
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.Msg.GetName() != "Grace Hopper" || updated.Msg.GetFirstName() != "Grace" || updated.Msg.GetLastName() != "Hopper" ||
		updated.Msg.GetUsername() != "grace_hopper" || updated.Msg.GetAvatarUrl() != "https://example.com/a.png" ||
		updated.Msg.GetBio() != "compiler pioneer" || updated.Msg.GetBannerUrl() != "https://example.com/b.png" {
		t.Fatalf("updated user = %+v", updated.Msg)
	}

	meResp, err := s.users().GetMe(ctx, withAuth(connect.NewRequest(&userv1.GetMeRequest{}), sessionID))
	if err != nil || meResp.Msg.GetName() != "Grace Hopper" {
		t.Fatalf("GetMe after UpdateProfile = (%+v, %v)", meResp.Msg, err)
	}

	badUpdate := withAuth(connect.NewRequest(&userv1.UpdateProfileRequest{FirstName: "", LastName: "Hopper"}), sessionID)
	if _, err := s.users().UpdateProfile(ctx, badUpdate); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("UpdateProfile empty first name error = %v, want invalid_argument", err)
	}

	if _, err := s.users().UpdateProfile(ctx, withAuth(connect.NewRequest(&userv1.UpdateProfileRequest{FirstName: "Grace", LastName: "Hopper"}), "")); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("UpdateProfile without session error = %v, want unauthenticated", err)
	}

	linkReq := withAuth(connect.NewRequest(&userv1.LinkOAuthAccountRequest{
		Provider: userv1.OAuthProvider_OAUTH_PROVIDER_GOOGLE,
		Proof:    &userv1.LinkOAuthAccountRequest_IdToken{IdToken: "tok"},
	}), "")
	if _, err := s.users().LinkOAuthAccount(ctx, linkReq); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("LinkOAuthAccount without session error = %v, want unauthenticated", err)
	}
}
