package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func BuildModelsRouter(modelHandler *ModelHandler) *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())
	router.Use(RequestLogger())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/models", modelHandler.GetModels)
	router.GET("/models/:id", modelHandler.GetModelByID)

	return router
}
