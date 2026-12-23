package auth

import (
	"net/http"

	"github.com/google/uuid"
)

// SessionID parses the session id header.
func SessionID(header http.Header) (uuid.UUID, error) {
	raw := header.Get(sessionIDHeader)
	if raw == "" {
		return uuid.Nil, errSessionIDRequired
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, errInvalidSessionID
	}
	return id, nil
}
