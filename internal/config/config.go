package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort    string
	DatabaseURL   string
	MigrationPath string
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	LogLevel      string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable"),
		MigrationPath: getEnv("MIGRATION_PATH", "file://migrations"),
		ReadTimeout:   getDurationEnv("READ_TIMEOUT_SECONDS", 10),
		WriteTimeout:  getDurationEnv("WRITE_TIMEOUT_SECONDS", 10),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue int) time.Duration {
	value := getEnv(key, strconv.Itoa(defaultValue))
	seconds, err := strconv.Atoi(value)
	if err != nil {
		return time.Duration(defaultValue) * time.Second
	}
	return time.Duration(seconds) * time.Second
}

func (c *Config) Addr() string {
	return fmt.Sprintf(":%s", c.ServerPort)
}
