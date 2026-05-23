package main

import "os"

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
}

func LoadConfig() Config {
	cfg := Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:3101@localhost:5432/skye3d?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "skye_super_secret_key_2025"),
		Port:        getEnv("ADMIN_PORT", "8083"),
	}

	return cfg
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
