package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

type stack struct {
	baseURL string
	http    *http.Client
}

type gqlEnvelope struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func (e gqlEnvelope) errCode() string {
	if len(e.Errors) == 0 {
		return ""
	}
	code, _ := e.Errors[0].Extensions["code"].(string)
	return code
}

func (s stack) gql(t *testing.T, query string, variables map[string]any, sessionID string) gqlEnvelope {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatalf("marshal graphql request: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, s.baseURL+"/graphql", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new graphql request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", support.TestAPIKey)
	if sessionID != "" {
		req.Header.Set("X-Session-Id", sessionID)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		t.Fatalf("graphql request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var env gqlEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatalf("decode graphql response: %v (status %d)", err, resp.StatusCode)
	}
	return env
}

func decodeData[T any](t *testing.T, env gqlEnvelope, out *T) {
	t.Helper()
	if len(env.Errors) > 0 {
		t.Fatalf("graphql errors = %+v, want success", env.Errors)
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		t.Fatalf("decode graphql data: %v", err)
	}
}

type userData struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Username  string  `json:"username"`
	Name      *string `json:"name"`
	FirstName *string `json:"firstName"`
	LastName  *string `json:"lastName"`
	AvatarURL *string `json:"avatarUrl"`
	Bio       *string `json:"bio"`
	BannerURL *string `json:"bannerUrl"`
}

func strPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s stack) me(t *testing.T, sessionID, apiKey string) (int, userData, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, s.baseURL+"/api/v1/me", nil)
	if err != nil {
		t.Fatalf("new me request: %v", err)
	}
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	if sessionID != "" {
		req.Header.Set("X-Session-Id", sessionID)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		t.Fatalf("me request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusOK {
		var user userData
		if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
			t.Fatalf("decode me response: %v", err)
		}
		return resp.StatusCode, user, ""
	}
	var body struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, userData{}, body.Code
}

func TestProbes(t *testing.T) {
	stack := newStack(t)

	for _, path := range []string{"/api/v1/health", "/api/v1/ready"} {
		resp, err := stack.http.Get(stack.baseURL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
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

const registerMutation = `mutation Register($input: RegisterInput!) { register(input: $input) { sessionId user { id email } } }`

func registerUser(t *testing.T, s stack, email string) string {
	t.Helper()
	username, _, _ := strings.Cut(email, "@")
	env := s.gql(t, registerMutation, map[string]any{
		"input": map[string]any{"email": email, "password": testPassword, "username": username, "firstName": "Ada", "lastName": "Lovelace"},
	}, "")
	var out struct {
		Register struct {
			SessionID string   `json:"sessionId"`
			User      userData `json:"user"`
		} `json:"register"`
	}
	decodeData(t, env, &out)
	if out.Register.User.Email != email {
		t.Fatalf("registered user = %+v, want email %s", out.Register.User, email)
	}
	return out.Register.SessionID
}

func TestRegisterLoginGetMeLogout(t *testing.T) {
	s := newStack(t)

	sessionID := registerUser(t, s, "ada@example.com")

	dup := s.gql(t, registerMutation, map[string]any{
		"input": map[string]any{"email": "ada@example.com", "password": testPassword, "username": "ada_other"},
	}, "")
	if dup.errCode() != "ALREADY_EXISTS" {
		t.Fatalf("duplicate register code = %q, want ALREADY_EXISTS", dup.errCode())
	}

	dupUsername := s.gql(t, registerMutation, map[string]any{
		"input": map[string]any{"email": "other@example.com", "password": testPassword, "username": "ada"},
	}, "")
	if dupUsername.errCode() != "ALREADY_EXISTS" {
		t.Fatalf("duplicate username register code = %q, want ALREADY_EXISTS", dupUsername.errCode())
	}

	badUsername := s.gql(t, registerMutation, map[string]any{
		"input": map[string]any{"email": "third@example.com", "password": testPassword, "username": "no!"},
	}, "")
	if badUsername.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("invalid username register code = %q, want INVALID_ARGUMENT", badUsername.errCode())
	}

	const loginMutation = `mutation Login($email: String!, $password: String!) { login(email: $email, password: $password) { sessionId } }`
	loginEnv := s.gql(t, loginMutation, map[string]any{"email": "ada@example.com", "password": testPassword}, "")
	var loginOut struct {
		Login struct {
			SessionID string `json:"sessionId"`
		} `json:"login"`
	}
	decodeData(t, loginEnv, &loginOut)
	if loginOut.Login.SessionID == "" {
		t.Fatal("Login returned empty session id")
	}
	loginSession := loginOut.Login.SessionID

	badLogin := s.gql(t, loginMutation, map[string]any{"email": "ada@example.com", "password": "wrong-password-here"}, "")
	if badLogin.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("bad login code = %q, want UNAUTHENTICATED", badLogin.errCode())
	}

	status, me, _ := s.me(t, loginSession, support.TestAPIKey)
	if status != http.StatusOK || me.Email != "ada@example.com" {
		t.Fatalf("GET /me = (%d, %+v)", status, me)
	}

	status, _, _ = s.me(t, loginSession, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("GET /me without api key status = %d, want 401", status)
	}

	status, _, _ = s.me(t, "", support.TestAPIKey)
	if status != http.StatusUnauthorized {
		t.Fatalf("GET /me without session status = %d, want 401", status)
	}

	sessionsEnv := s.gql(t, `query { sessions { id } }`, nil, loginSession)
	var sessionsOut struct {
		Sessions []struct {
			ID string `json:"id"`
		} `json:"sessions"`
	}
	decodeData(t, sessionsEnv, &sessionsOut)
	if len(sessionsOut.Sessions) < 2 {
		t.Fatalf("sessions = %+v, want both sessions", sessionsOut.Sessions)
	}

	logoutEnv := s.gql(t, `mutation { logout }`, nil, loginSession)
	var logoutOut struct {
		Logout bool `json:"logout"`
	}
	decodeData(t, logoutEnv, &logoutOut)
	if !logoutOut.Logout {
		t.Fatal("logout = false, want true")
	}

	status, _, _ = s.me(t, loginSession, support.TestAPIKey)
	if status != http.StatusUnauthorized {
		t.Fatalf("GET /me after logout status = %d, want 401", status)
	}
	_ = sessionID
}

func TestUpdateProfileAndLinkedAccountsRouter(t *testing.T) {
	s := newStack(t)
	sessionID := registerUser(t, s, "rename@example.com")

	listedEnv := s.gql(t, `query { linkedAccounts { provider } }`, nil, sessionID)
	var listedOut struct {
		LinkedAccounts []struct {
			Provider string `json:"provider"`
		} `json:"linkedAccounts"`
	}
	decodeData(t, listedEnv, &listedOut)
	if len(listedOut.LinkedAccounts) != 0 {
		t.Fatalf("linkedAccounts = %+v, want empty for credential user", listedOut.LinkedAccounts)
	}

	updatedEnv := s.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { name firstName lastName username avatarUrl bio bannerUrl } }`,
		map[string]any{"input": map[string]any{
			"firstName": "Grace", "lastName": "Hopper", "username": "grace_hopper",
			"avatarUrl": "https://example.com/a.png", "bio": "compiler pioneer", "bannerUrl": "https://example.com/b.png",
		}}, sessionID)
	var updatedOut struct {
		UpdateProfile userData `json:"updateProfile"`
	}
	decodeData(t, updatedEnv, &updatedOut)
	updated := updatedOut.UpdateProfile
	if strPtrValue(updated.Name) != "Grace Hopper" || strPtrValue(updated.FirstName) != "Grace" || strPtrValue(updated.LastName) != "Hopper" ||
		updated.Username != "grace_hopper" || strPtrValue(updated.AvatarURL) != "https://example.com/a.png" ||
		strPtrValue(updated.Bio) != "compiler pioneer" || strPtrValue(updated.BannerURL) != "https://example.com/b.png" {
		t.Fatalf("updated user = %+v", updated)
	}

	status, me, _ := s.me(t, sessionID, support.TestAPIKey)
	if status != http.StatusOK || strPtrValue(me.Name) != "Grace Hopper" {
		t.Fatalf("GET /me after updateProfile = (%d, %+v)", status, me)
	}

	badUpdate := s.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { id } }`,
		map[string]any{"input": map[string]any{"firstName": "", "lastName": "Hopper"}}, sessionID)
	if badUpdate.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("updateProfile empty first name code = %q, want INVALID_ARGUMENT", badUpdate.errCode())
	}

	noSessionUpdate := s.gql(t, `mutation Update($input: UpdateProfileInput!) { updateProfile(input: $input) { id } }`,
		map[string]any{"input": map[string]any{"firstName": "Grace", "lastName": "Hopper"}}, "")
	if noSessionUpdate.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("updateProfile without session code = %q, want UNAUTHENTICATED", noSessionUpdate.errCode())
	}

	linkNoSession := s.gql(t, `mutation Link($provider: OAuthProvider!, $idToken: String) { linkOAuthAccount(provider: $provider, idToken: $idToken) { provider } }`,
		map[string]any{"provider": "GOOGLE", "idToken": "tok"}, "")
	if linkNoSession.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("linkOAuthAccount without session code = %q, want UNAUTHENTICATED", linkNoSession.errCode())
	}
}
