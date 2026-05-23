package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ModelHandler struct {
	Service *ModelService
}

func NewModelHandler(service *ModelService) *ModelHandler {
	return &ModelHandler{Service: service}
}

// GetModels godoc
// @Summary Получить список моделей
// @Description Возвращает все 3D-модели. Можно передать query-параметр category для фильтрации по категории.
// @Tags models
// @Produce json
// @Param category query string false "Категория модели"
// @Success 200 {array} Model
// @Failure 500 {object} map[string]string
// @Router /models [get]
func (h *ModelHandler) GetModels(c *gin.Context) {
	category := c.Query("category")

	var (
		models []Model
		err    error
	)

	if category != "" {
		Logger.Info("get models by category request",
			zap.String("category", category),
		)

		models, err = h.Service.GetModelsByCategory(category)
	} else {
		Logger.Info("get all models request")

		models, err = h.Service.GetAllModels()
	}

	if err != nil {
		Logger.Error("failed to get models",
			zap.String("category", category),
			zap.Error(err),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("models fetched",
		zap.String("category", category),
		zap.Int("count", len(models)),
	)

	c.JSON(http.StatusOK, models)
}

// GetModelByID godoc
// @Summary Получить модель по ID
// @Description Возвращает одну 3D-модель по её ID
// @Tags models
// @Produce json
// @Param id path int true "ID модели"
// @Success 200 {object} Model
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /models/{id} [get]
func (h *ModelHandler) GetModelByID(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		Logger.Warn("invalid model id",
			zap.String("raw_id", idParam),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid model id",
		})
		return
	}

	Logger.Info("get model by id request", zap.Int("model_id", id))

	model, err := h.Service.GetModelByID(id)
	if err != nil {
		Logger.Warn("model not found",
			zap.Int("model_id", id),
			zap.Error(err),
		)

		c.JSON(http.StatusNotFound, gin.H{
			"error": "model not found",
		})
		return
	}

	Logger.Info("model fetched",
		zap.Int("model_id", model.ID),
		zap.String("title", model.Title),
	)

	c.JSON(http.StatusOK, model)
}
