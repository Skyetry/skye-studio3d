package main

import (
	"log"

	_ "github.com/yourname/orders-service/docs"

	"go.uber.org/zap"
)

// @title Skye Studio3D Orders API
// @version 1.0
// @description API для оформления заказов и индивидуальных заказов.
// @host localhost:8082
// @BasePath /
// @schemes http
func main() {
	if err := InitLogger("orders-service"); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer Logger.Sync()

	Logger.Info("starting orders service")

	db, err := NewPostgres()
	if err != nil {
		Logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	Logger.Info("database connected")

	orderRepo := NewOrderRepository(db)
	orderService := NewOrderService(orderRepo)
	orderHandler := NewOrderHandler(orderService)

	customOrderRepo := NewCustomOrderRepository(db)
	customOrderService := NewCustomOrderService(customOrderRepo)
	customOrderHandler := NewCustomOrderHandler(customOrderService)

	router := BuildOrdersRouter(orderHandler, customOrderHandler)

	Logger.Info("orders service running", zap.String("url", "http://localhost:8082"))

	if err := router.Run(":8082"); err != nil {
		Logger.Fatal("failed to run orders service", zap.Error(err))
	}
}
