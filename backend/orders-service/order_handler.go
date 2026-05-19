package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	Service *OrderService
}

func NewOrderHandler(service *OrderService) *OrderHandler {
	return &OrderHandler{Service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req Order

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := h.Service.CreateOrder(req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "order created",
	})
}

func (h *OrderHandler) GetOrdersByEmail(c *gin.Context) {
	email := c.Query("email")

	orders, err := h.Service.GetOrdersByEmail(email)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, orders)
}
