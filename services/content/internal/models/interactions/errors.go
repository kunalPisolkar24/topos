package interactions

import "fmt"

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("models: %s %s", e.Field, e.Reason)
}

// FieldReason exposes the structured parts for transport classification.
func (e *ValidationError) FieldReason() (string, string) {
	return e.Field, e.Reason
}

func newValidationError(field, reason string) *ValidationError {
	return &ValidationError{Field: field, Reason: reason}
}
