package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port              int
	LogLevel          string
	PostgresDSN       string
	DockerAPIVersion  string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	MaxCPU            string
	MaxMemory         string
	WorkerCount       int
	MetricsPublisher  string // redis or stdout
}

func LoadEnv() *Config {
	cfg := &Config{
		Port:             parseIntEnv("SUBMISSION_PORT", 8080),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		PostgresDSN:      getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/distbench?sslmode=disable"),
		DockerAPIVersion: getEnv("DOCKER_API_VERSION", "1.41"),
		RedisAddr:        getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", ""),
		RedisDB:          parseIntEnv("REDIS_DB", 0),
		MaxCPU:           getEnv("MAX_CPU", "1"),
		MaxMemory:        getEnv("MAX_MEMORY", "512m"),
		WorkerCount:      parseIntEnv("WORKER_COUNT", 10),
		MetricsPublisher: getEnv("METRICS_PUBLISHER", "redis"),
	}
	return cfg
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

func parseIntEnv(key string, defaultVal int) int {
	val := getEnv(key, "")
	if val == "" {
		return defaultVal
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return parsed
}
