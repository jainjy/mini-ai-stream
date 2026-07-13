package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all configuration values for the application.
type Config struct {
	ServerHost string
	ServerPort int

	// CORS
	CORSAllowedOrigins string

	// Streaming
	StreamChunkSize int
	StreamDelayMS   int

	// Logging
	LogLevel  string
	LogFormat string

	// Application
	AppName string
	AppEnv  string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()

	cfg := &Config{
		ServerHost:         getEnv("SERVER_HOST", "localhost"),
		ServerPort:         getEnvAsInt("SERVER_PORT", 8080),
		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173"),
		StreamChunkSize:    getEnvAsInt("STREAM_CHUNK_SIZE", 3),
		StreamDelayMS:      getEnvAsInt("STREAM_DELAY_MS", 50),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		LogFormat:          getEnv("LOG_FORMAT", "console"),
		AppName:            getEnv("APP_NAME", "Mini AI Stream"),
		AppEnv:             getEnv("APP_ENV", "development"),
	}

	return cfg, nil
}

// Address returns the full server address string (host:port).
func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.ServerHost, c.ServerPort)
}

// getEnv returns the value of an environment variable or a default value.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getEnvAsInt returns the integer value of an environment variable or a default value.
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
