package apierrors

import (
	"errors"

	"connectrpc.com/connect"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func Unauthenticated() error {
	return connect.NewError(connect.CodeUnauthenticated, errors.New("authentication failed"))
}

func ConnectError(err error) error {
	if err == nil {
		return nil
	}

	var code connect.Code
	var message, oauthCode string
	switch {
	case errors.Is(err, services.ErrOAuthVerification):
		code, message, oauthCode = connect.CodeUnauthenticated, "authentication failed", "verification_failed"
	case errors.Is(err, services.ErrInvalidCredentials),
		errors.Is(err, models.ErrInvalidToken):
		code, message = connect.CodeUnauthenticated, "authentication failed"
	case errors.Is(err, services.ErrOAuthEmailUnverified):
		code, message, oauthCode = connect.CodeFailedPrecondition, "email unverified", "email_unverified"
	case errors.Is(err, services.ErrOAuthEmailMismatch):
		code, message, oauthCode = connect.CodeFailedPrecondition, "email mismatch", "email_mismatch"
	case errors.Is(err, services.ErrOAuthProviderLinked):
		code, message, oauthCode = connect.CodeAlreadyExists, "already exists", "provider_linked"
	case errors.Is(err, models.ErrEmailTaken), errors.Is(err, models.ErrConflict):
		code, message = connect.CodeAlreadyExists, "already exists"
	case errors.Is(err, models.ErrNotFound):
		code, message = connect.CodeNotFound, "not found"
	case errors.Is(err, models.ErrUnavailable):
		code, message = connect.CodeUnavailable, "service unavailable"
	case errors.Is(err, services.ErrLimitExceeded):
		code, message = connect.CodeResourceExhausted, "usage limit exceeded"
	case errors.Is(err, services.ErrInvalidInput), errors.Is(err, password.ErrTooLong):
		code, message = connect.CodeInvalidArgument, "invalid argument"
	default:
		zap.L().Warn("handler: unexpected service error", zap.Error(err))
		code, message = connect.CodeInternal, "internal error"
	}
	result := connect.NewError(code, errors.New(message))
	if oauthCode != "" {
		result.Meta().Set("oauth-error", oauthCode)
	}
	return result
}

func Unimplemented() error {
	return connect.NewError(connect.CodeUnimplemented, errors.New("not implemented"))
}

// Downstream maps a downstream service error onto the wire: the code is
// preserved, the message is replaced with a generic one for that code.
// Our own usage-limit refusal is mapped through ConnectError instead.
func Downstream(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, services.ErrLimitExceeded) {
		return ConnectError(err)
	}
	code := connect.CodeOf(err)
	if code == connect.CodeUnknown {
		zap.L().Warn("handler: downstream call failed", zap.Error(err))
		code = connect.CodeUnavailable
	}
	return connect.NewError(code, errors.New(messageForCode(code)))
}

func messageForCode(code connect.Code) string {
	switch code {
	case connect.CodeCanceled:
		return "canceled"
	case connect.CodeDeadlineExceeded:
		return "deadline exceeded"
	case connect.CodeUnauthenticated:
		return "authentication failed"
	case connect.CodePermissionDenied:
		return "permission denied"
	case connect.CodeNotFound:
		return "not found"
	case connect.CodeAlreadyExists:
		return "already exists"
	case connect.CodeFailedPrecondition:
		return "failed precondition"
	case connect.CodeInvalidArgument:
		return "invalid argument"
	case connect.CodeResourceExhausted:
		return "resource exhausted"
	case connect.CodeUnavailable:
		return "service unavailable"
	case connect.CodeUnimplemented:
		return "not implemented"
	default:
		return "internal error"
	}
}
