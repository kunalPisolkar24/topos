package apierrors_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func TestClassifyMapping(t *testing.T) {
	cases := []struct {
		name      string
		err       error
		code      string
		status    int
		oauthCode string
	}{
		{"unauthenticated sentinel", apierrors.ErrUnauthenticated, "UNAUTHENTICATED", 401, ""},
		{"oauth verification", services.ErrOAuthVerification, "UNAUTHENTICATED", 401, "verification_failed"},
		{"invalid credentials", services.ErrInvalidCredentials, "UNAUTHENTICATED", 401, ""},
		{"invalid token", models.ErrInvalidToken, "UNAUTHENTICATED", 401, ""},
		{"email unverified", services.ErrOAuthEmailUnverified, "FAILED_PRECONDITION", 412, "email_unverified"},
		{"email mismatch", services.ErrOAuthEmailMismatch, "FAILED_PRECONDITION", 412, "email_mismatch"},
		{"provider linked", services.ErrOAuthProviderLinked, "ALREADY_EXISTS", 409, "provider_linked"},
		{"email taken", models.ErrEmailTaken, "ALREADY_EXISTS", 409, ""},
		{"conflict", models.ErrConflict, "ALREADY_EXISTS", 409, ""},
		{"not found", models.ErrNotFound, "NOT_FOUND", 404, ""},
		{"unavailable", models.ErrUnavailable, "UNAVAILABLE", 503, ""},
		{"invalid input", services.ErrInvalidInput, "INVALID_ARGUMENT", 400, ""},
		{"password too long", password.ErrTooLong, "INVALID_ARGUMENT", 400, ""},
		{"invalid argument sentinel", apierrors.ErrInvalidArgument, "INVALID_ARGUMENT", 400, ""},
		{"unimplemented sentinel", apierrors.ErrUnimplemented, "UNIMPLEMENTED", 501, ""},
		{"unknown", errors.New("boom"), "INTERNAL", 500, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := apierrors.Classify(tc.err)
			if info.Code != tc.code || info.HTTPStatus != tc.status || info.OAuthCode != tc.oauthCode {
				t.Fatalf("Classify(%v) = %+v, want %s/%d/%q", tc.err, info, tc.code, tc.status, tc.oauthCode)
			}
		})
	}
}

func TestWriteREST(t *testing.T) {
	rec := httptest.NewRecorder()
	apierrors.WriteREST(rec, services.ErrOAuthEmailMismatch)

	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("status = %d, want 412", rec.Code)
	}
	var body struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		OAuthCode string `json:"oauth_code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Code != "FAILED_PRECONDITION" || body.Message != "email mismatch" || body.OAuthCode != "email_mismatch" {
		t.Fatalf("body = %+v", body)
	}
}
