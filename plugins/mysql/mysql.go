package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/zhihuihu/liquibase-go/internal/parser"
	"github.com/zhihuihu/liquibase-go/pkg/liquibase"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLAdapter implements DatabaseAdapter for MySQL
type MySQLAdapter struct {
	db *sql.DB
}

// NewMySQLAdapter creates a new MySQL adapter with default pool settings
func NewMySQLAdapter(dsn string) (*MySQLAdapter, error) {
	return NewMySQLAdapterWithConfig(dsn, nil)
}

// NewMySQLAdapterWithConfig creates a new MySQL adapter with custom pool configuration
func NewMySQLAdapterWithConfig(dsn string, poolConfig *liquibase.PoolConfig) (*MySQLAdapter, error) {
	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Apply connection pool settings
	if poolConfig != nil {
		if poolConfig.MaxOpenConns > 0 {
			sqlDB.SetMaxOpenConns(poolConfig.MaxOpenConns)
		} else {
			sqlDB.SetMaxOpenConns(25) // default
		}

		if poolConfig.MaxIdleConns > 0 {
			sqlDB.SetMaxIdleConns(poolConfig.MaxIdleConns)
		} else {
			sqlDB.SetMaxIdleConns(5) // default
		}

		if poolConfig.ConnMaxLifetime > 0 {
			sqlDB.SetConnMaxLifetime(poolConfig.ConnMaxLifetime)
		} else {
			sqlDB.SetConnMaxLifetime(5 * time.Minute) // default
		}
	} else {
		// Use defaults if no config provided
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &MySQLAdapter{db: sqlDB}, nil
}

// InitializeChangeLog creates the changelog table
func (a *MySQLAdapter) InitializeChangeLog() error {
	query := `
	CREATE TABLE IF NOT EXISTS databasechangelog (
		id VARCHAR(255) NOT NULL,
		author VARCHAR(255) NOT NULL,
		filename VARCHAR(255) NOT NULL,
		dateexecuted TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		orderexecuted INT NOT NULL,
		exectype VARCHAR(10) NOT NULL,
		description VARCHAR(255),
		comments TEXT,
		tag VARCHAR(255),
		liquibase VARCHAR(20),
		contexts VARCHAR(255),
		labels VARCHAR(255),
		deployment_id VARCHAR(10),
		md5sum VARCHAR(32),
		PRIMARY KEY (id, author, filename)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	if _, err := a.db.Exec(query); err != nil {
		return fmt.Errorf("failed to create changelog table: %w", err)
	}

	return nil
}

// InitializeLock creates the lock table
func (a *MySQLAdapter) InitializeLock() error {
	lockQuery := `
	CREATE TABLE IF NOT EXISTS databasechangeloglock (
		id INT PRIMARY KEY,
		locked BOOLEAN NOT NULL DEFAULT FALSE,
		lockgranted TIMESTAMP NULL,
		lockedby VARCHAR(255),
		UNIQUE KEY uk_locked (id, locked)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	if _, err := a.db.Exec(lockQuery); err != nil {
		return fmt.Errorf("failed to create lock table: %w", err)
	}

	// Initialize lock record if it doesn't exist
	initLockQuery := `
	INSERT IGNORE INTO databasechangeloglock (id, locked, lockgranted, lockedby)
	VALUES (1, FALSE, NULL, NULL);
	`

	if _, err := a.db.Exec(initLockQuery); err != nil {
		return fmt.Errorf("failed to initialize lock record: %w", err)
	}

	return nil
}

// AcquireLock acquires the migration lock with timeout using SELECT FOR UPDATE
func (a *MySQLAdapter) AcquireLock(lockID string, timeout time.Duration, logger liquibase.Logger) error {
	startTime := time.Now()
	lockName := fmt.Sprintf("liquibase-%s", lockID)

	for {
		// Use transaction with SELECT FOR UPDATE for MySQL
		tx, err := a.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// Lock the row for update
		var locked bool
		query := `SELECT locked FROM databasechangeloglock WHERE id = 1 FOR UPDATE`
		err = tx.QueryRow(query).Scan(&locked)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to query lock status: %w", err)
		}

		if !locked {
			// Try to acquire lock
			updateQuery := `
			UPDATE databasechangeloglock 
			SET locked = TRUE, lockgranted = CURRENT_TIMESTAMP, lockedby = ?
			WHERE id = 1
			`

			result, err := tx.Exec(updateQuery, lockName)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to acquire lock: %w", err)
			}

			rowsAffected, err := result.RowsAffected()
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to check lock status: %w", err)
			}

			if rowsAffected > 0 {
				tx.Commit()
				logger.Info("Lock acquired by %s", lockName)
				return nil
			}

			tx.Rollback()
		} else {
			tx.Rollback()
		}

		// Check timeout
		if time.Since(startTime) > timeout {
			var lockedBy string
			var lockGranted time.Time
			queryInfo := `SELECT lockedby, lockgranted FROM databasechangeloglock WHERE id = 1`
			a.db.QueryRow(queryInfo).Scan(&lockedBy, &lockGranted)
			return fmt.Errorf("failed to acquire lock within %v, currently held by %s since %v", timeout, lockedBy, lockGranted)
		}

		// Wait before retry
		time.Sleep(100 * time.Millisecond)
	}
}

// ReleaseLock releases the migration lock
func (a *MySQLAdapter) ReleaseLock(lockID string, logger liquibase.Logger) error {
	lockName := fmt.Sprintf("liquibase-%s", lockID)

	query := `
	UPDATE databasechangeloglock 
	SET locked = FALSE, lockgranted = NULL, lockedby = NULL
	WHERE id = 1 AND lockedby = ?
	`

	result, err := a.db.Exec(query, lockName)
	if err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check lock release status: %w", err)
	}

	if rowsAffected > 0 {
		logger.Info("Lock released by %s", lockName)
		return nil
	}

	return fmt.Errorf("lock not held by %s", lockName)
}

// ChangesetExists checks if a changeset has already been executed
func (a *MySQLAdapter) ChangesetExists(id, author, filename string) (bool, error) {
	query := `
	SELECT EXISTS(
		SELECT 1 FROM databasechangelog 
		WHERE id = ? AND author = ? AND filename = ?
	)
	`

	var exists bool
	err := a.db.QueryRow(query, id, author, filename).Scan(&exists)
	return exists, err
}

// ChangesetExistsWithMD5 checks if a changeset has already been executed and returns its MD5
func (a *MySQLAdapter) ChangesetExistsWithMD5(id, author, filename string) (bool, string, error) {
	query := `
	SELECT EXISTS(
		SELECT 1 FROM databasechangelog 
		WHERE id = ? AND author = ? AND filename = ?
	), COALESCE((
		SELECT md5sum FROM databasechangelog 
		WHERE id = ? AND author = ? AND filename = ?
	), '')
	`

	var exists bool
	var md5sum string
	err := a.db.QueryRow(query, id, author, filename, id, author, filename).Scan(&exists, &md5sum)
	return exists, md5sum, err
}

// RecordChangeset records a changeset execution in the changelog table
func (a *MySQLAdapter) RecordChangeset(changeset *parser.Changeset, filename string, execType string, md5sum string) error {
	// Get next order number in a separate query to avoid MySQL subquery limitation
	var nextOrder int
	err := a.db.QueryRow("SELECT COALESCE(MAX(orderexecuted), 0) + 1 FROM databasechangelog").Scan(&nextOrder)
	if err != nil {
		return fmt.Errorf("failed to get next order: %w", err)
	}

	query := `
	INSERT INTO databasechangelog 
	(id, author, filename, dateexecuted, orderexecuted, exectype, description, comments, md5sum)
	VALUES (?, ?, ?, CURRENT_TIMESTAMP, ?, ?, ?, ?, ?)
	ON DUPLICATE KEY UPDATE exectype = VALUES(exectype)
	`

	_, err = a.db.Exec(query, changeset.ID, changeset.Author, filename, nextOrder, execType, changeset.Comment, "", md5sum)
	return err
}

// ExecuteSQL executes SQL statements
func (a *MySQLAdapter) ExecuteSQL(sql string) error {
	if strings.TrimSpace(sql) == "" {
		return nil
	}

	// Split by semicolon to handle multiple statements
	statements := strings.Split(sql, ";")

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		if _, err := a.db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute SQL: %w", err)
		}
	}

	return nil
}

// CheckPrecondition checks if preconditions are met
func (a *MySQLAdapter) CheckPrecondition(precond *parser.Precondition) error {
	if precond == nil || precond.SQLCheck == nil {
		return nil
	}

	var result int
	err := a.db.QueryRow(precond.SQLCheck.SQL).Scan(&result)
	if err != nil {
		return fmt.Errorf("precondition check failed: %w", err)
	}

	expectedResult := 0
	if precond.SQLCheck.ExpectedResult != "" {
		fmt.Sscanf(precond.SQLCheck.ExpectedResult, "%d", &expectedResult)
	}

	if result != expectedResult {
		return fmt.Errorf("precondition failed: expected %d, got %d", expectedResult, result)
	}

	return nil
}

// GetStatus returns the status of all changesets
func (a *MySQLAdapter) GetStatus(filename string) ([]map[string]interface{}, error) {
	query := `
	SELECT id, author, filename, dateexecuted, exectype, description
	FROM databasechangelog
	WHERE filename = ?
	ORDER BY orderexecuted ASC
	`

	rows, err := a.db.Query(query, filename)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id, author, filename, exectype, description string
		var dateexecuted interface{}

		if err := rows.Scan(&id, &author, &filename, &dateexecuted, &exectype, &description); err != nil {
			return nil, err
		}

		result := map[string]interface{}{
			"id":           id,
			"author":       author,
			"filename":     filename,
			"dateexecuted": dateexecuted,
			"exectype":     exectype,
			"description":  description,
		}
		results = append(results, result)
	}

	return results, rows.Err()
}

// Close closes the database connection
func (a *MySQLAdapter) Close() error {
	return a.db.Close()
}
