package auth

import "errors"

var (
	errSessionIDRequired = errors.New("session id required")
	errInvalidSessionID  = errors.New("invalid session id")
)
