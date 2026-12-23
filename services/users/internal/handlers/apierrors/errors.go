// Package apierrors classifies domain errors onto the wire contract shared
// by the GraphQL presenter and the REST handlers: a stable code, a
// client-safe message, and the HTTP status REST answers with.
package apierrors

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

var (
	ErrUnauthenticated = errors.New("authentication failed")
	ErrUnimplemented   = errors.New("not implemented")
	ErrInvalidArgument = errors.New("invalid argument")
)

// Info is the wire shape of a classified domain error.
type Info struct {
	Code       string
	Message    string
	OAuthCode  string
	HTTPStatus int
}

// Classify maps a domain error to its wire code and safe message. Unknown
// errors collapse to INTERNAL and are logged with the original error.
func Classify(err error) Info {
	switch {
	case errors.Is(err, ErrUnauthenticated):
		return Info{Code: "UNAUTHENTICATED", Message: "authentication failed", HTTPStatus: http.StatusUnauthorized}
	case errors.Is(err, services.ErrOAuthVerification):
		return Info{Code: "UNAUTHENTICATED", Message: "authentication failed", OAuthCode: "verification_failed", HTTPStatus: http.StatusUnauthorized}
	case errors.Is(err, services.ErrInvalidCredentials),
		errors.Is(err, models.ErrInvalidToken):
		return Info{Code: "UNAUTHENTICATED", Message: "authentication failed", HTTPStatus: http.StatusUnauthorized}
	case errors.Is(err, services.ErrOAuthEmailUnverified):
		return Info{Code: "FAILED_PRECONDITION", Message: "email unverified", OAuthCode: "email_unverified", HTTPStatus: http.StatusPreconditionFailed}
	case errors.Is(err, services.ErrOAuthEmailMismatch):
		return Info{Code: "FAILED_PRECONDITION", Message: "email mismatch", OAuthCode: "email_mismatch", HTTPStatus: http.StatusPreconditionFailed}
	case errors.Is(err, services.ErrOAuthProviderLinked):
		return Info{Code: "ALREADY_EXISTS", Message: "already exists", OAuthCode: "provider_linked", HTTPStatus: http.StatusConflict}
	case errors.Is(err, models.ErrEmailTaken), errors.Is(err, models.ErrUsernameTaken), errors.Is(err, models.ErrConflict):
		return Info{Code: "ALREADY_EXISTS", Message: "already exists", HTTPStatus: http.StatusConflict}
	case errors.Is(err, models.ErrNotFound):
		return Info{Code: "NOT_FOUND", Message: "not found", HTTPStatus: http.StatusNotFound}
	case errors.Is(err, models.ErrUnavailable):
		return Info{Code: "UNAVAILABLE", Message: "service unavailable", HTTPStatus: http.StatusServiceUnavailable}
	case errors.Is(err, ErrInvalidArgument):
		return Info{Code: "INVALID_ARGUMENT", Message: "invalid argument", HTTPStatus: http.StatusBadRequest}
	case errors.Is(err, services.ErrInvalidInput), errors.Is(err, models.ErrInvalidArgument), errors.Is(err, password.ErrTooLong):
		return Info{Code: "INVALID_ARGUMENT", Message: "invalid argument", HTTPStatus: http.StatusBadRequest}
	case errors.Is(err, ErrUnimplemented):
		return Info{Code: "UNIMPLEMENTED", Message: "not implemented", HTTPStatus: http.StatusNotImplemented}
	default:
		zap.L().Warn("handler: unexpected service error", zap.Error(err))
		return Info{Code: "INTERNAL", Message: "internal error", HTTPStatus: http.StatusInternalServerError}
	}
}

type restErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	OAuthCode string `json:"oauth_code,omitempty"`
}

// WriteREST answers err with its classified HTTP status and a JSON body.
func WriteREST(w http.ResponseWriter, err error) {
	info := Classify(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(info.HTTPStatus)
	_ = json.NewEncoder(w).Encode(restErrorBody{Code: info.Code, Message: info.Message, OAuthCode: info.OAuthCode})
}
