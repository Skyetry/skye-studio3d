package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type CustomOrderHandler struct {
	Service *CustomOrderService
}

func NewCustomOrderHandler(service *CustomOrderService) *CustomOrderHandler {
	return &CustomOrderHandler{Service: service}
}

func (h *CustomOrderHandler) CreateCustomOrder(c *gin.Context) {
	var req CustomOrder

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := h.Service.CreateCustomOrder(req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "custom order created",
	})
}

func (h *CustomOrderHandler) GetCustomOrdersByEmail(c *gin.Context) {
	email := c.Query("email")

	orders, err := h.Service.GetCustomOrdersByEmail(email)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, orders)
}
