package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.ReadTimeout != 30 {
		t.Errorf("expected default read timeout 30, got %d", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 30 {
		t.Errorf("expected default write timeout 30, got %d", cfg.WriteTimeout)
	}
	if cfg.SolverTimeout != 60 {
		t.Errorf("expected default solver timeout 60, got %d", cfg.SolverTimeout)
	}
	if cfg.MaxSolutions != 10 {
		t.Errorf("expected default max solutions 10, got %d", cfg.MaxSolutions)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected default log level 'info', got '%s'", cfg.LogLevel)
	}
	if cfg.Env != "development" {
		t.Errorf("expected default env 'development', got '%s'", cfg.Env)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	// Set environment variables
	os.Setenv("MDT_PORT", "9090")
	os.Setenv("MDT_SOLVER_TIMEOUT", "120")
	os.Setenv("MDT_MAX_SOLUTIONS", "5")
	os.Setenv("MDT_LOG_LEVEL", "debug")
	os.Setenv("MDT_ENV", "production")

	defer func() {
		os.Unsetenv("MDT_PORT")
		os.Unsetenv("MDT_SOLVER_TIMEOUT")
		os.Unsetenv("MDT_MAX_SOLUTIONS")
		os.Unsetenv("MDT_LOG_LEVEL")
		os.Unsetenv("MDT_ENV")
	}()

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Port)
	}
	if cfg.SolverTimeout != 120 {
		t.Errorf("expected solver timeout 120, got %d", cfg.SolverTimeout)
	}
	if cfg.MaxSolutions != 5 {
		t.Errorf("expected max solutions 5, got %d", cfg.MaxSolutions)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("expected log level 'debug', got '%s'", cfg.LogLevel)
	}
	if cfg.Env != "production" {
		t.Errorf("expected env 'production', got '%s'", cfg.Env)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  *DefaultConfig(),
			wantErr: false,
		},
		{
			name: "invalid port too low",
			config: func() Config {
				c := *DefaultConfig()
				c.Port = 0
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid port too high",
			config: func() Config {
				c := *DefaultConfig()
				c.Port = 70000
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid read timeout",
			config: func() Config {
				c := *DefaultConfig()
				c.ReadTimeout = 0
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid write timeout",
			config: func() Config {
				c := *DefaultConfig()
				c.WriteTimeout = -1
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid solver timeout",
			config: func() Config {
				c := *DefaultConfig()
				c.SolverTimeout = 0
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid max solutions",
			config: func() Config {
				c := *DefaultConfig()
				c.MaxSolutions = 0
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid log level",
			config: func() Config {
				c := *DefaultConfig()
				c.LogLevel = "invalid"
				return c
			}(),
			wantErr: true,
		},
		{
			name: "invalid env",
			config: func() Config {
				c := *DefaultConfig()
				c.Env = "invalid"
				return c
			}(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigHelpers(t *testing.T) {
	c := DefaultConfig()

	if c.IsProduction() {
		t.Error("expected IsProduction() to be false")
	}
	if !c.IsDevelopment() {
		t.Error("expected IsDevelopment() to be true")
	}
	if c.IsTest() {
		t.Error("expected IsTest() to be false")
	}

	c.Env = "production"
	if !c.IsProduction() {
		t.Error("expected IsProduction() to be true")
	}
	if c.IsDevelopment() {
		t.Error("expected IsDevelopment() to be false")
	}
}

func TestConfigString(t *testing.T) {
	cfg := DefaultConfig()
	str := cfg.String()

	if str == "" {
		t.Error("String() should not be empty")
	}

	// Should contain key values
	expected := []string{"Port:8080", "SolverTimeout:60", "MaxSolutions:10", "LogLevel:info", "Env:development"}
	for _, e := range expected {
		if !containsString(str, e) {
			t.Errorf("String() should contain '%s', got: %s", e, str)
		}
	}
}

func TestGetPort(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.GetPort() != 8080 {
		t.Errorf("GetPort() = %d, want 8080", cfg.GetPort())
	}
}

func TestGetReadTimeout(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.GetReadTimeout() != 30 {
		t.Errorf("GetReadTimeout() = %d, want 30", cfg.GetReadTimeout())
	}
}

func TestGetWriteTimeout(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.GetWriteTimeout() != 30 {
		t.Errorf("GetWriteTimeout() = %d, want 30", cfg.GetWriteTimeout())
	}
}

func TestGetSolverTimeout(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.GetSolverTimeout() != 60 {
		t.Errorf("GetSolverTimeout() = %d, want 60", cfg.GetSolverTimeout())
	}
}

func TestGetMaxSolutions(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.GetMaxSolutions() != 10 {
		t.Errorf("GetMaxSolutions() = %d, want 10", cfg.GetMaxSolutions())
	}
}

func TestGetWithDefaults(t *testing.T) {
	cfg := GetWithDefaults()
	if cfg.Port != 8080 {
		t.Errorf("GetWithDefaults() should return default config with port 8080, got %d", cfg.Port)
	}
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
