package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Set some test environment variables
	os.Setenv("SERVER_PORT", "8081")
	os.Setenv("DB_HOST", "testhost")
	os.Setenv("LOG_LEVEL", "debug")

	cfg := Load()

	// Test that environment variables are loaded correctly
	if cfg.Server.Port != "8081" {
		t.Errorf("Expected SERVER_PORT to be '8081', got '%s'", cfg.Server.Port)
	}

	if cfg.Database.Host != "testhost" {
		t.Errorf("Expected DB_HOST to be 'testhost', got '%s'", cfg.Database.Host)
	}

	if cfg.Logger.Level != "debug" {
		t.Errorf("Expected LOG_LEVEL to be 'debug', got '%s'", cfg.Logger.Level)
	}

	// Test default values
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("Expected default SERVER_HOST to be '0.0.0.0', got '%s'", cfg.Server.Host)
	}

	if cfg.Database.Port != "5432" {
		t.Errorf("Expected default DB_PORT to be '5432', got '%s'", cfg.Database.Port)
	}
}

func TestGetEnvAsInt(t *testing.T) {
	// Test valid integer
	os.Setenv("TEST_INT", "42")
	result := getEnvAsInt("TEST_INT", 0)
	if result != 42 {
		t.Errorf("Expected 42, got %d", result)
	}

	// Test invalid integer (should return default)
	os.Setenv("TEST_INVALID", "not_a_number")
	result = getEnvAsInt("TEST_INVALID", 10)
	if result != 10 {
		t.Errorf("Expected default 10, got %d", result)
	}

	// Test missing environment variable (should return default)
	result = getEnvAsInt("TEST_MISSING", 99)
	if result != 99 {
		t.Errorf("Expected default 99, got %d", result)
	}
}
