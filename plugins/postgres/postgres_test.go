package postgres

import (
	"testing"
	"time"

	"github.com/zhihuihu/liquibase-go/internal/parser"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNewPostgresAdapter(t *testing.T) {
	// This test requires a real PostgreSQL connection
	// Skip if not available
	t.Skip("Requires real PostgreSQL database")
}

func TestNewPostgresAdapterWithConfig(t *testing.T) {
	// This test requires a real PostgreSQL connection
	// Skip if not available
	t.Skip("Requires real PostgreSQL database")
}

func TestPostgresAdapter_InitializeChangeLog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS databasechangelog").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = adapter.InitializeChangeLog()
	if err != nil {
		t.Errorf("InitializeChangeLog failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_InitializeLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS databasechangeloglock").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO databasechangeloglock").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = adapter.InitializeLock()
	if err != nil {
		t.Errorf("InitializeLock failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_ChangesetExists(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	rows := sqlmock.NewRows([]string{"exists"}).AddRow(true)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("001", "author", "changelog.sql").
		WillReturnRows(rows)

	exists, err := adapter.ChangesetExists("001", "author", "changelog.sql")
	if err != nil {
		t.Errorf("ChangesetExists failed: %v", err)
	}

	if !exists {
		t.Errorf("Expected changeset to exist")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_RecordChangeset(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	changeset := &parser.Changeset{
		ID:      "001",
		Author:  "author",
		Comment: "test changeset",
		SQL:     "CREATE TABLE test (id INT);",
	}

	// Mock the order query
	orderRows := sqlmock.NewRows([]string{"next_order"}).AddRow(1)
	mock.ExpectQuery("SELECT COALESCE\\(MAX\\(orderexecuted\\), 0\\) \\+ 1").
		WillReturnRows(orderRows)

	// Mock the insert
	mock.ExpectExec("INSERT INTO databasechangelog").
		WithArgs("001", "author", "changelog.sql", 1, "EXECUTED", "test changeset", "", "abc123").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = adapter.RecordChangeset(changeset, "changelog.sql", "EXECUTED", "abc123")
	if err != nil {
		t.Errorf("RecordChangeset failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_ExecuteSQL(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	mock.ExpectExec("CREATE TABLE test").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = adapter.ExecuteSQL("CREATE TABLE test (id INT);")
	if err != nil {
		t.Errorf("ExecuteSQL failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_CheckPrecondition(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	precond := &parser.Precondition{
		SQLCheck: &parser.SQLCheck{
			SQL:            "SELECT COUNT(*) FROM test",
			ExpectedResult: "0",
		},
	}

	rows := sqlmock.NewRows([]string{"count"}).AddRow(0)
	mock.ExpectQuery("SELECT COUNT").
		WillReturnRows(rows)

	err = adapter.CheckPrecondition(precond)
	if err != nil {
		t.Errorf("CheckPrecondition failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_GetStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}

	rows := sqlmock.NewRows([]string{"id", "author", "filename", "dateexecuted", "exectype", "description"}).
		AddRow("001", "author", "changelog.sql", time.Now(), "EXECUTED", "test")

	mock.ExpectQuery("SELECT id, author, filename").
		WithArgs("changelog.sql").
		WillReturnRows(rows)

	statuses, err := adapter.GetStatus("changelog.sql")
	if err != nil {
		t.Errorf("GetStatus failed: %v", err)
	}

	if len(statuses) != 1 {
		t.Errorf("Expected 1 status, got %d", len(statuses))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// Mock logger for testing
type mockLogger struct{}

func (m *mockLogger) Debug(msg string, args ...interface{})   {}
func (m *mockLogger) Info(msg string, args ...interface{})    {}
func (m *mockLogger) Warning(msg string, args ...interface{}) {}
func (m *mockLogger) Error(msg string, args ...interface{})   {}
func (m *mockLogger) Fatalf(format string, v ...interface{})  {}

func TestPostgresAdapter_AcquireLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}
	logger := &mockLogger{}

	mock.ExpectExec("UPDATE databasechangeloglock").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = adapter.AcquireLock("test", 5*time.Second, logger)
	if err != nil {
		t.Errorf("AcquireLock failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestPostgresAdapter_ReleaseLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	adapter := &PostgresAdapter{db: db}
	logger := &mockLogger{}

	mock.ExpectExec("UPDATE databasechangeloglock").
		WithArgs("liquibase-test").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = adapter.ReleaseLock("test", logger)
	if err != nil {
		t.Errorf("ReleaseLock failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
