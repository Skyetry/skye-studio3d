package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	LoadEnv()
	db, err := NewPostgres()

	if err != nil {
		panic(err)
	}

	userRepo := NewUserRepository(db)
	authService := NewAuthService(userRepo)
	authHandler := NewAuthHandler(authService)

	router := gin.Default()

	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	router.Run(":8080")
}
