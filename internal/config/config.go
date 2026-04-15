package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	// Server settings
	Port         int
	ReadTimeout  int // seconds
	WriteTimeout int // seconds

	// Solver settings
	SolverTimeout    int // seconds
	MaxSolutions     int
	EnableProgressWS bool

	// Data directories
	DataDir    string
	OutputDir  string
	TemplateDir string
	StaticDir  string

	// Logging
	LogLevel string
	LogFile  string

	// Environment
	Env string // "development", "production", "test"
}

// Global config instance
var (
	cfg     *Config
	cfgOnce sync.Once
)

// DefaultConfig returns a Config with default values
func DefaultConfig() *Config {
	return &Config{
		Port:         8080,
		ReadTimeout:  30,
		WriteTimeout: 30,
		SolverTimeout: 60,
		MaxSolutions:  10,
		EnableProgressWS: true,
		DataDir:      "data",
		OutputDir:    "output",
		TemplateDir:  "templates",
		StaticDir:    "static",
		LogLevel:     "info",
		LogFile:      "",
		Env:          "development",
	}
}

// LoadConfig loads configuration from environment variables
// If .env file exists, it will be loaded first
func LoadConfig() (*Config, error) {
	return loadConfig(false)
}

// LoadConfigFromFile loads configuration from a specific .env file
func LoadConfigFromFile(envFile string) (*Config, error) {
	return loadConfigFromFile(envFile, false)
}

// loadConfig is the internal loader
func loadConfig(optional bool) (*Config, error) {
	return loadConfigFromFile(".env", optional)
}

func loadConfigFromFile(envFile string, optional bool) (*Config, error) {
	config := DefaultConfig()

	// Try to load .env file (optional)
	if err := godotenv.Load(envFile); err != nil {
		if !optional && !os.IsNotExist(err) {
			log.Printf("Warning: failed to load .env file: %v", err)
		}
	}

	// Override with environment variables if set
	if v := os.Getenv("MDT_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			config.Port = port
		}
	}

	if v := os.Getenv("MDT_READ_TIMEOUT"); v != "" {
		if rt, err := strconv.Atoi(v); err == nil {
			config.ReadTimeout = rt
		}
	}

	if v := os.Getenv("MDT_WRITE_TIMEOUT"); v != "" {
		if wt, err := strconv.Atoi(v); err == nil {
			config.WriteTimeout = wt
		}
	}

	if v := os.Getenv("MDT_SOLVER_TIMEOUT"); v != "" {
		if st, err := strconv.Atoi(v); err == nil {
			config.SolverTimeout = st
		}
	}

	if v := os.Getenv("MDT_MAX_SOLUTIONS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil {
			config.MaxSolutions = ms
		}
	}

	if v := os.Getenv("MDT_ENABLE_PROGRESS_WS"); v != "" {
		config.EnableProgressWS = v == "true" || v == "1"
	}

	if v := os.Getenv("MDT_DATA_DIR"); v != "" {
		config.DataDir = v
	}

	if v := os.Getenv("MDT_OUTPUT_DIR"); v != "" {
		config.OutputDir = v
	}

	if v := os.Getenv("MDT_TEMPLATE_DIR"); v != "" {
		config.TemplateDir = v
	}

	if v := os.Getenv("MDT_STATIC_DIR"); v != "" {
		config.StaticDir = v
	}

	if v := os.Getenv("MDT_LOG_LEVEL"); v != "" {
		config.LogLevel = v
	}

	if v := os.Getenv("MDT_LOG_FILE"); v != "" {
		config.LogFile = v
	}

	if v := os.Getenv("MDT_ENV"); v != "" {
		config.Env = v
	}

	return config, nil
}

// Get returns the global config instance (singleton)
func Get() *Config {
	cfgOnce.Do(func() {
		var err error
		cfg, err = LoadConfig()
		if err != nil {
			log.Printf("Warning: failed to load config: %v, using defaults", err)
			cfg = DefaultConfig()
		}
	})
	return cfg
}

// GetWithDefaults returns a new Config with defaults applied
func GetWithDefaults() *Config {
	return DefaultConfig()
}

// GetPort returns the configured port
func (c *Config) GetPort() int {
	return c.Port
}

// GetReadTimeout returns read timeout in seconds
func (c *Config) GetReadTimeout() int {
	return c.ReadTimeout
}

// GetWriteTimeout returns write timeout in seconds
func (c *Config) GetWriteTimeout() int {
	return c.WriteTimeout
}

// GetSolverTimeout returns solver timeout in seconds
func (c *Config) GetSolverTimeout() int {
	return c.SolverTimeout
}

// GetMaxSolutions returns max solutions
func (c *Config) GetMaxSolutions() int {
	return c.MaxSolutions
}

// IsProduction checks if environment is production
func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

// IsDevelopment checks if environment is development
func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

// IsTest checks if environment is test
func (c *Config) IsTest() bool {
	return c.Env == "test"
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d (must be 1-65535)", c.Port)
	}
	if c.ReadTimeout < 1 {
		return fmt.Errorf("invalid read timeout: %d (must be > 0)", c.ReadTimeout)
	}
	if c.WriteTimeout < 1 {
		return fmt.Errorf("invalid write timeout: %d (must be > 0)", c.WriteTimeout)
	}
	if c.SolverTimeout < 1 {
		return fmt.Errorf("invalid solver timeout: %d (must be > 0)", c.SolverTimeout)
	}
	if c.MaxSolutions < 1 {
		return fmt.Errorf("invalid max solutions: %d (must be > 0)", c.MaxSolutions)
	}
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid log level: %s (must be debug/info/warn/error)", c.LogLevel)
	}
	validEnv := map[string]bool{
		"development": true, "production": true, "test": true,
	}
	if !validEnv[c.Env] {
		return fmt.Errorf("invalid env: %s (must be development/production/test)", c.Env)
	}
	return nil
}

// String returns a string representation of the config
func (c *Config) String() string {
	return fmt.Sprintf("Config{Port:%d, ReadTimeout:%ds, WriteTimeout:%ds, SolverTimeout:%ds, MaxSolutions:%d, DataDir:%s, LogLevel:%s, Env:%s}",
		c.Port, c.ReadTimeout, c.WriteTimeout, c.SolverTimeout, c.MaxSolutions, c.DataDir, c.LogLevel, c.Env)
}
