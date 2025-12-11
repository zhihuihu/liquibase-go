package main

import (
	"log"

	"github.com/zhihuihu/liquibase-go/pkg/liquibase"

	// Import plugins to register database adapters
	_ "github.com/zhihuihu/liquibase-go/plugins/postgres"
)

func main() {
	// Database configuration
	config := &liquibase.Config{
		DSN:          "postgres://postgres:postgres@192.168.8.134:5432/test?sslmode=disable",
		DatabaseType: "postgres",
		LogLevel:     liquibase.INFO,
	}

	// Create manager
	manager, err := liquibase.NewManager(config)
	if err != nil {
		log.Fatalf("Failed to create manager: %v", err)
	}
	defer manager.Close()

	// Execute changelog from file
	if err := manager.ExecuteChangeLogFile("changelog.sql"); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Migration completed successfully!")
}
