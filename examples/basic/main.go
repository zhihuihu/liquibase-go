package main

import (
	"log"

	"github.com/zhihuihu/liquibase-go/pkg/liquibase"
)

func main() {
	// Database configuration
	config := &liquibase.Config{
		DSN:      "postgres://postgres:postgres@192.168.8.134:5432/test?sslmode=disable",
		LogLevel: liquibase.INFO,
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
