package models

import "errors"

var (
	ErrNotFound      = errors.New("models: not found")
	ErrInvalidCursor = errors.New("models: invalid cursor")
	ErrConflict      = errors.New("models: conflicting message")
	ErrForbidden     = errors.New("models: forbidden")
	ErrUnavailable   = errors.New("models: source unavailable")
)
