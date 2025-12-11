package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/zhihuihu/liquibase-go/pkg/liquibase"
	_ "github.com/zhihuihu/liquibase-go/plugins/postgres" // Register Postgres adapter
	// _ "github.com/zhihuihu/liquibase-go/plugins/mysql" // Uncomment to use MySQL
)

// ZapLogger adapts zap.SugaredLogger to liquibase.Logger interface
type ZapLogger struct {
	logger *zap.SugaredLogger
}

func NewZapLogger(logger *zap.Logger) *ZapLogger {
	return &ZapLogger{
		logger: logger.WithOptions(zap.AddCallerSkip(1)).Sugar(),
	}
}

// Debug implements liquibase.Logger
func (l *ZapLogger) Debug(msg string, args ...interface{}) {
	l.logger.Debugf(msg, args...)
}

// Info implements liquibase.Logger
func (l *ZapLogger) Info(msg string, args ...interface{}) {
	l.logger.Infof(msg, args...)
}

// Warning implements liquibase.Logger
func (l *ZapLogger) Warning(msg string, args ...interface{}) {
	l.logger.Warnf(msg, args...)
}

// Error implements liquibase.Logger
func (l *ZapLogger) Error(msg string, args ...interface{}) {
	l.logger.Errorf(msg, args...)
}

// Fatalf implements liquibase.Logger
func (l *ZapLogger) Fatalf(format string, v ...interface{}) {
	l.logger.Fatalf(format, v...)
}

func main() {
	// 1. Initialize Zap Logger
	rawLogger, _ := zap.NewDevelopment()
	defer rawLogger.Sync()
	logger := NewZapLogger(rawLogger)

	logger.Info("Starting Application...")

	// 2. Setup Liquibase Configuration
	// Note: Replace DSN with your actual database connection string
	dsn := "postgres://postgres:postgres@192.168.8.134:5432/test?sslmode=disable"

	config := &liquibase.Config{
		DSN:             dsn,
		DatabaseType:    "postgres",
		Logger:          logger, // Use our custom Zap adapter
		LogLevel:        liquibase.INFO,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 1 * time.Hour,
	}

	// 3. Initialize Liquibase Manager
	manager, err := liquibase.NewManager(config)
	if err != nil {
		logger.Fatalf("Failed to create liquibase manager: %v", err)
	}
	defer manager.Close() // Keep connection open if you want to reuse it, or close if migration is one-off

	// 4. Run Migrations
	logger.Info("Running database migrations...")
	if err := manager.ExecuteChangeLogFile("changelog.sql"); err != nil {
		logger.Fatalf("Migration failed: %v", err)
	}
	logger.Info("Migrations completed successfully!")

	// 5. Setup Gin Router
	r := gin.Default()

	// Add the logger to Gin context (middleware example)
	r.Use(func(c *gin.Context) {
		c.Set("logger", rawLogger)
		c.Next()
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message":   "pong",
			"db_status": "migrated",
		})
	})

	r.GET("/users", func(c *gin.Context) {
		// In a real app, you would query the database here
		// The 'users' table was created by the migration
		c.JSON(http.StatusOK, gin.H{
			"message": "Check your database, the 'users' table should exist!",
		})
	})

	logger.Info("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
