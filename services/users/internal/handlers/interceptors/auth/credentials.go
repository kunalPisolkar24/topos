package auth

import (
	"net/http"

	"connectrpc.com/connect"
	"github.com/google/uuid"
)

func SessionID(header http.Header) (uuid.UUID, error) {
	raw := header.Get(sessionIDHeader)
	if raw == "" {
		return uuid.Nil, connect.NewError(connect.CodeUnauthenticated, errSessionIDRequired)
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, connect.NewError(connect.CodeUnauthenticated, errInvalidSessionID)
	}
	return id, nil
}
