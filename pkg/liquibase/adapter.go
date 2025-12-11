package liquibase

import (
	"time"

	"github.com/zhihuihu/liquibase-go/internal/parser"
)

// PoolConfig holds connection pool configuration
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DatabaseAdapter defines the interface for database-specific operations
// External developers can implement this interface to create custom database plugins
type DatabaseAdapter interface {
	// Table initialization
	InitializeChangeLog() error
	InitializeLock() error

	// Lock operations
	AcquireLock(lockID string, timeout time.Duration, logger Logger) error
	ReleaseLock(lockID string, logger Logger) error

	// Changeset operations
	ChangesetExists(id, author, filename string) (bool, error)
	ChangesetExistsWithMD5(id, author, filename string) (bool, string, error)
	RecordChangeset(changeset *parser.Changeset, filename string, execType string, md5sum string) error

	// SQL execution
	ExecuteSQL(sql string) error

	// Precondition check
	CheckPrecondition(precond *parser.Precondition) error

	// Status query
	GetStatus(filename string) ([]map[string]interface{}, error)

	// Connection management
	Close() error
}
