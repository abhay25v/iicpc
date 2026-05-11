package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port             int
	LogLevel         string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	DefaultBotCount  int
	DefaultDuration  int
	MaxConcurrentBots int
}

func LoadEnv() *Config {
	return &Config{
		Port:              parseIntEnv("LOAD_GEN_PORT", 8081),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           parseIntEnv("REDIS_DB", 0),
		DefaultBotCount:   parseIntEnv("DEFAULT_BOT_COUNT", 100),
		DefaultDuration:   parseIntEnv("DEFAULT_DURATION", 60),
		MaxConcurrentBots: parseIntEnv("MAX_CONCURRENT_BOTS", 10000),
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
