package liquibase

import (
	"crypto/md5"
	"fmt"
	"io"
	"time"

	"github.com/zhihuihu/liquibase-go/internal/parser"
	"github.com/zhihuihu/liquibase-go/pkg/api"
)

// Executor handles database operations using a database adapter
type Executor struct {
	adapter api.DatabaseAdapter
}

// NewExecutor creates a new database executor with the given adapter
func NewExecutor(adapter api.DatabaseAdapter) *Executor {
	return &Executor{adapter: adapter}
}

// Close closes the database connection
func (e *Executor) Close() error {
	return e.adapter.Close()
}

// InitializeChangeLog creates the changelog tracking table and lock table if they don't exist
func (e *Executor) InitializeChangeLog() error {
	if err := e.adapter.InitializeChangeLog(); err != nil {
		return err
	}

	if err := e.adapter.InitializeLock(); err != nil {
		return err
	}

	return nil
}

// ExecuteChangeset executes a single changeset
func (e *Executor) ExecuteChangeset(changeset *parser.Changeset, filename string, logger api.Logger) error {
	// Calculate MD5 checksum of the SQL
	md5sum := calculateMD5(changeset.SQL)

	// Check if changeset already executed
	exists, existingMD5, err := e.adapter.ChangesetExistsWithMD5(changeset.ID, changeset.Author, filename)
	if err != nil {
		return err
	}

	if exists {
		if existingMD5 == md5sum {
			logger.Info("Changeset %s:%s already executed with same content, skipping...", changeset.Author, changeset.ID)
			return nil
		}
		// MD5 changed - content has been modified
		logger.Warning("Changeset %s:%s content has changed (MD5 mismatch), skipping execution", changeset.Author, changeset.ID)
		return nil
	}

	// Check preconditions
	if changeset.Precondition != nil {
		if err := e.checkPreconditions(changeset.Precondition); err != nil {
			if changeset.Precondition.OnFail == "MARK_RAN" {
				logger.Warning("Precondition failed for %s:%s, marking as ran", changeset.Author, changeset.ID)
				return e.adapter.RecordChangeset(changeset, filename, "MARK_RAN", md5sum)
			}
			return err
		}
	}

	// Execute SQL statements
	if err := e.adapter.ExecuteSQL(changeset.SQL); err != nil {
		if changeset.Precondition != nil && changeset.Precondition.OnError == "MARK_RAN" {
			logger.Error("Error executing %s:%s, marking as ran", changeset.Author, changeset.ID)
			return e.adapter.RecordChangeset(changeset, filename, "MARK_RAN", md5sum)
		}
		return err
	}

	logger.Info("Executing changeset %s:%s", changeset.Author, changeset.ID)

	// Record changeset execution
	return e.adapter.RecordChangeset(changeset, filename, "EXECUTED", md5sum)
}

// AcquireLock attempts to acquire the migration lock with timeout
func (e *Executor) AcquireLock(logger api.Logger, lockID string, timeout time.Duration) error {
	return e.adapter.AcquireLock(lockID, timeout, logger)
}

// ReleaseLock releases the migration lock
func (e *Executor) ReleaseLock(logger api.Logger, lockID string) error {
	return e.adapter.ReleaseLock(lockID, logger)
}

// ExecuteChangeLog executes all changesets in a changelog with distributed lock
func (e *Executor) ExecuteChangeLog(changelog *parser.ChangeLog, filename string, logger api.Logger) error {
	if err := e.InitializeChangeLog(); err != nil {
		return fmt.Errorf("failed to initialize changelog table: %w", err)
	}

	// Generate unique lock ID based on hostname and PID
	lockID := fmt.Sprintf("%d", time.Now().UnixNano())

	// Acquire lock with 30 second timeout
	if err := e.AcquireLock(logger, lockID, 30*time.Second); err != nil {
		logger.Error("Failed to acquire migration lock: %v", err)
		return err
	}

	// Ensure lock is released
	defer func() {
		if err := e.ReleaseLock(logger, lockID); err != nil {
			logger.Error("Failed to release lock: %v", err)
		}
	}()

	logger.Info("Starting migration with lock %s", lockID)

	for _, changeset := range changelog.Changesets {
		if err := e.ExecuteChangeset(changeset, filename, logger); err != nil {
			return fmt.Errorf("failed to execute changeset %s:%s: %w", changeset.Author, changeset.ID, err)
		}
	}

	logger.Info("Migration completed successfully")
	return nil
}

// calculateMD5 calculates the MD5 checksum of a string
func calculateMD5(content string) string {
	hash := md5.New()
	io.WriteString(hash, content)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// checkPreconditions checks if preconditions are met
func (e *Executor) checkPreconditions(precond *parser.Precondition) error {
	return e.adapter.CheckPrecondition(precond)
}

// GetStatus returns the status of all changesets
func (e *Executor) GetStatus(filename string) ([]map[string]interface{}, error) {
	return e.adapter.GetStatus(filename)
}
