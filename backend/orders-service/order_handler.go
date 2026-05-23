package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type OrderHandler struct {
	Service *OrderService
}

func NewOrderHandler(service *OrderService) *OrderHandler {
	return &OrderHandler{Service: service}
}

type OrderMessageResponse struct {
	Message string `json:"message" example:"order created"`
}

type OrderErrorResponse struct {
	Error string `json:"error" example:"email is required"`
}

// CreateOrder godoc
// @Summary Создать заказ
// @Description Создаёт заказ пользователя и сохраняет позиции заказа
// @Tags orders
// @Accept json
// @Produce json
// @Param input body Order true "Данные заказа"
// @Success 201 {object} OrderMessageResponse
// @Failure 400 {object} OrderErrorResponse
// @Router /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req Order

	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid create order request", zap.Error(err))

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("create order request",
		zap.String("user_email", req.UserEmail),
		zap.Int("total_price", req.TotalPrice),
		zap.Int("items_count", len(req.Items)),
	)

	err := h.Service.CreateOrder(req)
	if err != nil {
		Logger.Warn("failed to create order",
			zap.String("user_email", req.UserEmail),
			zap.Int("total_price", req.TotalPrice),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("order created",
		zap.String("user_email", req.UserEmail),
		zap.Int("total_price", req.TotalPrice),
		zap.Int("items_count", len(req.Items)),
	)

	c.JSON(http.StatusCreated, gin.H{
		"message": "order created",
	})
}

// GetOrdersByEmail godoc
// @Summary Получить заказы пользователя
// @Description Возвращает список заказов по email пользователя
// @Tags orders
// @Produce json
// @Param email query string true "Email пользователя"
// @Success 200 {array} Order
// @Failure 400 {object} OrderErrorResponse
// @Router /orders [get]
func (h *OrderHandler) GetOrdersByEmail(c *gin.Context) {
	email := c.Query("email")

	Logger.Info("get orders by email request",
		zap.String("email", email),
	)

	orders, err := h.Service.GetOrdersByEmail(email)
	if err != nil {
		Logger.Warn("failed to get orders by email",
			zap.String("email", email),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("orders fetched",
		zap.String("email", email),
		zap.Int("count", len(orders)),
	)

	c.JSON(http.StatusOK, orders)
}
