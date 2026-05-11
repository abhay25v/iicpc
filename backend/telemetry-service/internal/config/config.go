package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                  int
	LogLevel              string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	AggregationWindowSize int // seconds
	PercentileTTL         int // seconds
}

func LoadEnv() *Config {
	return &Config{
		Port:                  parseIntEnv("TELEMETRY_PORT", 8082),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		RedisAddr:             getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:         getEnv("REDIS_PASSWORD", ""),
		RedisDB:               parseIntEnv("REDIS_DB", 0),
		AggregationWindowSize: parseIntEnv("AGGREGATION_WINDOW", 5),  // 5 seconds
		PercentileTTL:         parseIntEnv("PERCENTILE_TTL", 86400), // 24 hours
	}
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
