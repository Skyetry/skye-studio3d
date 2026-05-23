package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func BuildOrdersRouter(
	orderHandler *OrderHandler,
	customOrderHandler *CustomOrderHandler,
) *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())
	router.Use(RequestLogger())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.POST("/orders", orderHandler.CreateOrder)
	router.GET("/orders", orderHandler.GetOrdersByEmail)

	router.POST("/custom-orders", customOrderHandler.CreateCustomOrder)
	router.GET("/custom-orders", customOrderHandler.GetCustomOrdersByEmail)

	return router
}
