package config

import (
	"os"
	"strings"
)

type Config struct {
	GRPCAddr    string
	DBDSN       string
	AutoMigrate bool
}

func Load() Config {
	return Config{
		GRPCAddr:    env("GRPC_ADDR", ":50051"),
		DBDSN:       envOrFile("DB_DSN", "secret", ""),
		AutoMigrate: env("AUTO_MIGRATE", "true") != "false",
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envOrFile(key, path, fallback string) string {
	value := os.Getenv(key)
	if value != "" {
		return value
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}

	value = strings.TrimSpace(string(content))
	if value == "" {
		return fallback
	}
	return value
}
