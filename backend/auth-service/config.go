package main

import (
	"os"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

var JWTSecret string

func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		Logger.Fatal("failed to load .env file", zap.Error(err))
	}

	JWTSecret = os.Getenv("JWT_SECRET")

	if JWTSecret == "" {
		Logger.Fatal("JWT_SECRET is empty")
	}

	Logger.Info("environment loaded")
}
