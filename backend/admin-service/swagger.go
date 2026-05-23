package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SwaggerDoc(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"openapi": "3.0.0",
		"info": gin.H{
			"title":   "Skye3D Admin Service API",
			"version": "1.0.0",
		},
		"paths": gin.H{
			"/admin/users": gin.H{
				"get": gin.H{"summary": "Get all users"},
			},
			"/admin/users/{id}/role": gin.H{
				"patch": gin.H{"summary": "Update user role"},
			},
			"/admin/orders": gin.H{
				"get": gin.H{"summary": "Get all orders"},
			},
			"/admin/orders/{id}/status": gin.H{
				"patch": gin.H{"summary": "Update order status"},
			},
			"/admin/custom-orders": gin.H{
				"get": gin.H{"summary": "Get all custom orders"},
			},
			"/admin/custom-orders/{id}/status": gin.H{
				"patch": gin.H{"summary": "Update custom order status"},
			},
			"/admin/models": gin.H{
				"get":  gin.H{"summary": "Get all models"},
				"post": gin.H{"summary": "Create model"},
			},
			"/admin/models/{id}": gin.H{
				"patch":  gin.H{"summary": "Update model"},
				"delete": gin.H{"summary": "Delete model"},
			},
		},
	})
}
