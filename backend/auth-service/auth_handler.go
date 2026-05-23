package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	Service *AuthService
}

func NewAuthHandler(service *AuthService) *AuthHandler {
	return &AuthHandler{Service: service}
}

type RegisterRequest struct {
	Name     string `json:"name" example:"skye"`
	Email    string `json:"email" example:"test@mail.com"`
	Password string `json:"password" example:"123456"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"test@mail.com"`
	Password string `json:"password" example:"123456"`
}

type AuthUserResponse struct {
	Name  string `json:"name" example:"skye"`
	Email string `json:"email" example:"test@mail.com"`
	Role  string `json:"role" example:"admin"`
}

type LoginResponse struct {
	Token string           `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  AuthUserResponse `json:"user"`
}

type MessageResponse struct {
	Message string `json:"message" example:"user created"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"invalid credentials"`
}

// Register godoc
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя с ролью user
// @Tags auth
// @Accept json
// @Produce json
// @Param input body RegisterRequest true "Данные регистрации"
// @Success 201 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid register request", zap.Error(err))

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("register attempt",
		zap.String("email", req.Email),
		zap.String("name", req.Name),
	)

	err := h.Service.Register(
		req.Name,
		req.Email,
		req.Password,
	)

	if err != nil {
		Logger.Warn("register failed",
			zap.String("email", req.Email),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("user registered",
		zap.String("email", req.Email),
		zap.String("name", req.Name),
	)

	c.JSON(http.StatusCreated, gin.H{
		"message": "user created",
	})
}

// Login godoc
// @Summary Авторизация пользователя
// @Description Проверяет email и пароль, возвращает JWT-токен и данные пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param input body LoginRequest true "Данные входа"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid login request", zap.Error(err))

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("login attempt",
		zap.String("email", req.Email),
	)

	token, err := h.Service.Login(
		req.Email,
		req.Password,
	)

	if err != nil {
		Logger.Warn("login failed",
			zap.String("email", req.Email),
			zap.Error(err),
		)

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	user, err := h.Service.Repo.GetByEmail(req.Email)
	if err != nil {
		Logger.Error("failed to get user after login",
			zap.String("email", req.Email),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Logger.Info("user logged in",
		zap.String("email", user.Email),
		zap.String("role", user.Role),
	)

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}
