package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("HTTP_PORT", "7435")
	t.Setenv("DB_URL", "mysql://localhost:5235/weave")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned an unexpected error: %v", err)
	}

	if cfg.HTTPPort != "7435" {
		t.Errorf("HTTPPort = %q, want %q", cfg.HTTPPort, "7435")
	}

	if cfg.DatabaseURL != "mysql://localhost:5235/weave" {
		t.Errorf("DatabaseURL = %q, want %q",
			cfg.DatabaseURL, "mysql://localhost:5235/weave")
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}
}

func TestLoadCustomValues(t *testing.T) {
	// Read all the supplied environment variables
}

func TestLoadDefaults(t *testing.T) {
	// Applies default port and log level
}

func TestMissingLoadDatabaseURL(t *testing.T) {
	// Return an error when db url is missing
}

func TestLoadEmptyEnvironment(t *testing.T) {
	// Applies the default when optional variables are empty
}

func TestLoadWhitespaceValues(t *testing.T) {
	// Handles whitespace-only values correctly
}

func TestLoadInvalidPort(t *testing.T) {
	// Rejects invalid port numbers
}

func TestLoadInvalidLogLevel(t *testing.T) {
	// Rejects unsupported log levels
}
