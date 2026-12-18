package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port     int
	DataDir  string
	LogLevel string
}

func Load() Config {
	return Config{
		Port:     getEnvInt("APP_PORT", 8080),
		DataDir:  getEnv("APP_DATA_DIR", "data"),
		LogLevel: getEnv("APP_LOG_LEVEL", "INFO"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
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
