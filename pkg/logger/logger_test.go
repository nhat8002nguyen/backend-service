package logger

import (
	"testing"
)

func TestInit(t *testing.T) {
	// Test JSON format
	Init("info", "json")
	if Logger == nil {
		t.Error("Logger should not be nil after initialization")
	}

	// Test text format
	Init("debug", "text")
	if Logger == nil {
		t.Error("Logger should not be nil after initialization")
	}

	// Test invalid level (should default to info)
	Init("invalid", "json")
	if Logger == nil {
		t.Error("Logger should not be nil after initialization")
	}
}

func TestGetLogger(t *testing.T) {
	Init("info", "json")
	logger := GetLogger()
	if logger == nil {
		t.Error("GetLogger should return a non-nil logger")
	}
}
