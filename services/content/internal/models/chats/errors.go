package chats

import (
	"errors"
	"fmt"
)

var errIncompleteCursor = errors.New("models: decode cursor: incomplete key")

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("services: %s %s", e.Field, e.Reason)
}

// FieldReason exposes the structured parts for transport classification.
func (e *ValidationError) FieldReason() (string, string) {
	return e.Field, e.Reason
}

func newValidationError(field, reason string) *ValidationError {
	return &ValidationError{Field: field, Reason: reason}
}
