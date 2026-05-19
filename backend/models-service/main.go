package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := NewPostgres()

	if err != nil {
		panic(err)
	}

	modelRepo := NewModelRepository(db)
	modelService := NewModelService(modelRepo)
	modelHandler := NewModelHandler(modelService)

	router := gin.Default()

	router.GET("/models", modelHandler.GetModels)
	router.GET("/models/:id", modelHandler.GetModelByID)

	router.Run(":8081")
}
