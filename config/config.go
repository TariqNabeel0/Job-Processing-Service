package config

import (
	"os"
	"strconv"
)

type Config struct {
	WorkerCount int
	ServerPort  string
}

func Load() *Config {
	return &Config{
		WorkerCount: getIntEnv("WORKER_COUNT", 3),
		ServerPort:  getStringEnv("SERVER_PORT", "8080"),
	}
}

func getStringEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	if n, err := strconv.Atoi(val); err == nil {
		return n
	}
	return fallback
}
