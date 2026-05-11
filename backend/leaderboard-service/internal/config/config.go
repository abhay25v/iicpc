package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port          int
	LogLevel      string
	PostgresDSN   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	ScoringWeights map[string]float64
}

func LoadEnv() *Config {
	return &Config{
		Port:          parseIntEnv("LEADERBOARD_PORT", 8083),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
		PostgresDSN:   getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/distbench?sslmode=disable"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       parseIntEnv("REDIS_DB", 0),
		ScoringWeights: map[string]float64{
			"tps":        0.4,  // 40% weight on throughput
			"latency":    0.35, // 35% weight on low latency (inverse)
			"reliability": 0.25, // 25% weight on reliability
		},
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
