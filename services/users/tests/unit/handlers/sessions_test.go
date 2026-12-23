package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	sessionshandler "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/sessions"
)

func TestSessionHeaderBranches(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	registered := register(t, stack, "refresh@example.com")

	if me := stack.me(t, "not-a-uuid"); me.Status != http.StatusUnauthorized {
		t.Fatalf("GET /me malformed session status = %d, want 401", me.Status)
	}
	if me := stack.me(t, uuid.NewString()); me.Status != http.StatusUnauthorized {
		t.Fatalf("GET /me unknown session status = %d, want 401", me.Status)
	}
	if me := stack.me(t, registered.SessionID); me.Status != http.StatusOK {
		t.Fatalf("GET /me valid status = %d, want 200", me.Status)
	}
}
func TestLogoutInvalidatorFailureStillSucceeds(t *testing.T) {
	stack := newStack(t, fakeVerifier{})
	registered := register(t, stack, "inv@example.com")
	stack.invalidator.err = errors.New("cache down")

	env := stack.gql(t, `mutation { logoutAll }`, nil, registered.SessionID)
	var out struct {
		LogoutAll bool `json:"logoutAll"`
	}
	decodeData(t, env, &out)
	if !out.LogoutAll {
		t.Fatal("logoutAll = false, want true despite failing invalidator")
	}
}

func TestCleanupWithoutServiceIsUnimplemented(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	sessionshandler.NewREST(nil).Cleanup(c)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("cleanup without service status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}
