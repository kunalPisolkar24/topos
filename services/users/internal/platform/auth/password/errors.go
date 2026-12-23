package password

import "errors"

var (
	ErrTooLong     = errors.New("password: password exceeds maximum length")
	ErrInvalidHash = errors.New("password: invalid hash")
)
