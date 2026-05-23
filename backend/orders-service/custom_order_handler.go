package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CustomOrderHandler struct {
	Service *CustomOrderService
}

func NewCustomOrderHandler(service *CustomOrderService) *CustomOrderHandler {
	return &CustomOrderHandler{Service: service}
}

type CustomOrderMessageResponse struct {
	Message string `json:"message" example:"custom order created"`
}

type CustomOrderErrorResponse struct {
	Error string `json:"error" example:"description is too short"`
}

// CreateCustomOrder godoc
// @Summary Создать индивидуальный заказ
// @Description Создаёт заявку на индивидуальную 3D-модель
// @Tags custom-orders
// @Accept json
// @Produce json
// @Param input body CustomOrder true "Данные индивидуального заказа"
// @Success 201 {object} CustomOrderMessageResponse
// @Failure 400 {object} CustomOrderErrorResponse
// @Router /custom-orders [post]
func (h *CustomOrderHandler) CreateCustomOrder(c *gin.Context) {
	var req CustomOrder

	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid create custom order request", zap.Error(err))

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("create custom order request",
		zap.String("user_email", req.UserEmail),
	)

	err := h.Service.CreateCustomOrder(req)
	if err != nil {
		Logger.Warn("failed to create custom order",
			zap.String("user_email", req.UserEmail),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("custom order created",
		zap.String("user_email", req.UserEmail),
	)

	c.JSON(http.StatusCreated, gin.H{
		"message": "custom order created",
	})
}

// GetCustomOrdersByEmail godoc
// @Summary Получить индивидуальные заказы пользователя
// @Description Возвращает список индивидуальных заказов по email пользователя
// @Tags custom-orders
// @Produce json
// @Param email query string true "Email пользователя"
// @Success 200 {array} CustomOrder
// @Failure 400 {object} CustomOrderErrorResponse
// @Router /custom-orders [get]
func (h *CustomOrderHandler) GetCustomOrdersByEmail(c *gin.Context) {
	email := c.Query("email")

	Logger.Info("get custom orders by email request",
		zap.String("email", email),
	)

	orders, err := h.Service.GetCustomOrdersByEmail(email)
	if err != nil {
		Logger.Warn("failed to get custom orders by email",
			zap.String("email", email),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("custom orders fetched",
		zap.String("email", email),
		zap.Int("count", len(orders)),
	)

	c.JSON(http.StatusOK, orders)
}
