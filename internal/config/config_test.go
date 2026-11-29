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
