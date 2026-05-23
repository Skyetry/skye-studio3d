package main

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func BuildAdminRouter(adminHandler *AdminHandler, jwtSecret string) *gin.Engine {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(RequestLogger())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/ws", HandleWebSocket)

	router.GET("/admin/health", adminHandler.Health)
	router.GET("/admin/swagger/doc.json", SwaggerDoc)

	admin := router.Group("/admin")
	admin.Use(AdminMiddleware(jwtSecret))
	{
		admin.GET("/users", adminHandler.GetUsers)
		admin.PATCH("/users/:id/role", adminHandler.UpdateUserRole)

		admin.GET("/orders", adminHandler.GetOrders)
		admin.PATCH("/orders/:id/status", adminHandler.UpdateOrderStatus)

		admin.GET("/custom-orders", adminHandler.GetCustomOrders)
		admin.PATCH("/custom-orders/:id/status", adminHandler.UpdateCustomOrderStatus)

		admin.GET("/models", adminHandler.GetModels)
		admin.POST("/models", adminHandler.CreateModel)
		admin.PATCH("/models/:id", adminHandler.UpdateModel)
		admin.DELETE("/models/:id", adminHandler.DeleteModel)

		admin.GET("/products", adminHandler.GetModels)
		admin.POST("/products", adminHandler.CreateModel)
		admin.PATCH("/products/:id", adminHandler.UpdateModel)
		admin.DELETE("/products/:id", adminHandler.DeleteModel)
	}

	return router
}
