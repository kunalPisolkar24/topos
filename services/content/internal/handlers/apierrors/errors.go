package apierrors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
)

var (
	ErrUnauthenticated = errors.New("authentication failed")
	ErrUnimplemented   = errors.New("not implemented")
	ErrInvalidArgument = errors.New("invalid argument")
)

type Info struct {
	Code       string
	Message    string
	HTTPStatus int
}

type fieldReasoner interface {
	FieldReason() (string, string)
}

func Classify(err error) Info {
	var validation fieldReasoner
	switch {
	case errors.Is(err, ErrUnauthenticated):
		return Info{Code: "UNAUTHENTICATED", Message: "authentication failed", HTTPStatus: http.StatusUnauthorized}
	case errors.Is(err, ErrUnimplemented):
		return Info{Code: "UNIMPLEMENTED", Message: "not implemented", HTTPStatus: http.StatusNotImplemented}
	case errors.Is(err, ErrInvalidArgument):
		return Info{Code: "INVALID_ARGUMENT", Message: "invalid argument", HTTPStatus: http.StatusBadRequest}
	case errors.Is(err, models.ErrForbidden):
		return Info{Code: "FORBIDDEN", Message: "forbidden", HTTPStatus: http.StatusForbidden}
	case errors.Is(err, models.ErrNotFound):
		return Info{Code: "NOT_FOUND", Message: "not found", HTTPStatus: http.StatusNotFound}
	case errors.Is(err, models.ErrInvalidCursor):
		return Info{Code: "INVALID_ARGUMENT", Message: "invalid cursor", HTTPStatus: http.StatusBadRequest}
	case errors.Is(err, models.ErrConflict):
		return Info{Code: "FAILED_PRECONDITION", Message: "conflicting message", HTTPStatus: http.StatusPreconditionFailed}
	case errors.Is(err, models.ErrUnavailable):
		return Info{Code: "UNAVAILABLE", Message: "service unavailable", HTTPStatus: http.StatusServiceUnavailable}
	case errors.Is(err, context.DeadlineExceeded):
		return Info{Code: "DEADLINE_EXCEEDED", Message: "request deadline exceeded", HTTPStatus: http.StatusGatewayTimeout}
	case errors.As(err, &validation):
		field, reason := validation.FieldReason()
		return Info{Code: "INVALID_ARGUMENT", Message: field + " " + reason, HTTPStatus: http.StatusBadRequest}
	default:
		zap.L().Warn("handler: unexpected service error", zap.Error(err))
		return Info{Code: "INTERNAL", Message: "internal error", HTTPStatus: http.StatusInternalServerError}
	}
}

func WriteREST(w http.ResponseWriter, err error) {
	info := Classify(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(info.HTTPStatus)
	_ = json.NewEncoder(w).Encode(restErrorBody{Code: info.Code, Message: info.Message})
}
