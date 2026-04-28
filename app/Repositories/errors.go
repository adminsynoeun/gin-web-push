package repositories

import "errors"

// Sentinel errors shared across all repositories.
var (
	ErrNotFound    = errors.New("record not found")
	ErrDuplicate   = errors.New("record already exists")
	ErrUnauthorized = errors.New("unauthorized")
)
