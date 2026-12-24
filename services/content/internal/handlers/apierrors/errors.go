// Package apierrors classifies domain errors onto the wire contract shared
// by the GraphQL presenter and the REST-facing handlers: a stable code, a
// client-safe message, and the HTTP status a REST answer would carry.
package apierrors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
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
	HTTPStatus int
}

// Classify maps a domain error to its wire code and safe message. Unknown
// errors collapse to INTERNAL and are logged with the original error.
func Classify(err error) Info {
	var validation *chatmodels.ValidationError
	switch {
	case errors.Is(err, ErrUnauthenticated):
		return Info{Code: "UNAUTHENTICATED", Message: "authentication failed", HTTPStatus: http.StatusUnauthorized}
	case errors.Is(err, ErrUnimplemented):
		return Info{Code: "UNIMPLEMENTED", Message: "not implemented", HTTPStatus: http.StatusNotImplemented}
	case errors.Is(err, ErrInvalidArgument):
		return Info{Code: "INVALID_ARGUMENT", Message: "invalid argument", HTTPStatus: http.StatusBadRequest}
	case errors.Is(err, models.ErrNotFound):
		return Info{Code: "NOT_FOUND", Message: "not found", HTTPStatus: http.StatusNotFound}
	case errors.Is(err, models.ErrInvalidCursor):
		return Info{Code: "INVALID_ARGUMENT", Message: "invalid cursor", HTTPStatus: http.StatusBadRequest}
	case errors.Is(err, models.ErrConflict):
		return Info{Code: "FAILED_PRECONDITION", Message: "conflicting message", HTTPStatus: http.StatusPreconditionFailed}
	case errors.Is(err, models.ErrUnavailable):
		return Info{Code: "UNAVAILABLE", Message: "service unavailable", HTTPStatus: http.StatusServiceUnavailable}
	case errors.Is(err, context.DeadlineExceeded):
		// Checked after the domain sentinels: an unavailable source wraps
		// the driver timeout that fired, and unavailable is the verdict.
		return Info{Code: "DEADLINE_EXCEEDED", Message: "request deadline exceeded", HTTPStatus: http.StatusGatewayTimeout}
	case errors.As(err, &validation):
		return Info{Code: "INVALID_ARGUMENT", Message: validation.Field + " " + validation.Reason, HTTPStatus: http.StatusBadRequest}
	default:
		zap.L().Warn("handler: unexpected service error", zap.Error(err))
		return Info{Code: "INTERNAL", Message: "internal error", HTTPStatus: http.StatusInternalServerError}
	}
}

// WriteREST answers err with its classified HTTP status and a JSON body.
func WriteREST(w http.ResponseWriter, err error) {
	info := Classify(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(info.HTTPStatus)
	_ = json.NewEncoder(w).Encode(restErrorBody{Code: info.Code, Message: info.Message})
}
