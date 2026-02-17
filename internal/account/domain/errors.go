package domain

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrConflict          = errors.New("conflict")
	ErrValidation        = errors.New("validation")
	ErrUserInactive      = errors.New("user inactive")
	ErrUserLocked        = errors.New("user locked")
	ErrInvalidCredential = errors.New("invalid credential")
)
