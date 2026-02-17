package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config carries runtime configuration for the API process.
type Config struct {
	Address            string
	APIPrefix          string
	JWTSecret          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	Environment        string
	DefaultRequestID   string
	ReadTimeoutSeconds int
}

// Load reads config from env with safe defaults for local development.
func Load() Config {
	return Config{
		Address:            envOrDefault("APP_ADDRESS", ":8080"),
		APIPrefix:          normalizePrefix(envOrDefault("APP_API_PREFIX", "/api/v1")),
		JWTSecret:          envOrDefault("APP_JWT_SECRET", "dev-secret-change-me"),
		AccessTokenTTL:     durationMinutes("APP_ACCESS_TOKEN_MINUTES", 15),
		RefreshTokenTTL:    durationMinutes("APP_REFRESH_TOKEN_MINUTES", 60*24*7),
		Environment:        envOrDefault("APP_ENV", "development"),
		DefaultRequestID:   envOrDefault("APP_DEFAULT_REQUEST_ID", "req-local"),
		ReadTimeoutSeconds: intOrDefault("APP_READ_TIMEOUT_SECONDS", 10),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func intOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func durationMinutes(key string, fallbackMinutes int) time.Duration {
	return time.Duration(intOrDefault(key, fallbackMinutes)) * time.Minute
}

func normalizePrefix(value string) string {
	prefix := strings.TrimSpace(value)
	if prefix == "" || prefix == "/" {
		return "/"
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	return strings.TrimSuffix(prefix, "/")
}
