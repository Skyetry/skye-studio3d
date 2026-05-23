package main

import (
	"log"

	_ "github.com/yourname/models-service/docs"

	"go.uber.org/zap"
)

// @title Skye Studio3D Models API
// @version 1.0
// @description API для получения 3D-моделей и фильтрации по категориям.
// @host localhost:8081
// @BasePath /
// @schemes http
func main() {
	if err := InitLogger("models-service"); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer Logger.Sync()

	Logger.Info("starting models service")

	db, err := NewPostgres()
	if err != nil {
		Logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	Logger.Info("database connected")

	modelRepo := NewModelRepository(db)
	modelService := NewModelService(modelRepo)
	modelHandler := NewModelHandler(modelService)

	router := BuildModelsRouter(modelHandler)

	Logger.Info("models service running", zap.String("url", "http://localhost:8081"))

	if err := router.Run(":8081"); err != nil {
		Logger.Fatal("failed to run models service", zap.Error(err))
	}
}
