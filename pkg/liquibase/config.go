package liquibase

import "time"

// LogLevel represents the logging level
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARNING
	ERROR
)

// Config holds the configuration for Liquibase
type Config struct {
	// Database connection string (DSN)
	DSN string

	// Database type: "postgres", "mysql", etc.
	// Defaults to "postgres" if not specified
	DatabaseType string

	// Logger interface for custom logging
	Logger Logger

	// LogLevel sets the minimum log level to output
	LogLevel LogLevel

	// Connection pool settings
	// MaxOpenConns sets the maximum number of open connections to the database
	// Default: 25
	MaxOpenConns int

	// MaxIdleConns sets the maximum number of idle connections in the pool
	// Default: 5
	MaxIdleConns int

	// ConnMaxLifetime sets the maximum amount of time a connection may be reused
	// Default: 5 minutes
	ConnMaxLifetime time.Duration
}

// Logger interface for custom logging implementations
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warning(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Fatalf(format string, v ...interface{})
}
