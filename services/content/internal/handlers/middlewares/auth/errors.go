package auth

import "errors"

var (
	errMissingUserID = errors.New("missing user id")
	errInvalidAPIKey = errors.New("invalid or missing API key")
)
