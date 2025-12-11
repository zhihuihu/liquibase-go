package liquibase

import (
	"testing"
)

func TestNewManager_NilConfig(t *testing.T) {
	_, err := NewManager(nil)
	if err != ErrNilConfig {
		t.Errorf("Expected ErrNilConfig, got %v", err)
	}
}

func TestNewManager_EmptyDSN(t *testing.T) {
	config := &Config{
		DSN: "",
	}
	_, err := NewManager(config)
	if err != ErrEmptyDSN {
		t.Errorf("Expected ErrEmptyDSN, got %v", err)
	}
}

func TestNewManager_InvalidDSN(t *testing.T) {
	config := &Config{
		DSN: "invalid-dsn",
	}
	_, err := NewManager(config)
	if err == nil {
		t.Error("Expected error for invalid DSN, got nil")
	}
}
