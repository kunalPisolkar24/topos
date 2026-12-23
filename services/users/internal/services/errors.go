// Package services holds the contracts shared by the use cases and their callers.
package services

import "errors"

var (
	ErrInvalidCredentials   = errors.New("services: invalid credentials")
	ErrInvalidInput         = errors.New("services: invalid input")
	ErrOAuthVerification    = errors.New("services: oauth verification failed")
	ErrOAuthEmailUnverified = errors.New("services: oauth email unverified")
	ErrOAuthProviderLinked  = errors.New("services: oauth provider already linked")
	ErrOAuthEmailMismatch   = errors.New("services: oauth email does not match account email")
	ErrLimitExceeded        = errors.New("services: usage limit exceeded")
)
