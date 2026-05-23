package main

import (
	"log"

	_ "github.com/skye3d/admin-service/docs"

	"go.uber.org/zap"
)

// @title Skye Studio3D Admin API
// @version 1.0
// @description API админ-панели для управления пользователями, заказами, индивидуальными заказами и 3D-моделями.
// @host localhost:8083
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := InitLogger(); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer Logger.Sync()

	cfg := LoadConfig()

	Logger.Info("starting admin service",
		zap.String("port", cfg.Port),
	)

	db, err := NewPostgres(cfg.DatabaseURL)
	if err != nil {
		Logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	Logger.Info("database connected")

	adminRepo := NewAdminRepository(db)
	adminService := NewAdminService(adminRepo)
	adminHandler := NewAdminHandler(adminService)

	router := BuildAdminRouter(adminHandler, cfg.JWTSecret)

	Logger.Info("admin service running",
		zap.String("url", "http://localhost:"+cfg.Port),
	)

	if err := router.Run(":" + cfg.Port); err != nil {
		Logger.Fatal("failed to run admin service", zap.Error(err))
	}
}
