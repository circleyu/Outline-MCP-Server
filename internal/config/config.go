package config

import (
	"os"
	"strconv"
)

const maxRetriesCap = 5

type Config struct {
	OutlineBaseURL    string
	OutlineAPIKey     string
	OutlineMaxRetries int
	LogLevel          string
}

func Load() (*Config, error) {
	logLevel := getEnv("LOG_LEVEL", "info")
	if !isValidLogLevel(logLevel) {
		logLevel = "info"
	}
	maxRetries := getEnvInt("OUTLINE_MAX_RETRIES", 0)
	if maxRetries > maxRetriesCap {
		maxRetries = maxRetriesCap
	}
	return &Config{
		OutlineBaseURL:    getEnv("OUTLINE_BASE_URL", "https://app.getoutline.com"),
		OutlineAPIKey:     getEnv("OUTLINE_API_KEY", ""),
		OutlineMaxRetries: maxRetries,
		LogLevel:          logLevel,
	}, nil
}

func isValidLogLevel(level string) bool {
	switch level {
	case "debug", "info", "warn", "error":
		return true
	default:
		return false
	}
}

func getEnvInt(key string, defaultVal int) int {
	s := getEnv(key, strconv.Itoa(defaultVal))
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return defaultVal
	}
	return n
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
