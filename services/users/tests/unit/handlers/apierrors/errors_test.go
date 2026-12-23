package apierrors_test

import (
	"errors"
	"testing"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func TestConnectErrorMapping(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		code     connect.Code
		oauthErr string
	}{
		{"oauth verification", services.ErrOAuthVerification, connect.CodeUnauthenticated, "verification_failed"},
		{"invalid credentials", services.ErrInvalidCredentials, connect.CodeUnauthenticated, ""},
		{"invalid token", models.ErrInvalidToken, connect.CodeUnauthenticated, ""},
		{"email unverified", services.ErrOAuthEmailUnverified, connect.CodeFailedPrecondition, "email_unverified"},
		{"email mismatch", services.ErrOAuthEmailMismatch, connect.CodeFailedPrecondition, "email_mismatch"},
		{"provider linked", services.ErrOAuthProviderLinked, connect.CodeAlreadyExists, "provider_linked"},
		{"email taken", models.ErrEmailTaken, connect.CodeAlreadyExists, ""},
		{"conflict", models.ErrConflict, connect.CodeAlreadyExists, ""},
		{"not found", models.ErrNotFound, connect.CodeNotFound, ""},
		{"unavailable", models.ErrUnavailable, connect.CodeUnavailable, ""},
		{"invalid input", services.ErrInvalidInput, connect.CodeInvalidArgument, ""},
		{"password too long", password.ErrTooLong, connect.CodeInvalidArgument, ""},
		{"limit exceeded", services.ErrLimitExceeded, connect.CodeResourceExhausted, ""},
		{"unknown", errors.New("boom"), connect.CodeInternal, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := apierrors.ConnectError(tc.err)
			if connect.CodeOf(err) != tc.code {
				t.Fatalf("code = %v, want %v (err=%v)", connect.CodeOf(err), tc.code, err)
			}
			var connectErr *connect.Error
			if !errors.As(err, &connectErr) {
				t.Fatalf("not a connect error: %T", err)
			}
			if got := connectErr.Meta().Get("oauth-error"); got != tc.oauthErr {
				t.Fatalf("oauth-error meta = %q, want %q", got, tc.oauthErr)
			}
		})
	}

	if err := apierrors.ConnectError(nil); err != nil {
		t.Fatalf("ConnectError(nil) = %v, want nil", err)
	}
}

func TestDownstreamMapping(t *testing.T) {
	if err := apierrors.Downstream(nil); err != nil {
		t.Fatalf("Downstream(nil) = %v, want nil", err)
	}

	notFound := connect.NewError(connect.CodeNotFound, errors.New("chat not found"))
	if got := apierrors.Downstream(notFound); connect.CodeOf(got) != connect.CodeNotFound {
		t.Fatalf("not_found code = %v, want preserved", connect.CodeOf(got))
	}

	invalidArg := connect.NewError(connect.CodeInvalidArgument, errors.New("bad"))
	if got := apierrors.Downstream(invalidArg); connect.CodeOf(got) != connect.CodeInvalidArgument {
		t.Fatalf("invalid_argument code = %v, want preserved", connect.CodeOf(got))
	}

	if got := apierrors.Downstream(errors.New("dial refused")); connect.CodeOf(got) != connect.CodeUnavailable {
		t.Fatalf("plain error code = %v, want unavailable", connect.CodeOf(got))
	}

	if got := apierrors.Downstream(services.ErrLimitExceeded); connect.CodeOf(got) != connect.CodeResourceExhausted {
		t.Fatalf("limit code = %v, want resource_exhausted", connect.CodeOf(got))
	}
}

func TestDownstreamPreservesCodes(t *testing.T) {
	codes := []connect.Code{
		connect.CodeCanceled, connect.CodeDeadlineExceeded, connect.CodePermissionDenied,
		connect.CodeAlreadyExists, connect.CodeFailedPrecondition, connect.CodeResourceExhausted,
		connect.CodeUnavailable, connect.CodeUnimplemented, connect.CodeInternal,
		connect.CodeAborted, connect.CodeOutOfRange, connect.CodeDataLoss,
	}
	for _, code := range codes {
		err := connect.NewError(code, errors.New("downstream detail"))
		got := apierrors.Downstream(err)
		if connect.CodeOf(got) != code {
			t.Errorf("Downstream(%v) code = %v, want preserved %v", code, connect.CodeOf(got), code)
		}
		var connectErr *connect.Error
		if errors.As(got, &connectErr) && connectErr.Message() == "downstream detail" {
			t.Errorf("Downstream(%v) leaked downstream message", code)
		}
	}
}

func TestStaticErrors(t *testing.T) {
	if connect.CodeOf(apierrors.Unauthenticated()) != connect.CodeUnauthenticated {
		t.Fatalf("Unauthenticated code = %v", connect.CodeOf(apierrors.Unauthenticated()))
	}
	if connect.CodeOf(apierrors.Unimplemented()) != connect.CodeUnimplemented {
		t.Fatalf("Unimplemented code = %v", connect.CodeOf(apierrors.Unimplemented()))
	}
}
