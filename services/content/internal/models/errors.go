package models

import "errors"

var (
	// ErrNotFound answers a chat missing or not owned by the caller, and a
	// message id bound to a different chat — one error for "missing" and "not yours".
	ErrNotFound = errors.New("models: not found")
	// ErrInvalidCursor answers a malformed or foreign-chat history cursor —
	// never a fallback to the first page, or scrollback would loop forever.
	ErrInvalidCursor = errors.New("models: invalid cursor")
	// ErrConflict answers a message replay that carries different content
	// or citations than the message already stored under the same id.
	ErrConflict    = errors.New("models: conflicting message")
	ErrUnavailable = errors.New("models: source unavailable")
)
