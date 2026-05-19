package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ModelHandler struct {
	Service *ModelService
}

func NewModelHandler(service *ModelService) *ModelHandler {
	return &ModelHandler{Service: service}
}

func (h *ModelHandler) GetModels(c *gin.Context) {
	category := c.Query("category")

	var (
		models []Model
		err    error
	)

	if category != "" {
		models, err = h.Service.GetModelsByCategory(category)
	} else {
		models, err = h.Service.GetAllModels()
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models)
}

func (h *ModelHandler) GetModelByID(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid model id",
		})
		return
	}

	model, err := h.Service.GetModelByID(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "model not found",
		})
		return
	}

	c.JSON(http.StatusOK, model)
}
