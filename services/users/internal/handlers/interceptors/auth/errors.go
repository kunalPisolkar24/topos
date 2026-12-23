package auth

import "errors"

var (
	errInvalidAPIKey     = errors.New("invalid or missing API key")
	errSessionIDRequired = errors.New("session id required")
	errInvalidSessionID  = errors.New("invalid session id")
)
