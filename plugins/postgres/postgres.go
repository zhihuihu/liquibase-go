package postgres

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/zhihuihu/liquibase-go/internal/parser"
	"github.com/zhihuihu/liquibase-go/pkg/liquibase"

	_ "github.com/lib/pq"
)

// PostgresAdapter implements DatabaseAdapter for PostgreSQL
type PostgresAdapter struct {
	db *sql.DB
}

// NewPostgresAdapter creates a new PostgreSQL adapter with default pool settings
func NewPostgresAdapter(dsn string) (*PostgresAdapter, error) {
	return NewPostgresAdapterWithConfig(dsn, nil)
}

// NewPostgresAdapterWithConfig creates a new PostgreSQL adapter with custom pool configuration
func NewPostgresAdapterWithConfig(dsn string, poolConfig *liquibase.PoolConfig) (*PostgresAdapter, error) {
	sqlDB, err := sql.Open("postgres", dsn)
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

	return &PostgresAdapter{db: sqlDB}, nil
}

// InitializeChangeLog creates the changelog table
func (a *PostgresAdapter) InitializeChangeLog() error {
	query := `
	CREATE TABLE IF NOT EXISTS databasechangelog (
		id VARCHAR(255) NOT NULL,
		author VARCHAR(255) NOT NULL,
		filename VARCHAR(255) NOT NULL,
		dateexecuted TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		orderexecuted INTEGER NOT NULL,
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
	);
	`

	if _, err := a.db.Exec(query); err != nil {
		return fmt.Errorf("failed to create changelog table: %w", err)
	}

	return nil
}

// InitializeLock creates the lock table
func (a *PostgresAdapter) InitializeLock() error {
	lockQuery := `
	CREATE TABLE IF NOT EXISTS databasechangeloglock (
		id INTEGER PRIMARY KEY,
		locked BOOLEAN NOT NULL DEFAULT FALSE,
		lockgranted TIMESTAMP,
		lockedby VARCHAR(255)
	);
	`

	if _, err := a.db.Exec(lockQuery); err != nil {
		return fmt.Errorf("failed to create lock table: %w", err)
	}

	// Initialize lock record if it doesn't exist
	initLockQuery := `
	INSERT INTO databasechangeloglock (id, locked, lockgranted, lockedby)
	VALUES (1, FALSE, NULL, NULL)
	ON CONFLICT (id) DO NOTHING;
	`

	if _, err := a.db.Exec(initLockQuery); err != nil {
		return fmt.Errorf("failed to initialize lock record: %w", err)
	}

	return nil
}

// AcquireLock acquires the migration lock with timeout
func (a *PostgresAdapter) AcquireLock(lockID string, timeout time.Duration, logger liquibase.Logger) error {
	startTime := time.Now()
	lockName := fmt.Sprintf("liquibase-%s", lockID)

	for {
		query := `
		UPDATE databasechangeloglock 
		SET locked = TRUE, lockgranted = CURRENT_TIMESTAMP, lockedby = $1
		WHERE id = 1 AND locked = FALSE
		`

		result, err := a.db.Exec(query, lockName)
		if err != nil {
			return fmt.Errorf("failed to acquire lock: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to check lock status: %w", err)
		}

		if rowsAffected > 0 {
			logger.Info("Lock acquired by %s", lockName)
			return nil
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
func (a *PostgresAdapter) ReleaseLock(lockID string, logger liquibase.Logger) error {
	lockName := fmt.Sprintf("liquibase-%s", lockID)

	query := `
	UPDATE databasechangeloglock 
	SET locked = FALSE, lockgranted = NULL, lockedby = NULL
	WHERE id = 1 AND lockedby = $1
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
func (a *PostgresAdapter) ChangesetExists(id, author, filename string) (bool, error) {
	query := `
	SELECT EXISTS(
		SELECT 1 FROM databasechangelog 
		WHERE id = $1 AND author = $2 AND filename = $3
	)
	`

	var exists bool
	err := a.db.QueryRow(query, id, author, filename).Scan(&exists)
	return exists, err
}

// ChangesetExistsWithMD5 checks if a changeset has already been executed and returns its MD5
func (a *PostgresAdapter) ChangesetExistsWithMD5(id, author, filename string) (bool, string, error) {
	query := `
	SELECT EXISTS(
		SELECT 1 FROM databasechangelog 
		WHERE id = $1 AND author = $2 AND filename = $3
	), COALESCE((
		SELECT md5sum FROM databasechangelog 
		WHERE id = $1 AND author = $2 AND filename = $3
	), '')
	`

	var exists bool
	var md5sum string
	err := a.db.QueryRow(query, id, author, filename).Scan(&exists, &md5sum)
	return exists, md5sum, err
}

// RecordChangeset records a changeset execution in the changelog table
func (a *PostgresAdapter) RecordChangeset(changeset *parser.Changeset, filename string, execType string, md5sum string) error {
	// Get next order number in a separate query to avoid race conditions
	var nextOrder int
	err := a.db.QueryRow("SELECT COALESCE(MAX(orderexecuted), 0) + 1 FROM databasechangelog").Scan(&nextOrder)
	if err != nil {
		return fmt.Errorf("failed to get next order: %w", err)
	}

	query := `
	INSERT INTO databasechangelog 
	(id, author, filename, dateexecuted, orderexecuted, exectype, description, comments, md5sum)
	VALUES ($1, $2, $3, CURRENT_TIMESTAMP, $4, $5, $6, $7, $8)
	ON CONFLICT (id, author, filename) DO NOTHING
	`

	_, err = a.db.Exec(query, changeset.ID, changeset.Author, filename, nextOrder, execType, changeset.Comment, "", md5sum)
	return err
}

// ExecuteSQL executes SQL statements
func (a *PostgresAdapter) ExecuteSQL(sql string) error {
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
func (a *PostgresAdapter) CheckPrecondition(precond *parser.Precondition) error {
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
func (a *PostgresAdapter) GetStatus(filename string) ([]map[string]interface{}, error) {
	query := `
	SELECT id, author, filename, dateexecuted, exectype, description
	FROM databasechangelog
	WHERE filename = $1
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
func (a *PostgresAdapter) Close() error {
	return a.db.Close()
}
