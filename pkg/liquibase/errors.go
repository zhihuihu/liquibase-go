package liquibase

import "errors"

var (
	// ErrNilConfig is returned when config is nil
	ErrNilConfig = errors.New("config cannot be nil")

	// ErrEmptyDSN is returned when DSN is empty
	ErrEmptyDSN = errors.New("DSN cannot be empty")
)
