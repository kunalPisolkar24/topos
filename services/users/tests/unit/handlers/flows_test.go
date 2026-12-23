package handlers_test

import (
	"errors"
	"net/http"
	"testing"
)

func TestGraphQLAndRESTFlows(t *testing.T) {
	stack := newStack(t, fakeVerifier{})

	registered := register(t, stack, "ada@example.com")
	if registered.User.Email != "ada@example.com" || registered.SessionID == "" {
		t.Fatalf("registered = %+v", registered)
	}

	loginEnv := stack.gql(t, loginMutation, map[string]any{"email": "ada@example.com", "password": "correct-horse-1"}, "")
	var loginOut struct {
		Login authPayloadData `json:"login"`
	}
	decodeData(t, loginEnv, &loginOut)
	loginSession := loginOut.Login.SessionID

	me := stack.me(t, loginSession)
	if me.Status != http.StatusOK || me.User.Email != "ada@example.com" || strPtrValue(me.User.FirstName) != "Ada" {
		t.Fatalf("GET /me = (%d, %+v, code=%s)", me.Status, me.User, me.Code)
	}

	sessionsEnv := stack.gql(t, `query { sessions { id current } }`, nil, loginSession)
	var sessionsOut struct {
		Sessions []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"sessions"`
	}
	decodeData(t, sessionsEnv, &sessionsOut)
	if len(sessionsOut.Sessions) != 2 {
		t.Fatalf("sessions = %+v, want 2 sessions", sessionsOut.Sessions)
	}
	current := 0
	for _, session := range sessionsOut.Sessions {
		if session.Current {
			current++
		}
	}
	if current != 1 {
		t.Fatalf("current sessions = %d, want exactly 1", current)
	}

	revokeEnv := stack.gql(t, `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
		map[string]any{"id": registered.SessionID}, loginSession)
	var revokeOut struct {
		Revoked bool `json:"revokeSession"`
	}
	decodeData(t, revokeEnv, &revokeOut)
	if !revokeOut.Revoked {
		t.Fatal("revokeSession = false, want true")
	}

	badRevokeEnv := stack.gql(t, `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
		map[string]any{"id": "not-a-uuid"}, loginSession)
	if badRevokeEnv.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("RevokeSession bad id code = %q, want INVALID_ARGUMENT", badRevokeEnv.errCode())
	}

	status, code, _ := stack.cleanup(t, 10)
	if status != http.StatusOK {
		t.Fatalf("Cleanup status = %d code=%s, want 200", status, code)
	}

	allEnv := stack.gql(t, `mutation { logoutAll }`, nil, loginSession)
	var allOut struct {
		LogoutAll bool `json:"logoutAll"`
	}
	decodeData(t, allEnv, &allOut)

	if me := stack.me(t, loginSession); me.Status != http.StatusUnauthorized || me.Code != "UNAUTHENTICATED" {
		t.Fatalf("GET /me after LogoutAll = (%d, %s), want 401 UNAUTHENTICATED", me.Status, me.Code)
	}

	logoutEnv := stack.gql(t, `mutation { logout }`, nil, registered.SessionID)
	if logoutEnv.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("Logout of revoked session code = %q, want UNAUTHENTICATED", logoutEnv.errCode())
	}
}
func TestHandlerErrorBranches(t *testing.T) {
	boom := errors.New("store down")

	t.Run("getme generic error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err1@example.com")
		stack.store.getUserErr = boom
		if me := stack.me(t, registered.SessionID); me.Status != http.StatusInternalServerError || me.Code != "INTERNAL" {
			t.Fatalf("GET /me error = (%d, %s), want 500 INTERNAL", me.Status, me.Code)
		}
	})

	t.Run("logout revoke error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err2@example.com")
		stack.store.revokeErr = boom
		env := stack.gql(t, `mutation { logout }`, nil, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("logout code = %q, want INTERNAL", env.errCode())
		}
	})

	t.Run("list sessions error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "err3@example.com")
		stack.store.listErr = boom
		env := stack.gql(t, `query { sessions { id } }`, nil, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("sessions code = %q, want INTERNAL", env.errCode())
		}
	})

	t.Run("cleanup error is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		stack.store.cleanupErr = boom
		status, code, _ := stack.cleanup(t, 5)
		if status != http.StatusInternalServerError || code != "INTERNAL" {
			t.Fatalf("Cleanup error = (%d, %s), want 500 INTERNAL", status, code)
		}
	})
}

func TestHandlerServiceErrorBranches(t *testing.T) {
	boom := errors.New("store down")

	t.Run("revoke session failure is internal", func(t *testing.T) {
		stack := newStack(t, fakeVerifier{})
		registered := register(t, stack, "reverr@example.com")
		stack.store.revokeErr = boom
		env := stack.gql(t, `mutation Revoke($id: ID!) { revokeSession(sessionId: $id) }`,
			map[string]any{"id": registered.SessionID}, registered.SessionID)
		if env.errCode() != "INTERNAL" {
			t.Fatalf("revokeSession code = %q, want INTERNAL", env.errCode())
		}
	})
}
