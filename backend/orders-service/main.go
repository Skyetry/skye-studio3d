package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := NewPostgres()

	if err != nil {
		panic(err)
	}

	orderRepo := NewOrderRepository(db)
	orderService := NewOrderService(orderRepo)
	orderHandler := NewOrderHandler(orderService)

	customOrderRepo := NewCustomOrderRepository(db)
	customOrderService := NewCustomOrderService(customOrderRepo)
	customOrderHandler := NewCustomOrderHandler(customOrderService)

	router := gin.Default()

	router.POST("/orders", orderHandler.CreateOrder)
	router.GET("/orders", orderHandler.GetOrdersByEmail)

	router.POST("/custom-orders", customOrderHandler.CreateCustomOrder)
	router.GET("/custom-orders", customOrderHandler.GetCustomOrdersByEmail)

	router.Run(":8082")
}
