package main

import (
	"log"

	_ "github.com/yourname/auth-service/docs"

	"go.uber.org/zap"
)

// @title Skye Studio3D Auth API
// @version 1.0
// @description API для регистрации и авторизации пользователей.
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
	if err := InitLogger("auth-service"); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer Logger.Sync()

	Logger.Info("starting auth service")

	LoadEnv()

	db, err := NewPostgres()
	if err != nil {
		Logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	Logger.Info("database connected")

	userRepo := NewUserRepository(db)
	authService := NewAuthService(userRepo)
	authHandler := NewAuthHandler(authService)

	router := BuildAuthRouter(authHandler)

	Logger.Info("auth service running", zap.String("url", "http://localhost:8080"))

	if err := router.Run(":8080"); err != nil {
		Logger.Fatal("failed to run auth service", zap.Error(err))
	}
}
