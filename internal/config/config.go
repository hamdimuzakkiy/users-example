package config

import "os"

type Config struct {
	GRPCAddr    string
	DBDSN       string
	AutoMigrate bool
}

func Load() Config {
	return Config{
		GRPCAddr:    env("GRPC_ADDR", ":50051"),
		DBDSN:       env("DB_DSN", "root:password@tcp(127.0.0.1:3306)/usersdb?parseTime=true"),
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
