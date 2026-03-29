// Package config loads runtime configuration from environment variables.
// Following the 12-factor app methodology: config belongs in the environment,
// not hard-coded in source files.
package config

import "os"

// Config holds all runtime configuration for the service.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port string
	// Environment describes where the service is running (development, staging, production).
	Environment string
	// Version is the service version, injected at build time via -ldflags.
	Version string
}

// Load reads configuration from environment variables, falling back to
// safe defaults for local development.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		Version:     getEnv("VERSION", "dev"),
	}
}

// getEnv returns the value of the environment variable named by key,
// or fallback if the variable is unset or empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
