package liquibase

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"time"

	"github.com/zhihuihu/liquibase-go/internal/parser"
	"github.com/zhihuihu/liquibase-go/pkg/api"

	// Auto-register standard plugins
	_ "github.com/zhihuihu/liquibase-go/plugins/mysql"
	_ "github.com/zhihuihu/liquibase-go/plugins/postgres"
)

// Manager is the main interface for Liquibase operations
type Manager struct {
	config   *Config
	executor *Executor
	logger   api.Logger
}

// NewManager creates a new Liquibase manager instance
func NewManager(config *Config) (*Manager, error) {
	if config == nil {
		return nil, ErrNilConfig
	}

	if config.DSN == "" {
		return nil, ErrEmptyDSN
	}

	// Determine database type
	dbType := config.DatabaseType
	if dbType == "" {
		// Infer from DSN
		// e.g., "postgres://..." -> "postgres"
		//       "mysql://..." -> "mysql"
		dsn := config.DSN
		if strings.HasPrefix(dsn, "postgres") {
			dbType = "postgres"
		} else if strings.HasPrefix(dsn, "mysql") || strings.Contains(dsn, "@tcp(") {
			dbType = "mysql"
		} else {
			// Try to find a registered adapter that matches the scheme
			for _, name := range api.ListAdapters() {
				if strings.HasPrefix(dsn, name) {
					dbType = name
					break
				}
			}
		}

		// If still unknown, default to postgres for backward compatibility or error out?
		// Let's default to postgres as per original logic if inference fails
		if dbType == "" {
			dbType = "postgres"
		}
	}

	// Prepare pool configuration
	var poolConfig *api.PoolConfig
	if config.MaxOpenConns > 0 || config.MaxIdleConns > 0 || config.ConnMaxLifetime > 0 {
		poolConfig = &api.PoolConfig{
			MaxOpenConns:    config.MaxOpenConns,
			MaxIdleConns:    config.MaxIdleConns,
			ConnMaxLifetime: config.ConnMaxLifetime,
		}
	}

	// Get database adapter from plugin registry
	adapter, err := api.GetAdapter(dbType, config.DSN, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create database adapter: %w", err)
	}

	// Create executor with the adapter
	executor := NewExecutor(adapter)

	logger := config.Logger
	if logger == nil {
		logger = NewStdLogger(config.LogLevel)
	}

	manager := &Manager{
		config:   config,
		executor: executor,
		logger:   logger,
	}

	return manager, nil
}

// ExecuteChangeLog executes all pending changesets from a changelog file content
func (m *Manager) ExecuteChangeLog(changeLogContent string, filename string) error {
	// Parse changelog
	changelog, err := parser.ParseChangeLog(changeLogContent)
	if err != nil {
		m.logger.Error("Failed to parse changelog", "error", err)
		return err
	}

	m.logger.Info("Found %d changesets", len(changelog.Changesets))

	// Execute changelog
	if err := m.executor.ExecuteChangeLog(changelog, filename, m.logger); err != nil {
		m.logger.Error("Failed to execute changelog", "error", err)
		return err
	}

	m.logger.Info("All changesets executed successfully")
	return nil
}

// ExecuteChangeLogFile executes all pending changesets from a changelog file
func (m *Manager) ExecuteChangeLogFile(filepath string) error {
	// Read changelog file
	content, err := readFile(filepath)
	if err != nil {
		return err
	}

	return m.ExecuteChangeLog(content, filepath)
}

// GetStatus returns the status of all executed changesets
func (m *Manager) GetStatus(filename string) ([]ChangesetStatus, error) {
	records, err := m.executor.GetStatus(filename)
	if err != nil {
		return nil, err
	}

	statuses := make([]ChangesetStatus, len(records))
	for i, record := range records {
		statuses[i] = ChangesetStatus{
			ID:           record["id"].(string),
			Author:       record["author"].(string),
			Filename:     record["filename"].(string),
			DateExecuted: record["dateexecuted"],
			ExecType:     record["exectype"].(string),
			Description:  record["description"].(string),
		}
	}

	return statuses, nil
}

// Close closes the database connection
func (m *Manager) Close() error {
	if m.executor != nil {
		return m.executor.Close()
	}
	return nil
}

// StdLogger implements Logger using the standard log package with structured logging
type StdLogger struct {
	minLevel LogLevel
}

// NewStdLogger creates a new standard logger with the specified minimum log level
func NewStdLogger(minLevel LogLevel) *StdLogger {
	// Disable default log package timestamp and prefix
	log.SetFlags(0)
	log.SetPrefix("")
	return &StdLogger{minLevel: minLevel}
}

func (l *StdLogger) logWithLevel(level LogLevel, levelName string, msg string, args ...interface{}) {
	if level < l.minLevel {
		return
	}

	// Get caller information
	pc, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	}

	// Extract function name
	fn := runtime.FuncForPC(pc)
	funcName := "unknown"
	if fn != nil {
		funcName = fn.Name()
	}

	// Format the message with arguments
	var formattedMsg string
	if len(args) > 0 {
		formattedMsg = fmt.Sprintf(msg, args...)
	} else {
		formattedMsg = msg
	}

	// Get current UTC time in ISO 8601 format
	utcTime := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")

	// Log with timestamp, file:line and function name
	log.Printf("[%s] [%s] %s:%d %s() - %s", utcTime, levelName, file, line, funcName, formattedMsg)
}

func (l *StdLogger) Debug(msg string, args ...interface{}) {
	l.logWithLevel(DEBUG, "DEBUG", msg, args...)
}

func (l *StdLogger) Info(msg string, args ...interface{}) {
	l.logWithLevel(INFO, "INFO", msg, args...)
}

func (l *StdLogger) Warning(msg string, args ...interface{}) {
	l.logWithLevel(WARNING, "WARNING", msg, args...)
}

func (l *StdLogger) Error(msg string, args ...interface{}) {
	l.logWithLevel(ERROR, "ERROR", msg, args...)
}

func (l *StdLogger) Fatalf(format string, v ...interface{}) {
	log.Fatalf(format, v...)
}
