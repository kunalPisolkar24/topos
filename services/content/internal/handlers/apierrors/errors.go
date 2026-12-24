package apierrors

import (
	"errors"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/models"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

var (
	errChatNotFound      = errors.New("chat not found")
	errInvalidCursor     = errors.New("invalid cursor")
	errAnalysisConflict  = errors.New("analysis state conflict")
	errSourceUnavailable = errors.New("source unavailable")
	errInternal          = errors.New("internal error")
)

func ToConnectError(err error) error {
	switch {
	case errors.Is(err, models.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, errChatNotFound)
	case errors.Is(err, models.ErrInvalidCursor):
		return connect.NewError(connect.CodeInvalidArgument, errInvalidCursor)
	case errors.Is(err, models.ErrConflict):
		return connect.NewError(connect.CodeFailedPrecondition, errAnalysisConflict)
	case errors.Is(err, models.ErrUnavailable):
		return connect.NewError(connect.CodeUnavailable, errSourceUnavailable)
	default:
		var validation *chatmodels.ValidationError
		if errors.As(err, &validation) {
			return connect.NewError(connect.CodeInvalidArgument, errors.New(validation.Field+" "+validation.Reason))
		}
		return connect.NewError(connect.CodeInternal, errInternal)
	}
}
