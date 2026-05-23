package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AdminHandler struct {
	Service *AdminService
}

func NewAdminHandler(service *AdminService) *AdminHandler {
	return &AdminHandler{Service: service}
}

// Health godoc
// @Summary Проверка admin-service
// @Description Проверяет, что admin-service запущен
// @Tags admin
// @Produce json
// @Success 200 {object} map[string]string
// @Router /admin/health [get]
func (h *AdminHandler) Health(c *gin.Context) {
	Logger.Info("admin health check")

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GetUsers godoc
// @Summary Получить пользователей
// @Description Возвращает список всех пользователей
// @Tags admin-users
// @Produce json
// @Security BearerAuth
// @Success 200 {array} User
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/users [get]
func (h *AdminHandler) GetUsers(c *gin.Context) {
	users, err := h.Service.GetUsers()
	if err != nil {
		Logger.Error("failed to get users", zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin fetched users", zap.Int("count", len(users)))

	c.JSON(http.StatusOK, users)
}

// UpdateUserRole godoc
// @Summary Изменить роль пользователя
// @Description Меняет роль пользователя: user, developer или admin
// @Tags admin-users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID пользователя"
// @Param input body UpdateRoleRequest true "Новая роль"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /admin/users/{id}/role [patch]
func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Logger.Warn("invalid user id",
			zap.String("raw_id", c.Param("id")),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid update user role request",
			zap.Int("user_id", id),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.UpdateUserRole(id, req.Role); err != nil {
		Logger.Error("failed to update user role",
			zap.Int("user_id", id),
			zap.String("role", req.Role),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin updated user role",
		zap.Int("user_id", id),
		zap.String("role", req.Role),
	)

	c.JSON(http.StatusOK, gin.H{"message": "role updated"})
}

// GetOrders godoc
// @Summary Получить заказы
// @Description Возвращает список всех заказов
// @Tags admin-orders
// @Produce json
// @Security BearerAuth
// @Success 200 {array} Order
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/orders [get]
func (h *AdminHandler) GetOrders(c *gin.Context) {
	orders, err := h.Service.GetOrders()
	if err != nil {
		Logger.Error("failed to get orders", zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin fetched orders", zap.Int("count", len(orders)))

	c.JSON(http.StatusOK, orders)
}

// UpdateOrderStatus godoc
// @Summary Изменить статус заказа
// @Description Меняет статус обычного заказа
// @Tags admin-orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID заказа"
// @Param input body UpdateStatusRequest true "Новый статус"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /admin/orders/{id}/status [patch]
func (h *AdminHandler) UpdateOrderStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Logger.Warn("invalid order id",
			zap.String("raw_id", c.Param("id")),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid update order status request",
			zap.Int("order_id", id),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.UpdateOrderStatus(id, req.Status); err != nil {
		Logger.Error("failed to update order status",
			zap.Int("order_id", id),
			zap.String("status", req.Status),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	NotifyOrderStatusUpdated(id, req.Status)

	Logger.Info("admin updated order status",
		zap.Int("order_id", id),
		zap.String("status", req.Status),
	)

	c.JSON(http.StatusOK, gin.H{"message": "order status updated"})
}

// GetCustomOrders godoc
// @Summary Получить индивидуальные заказы
// @Description Возвращает список индивидуальных заказов
// @Tags admin-custom-orders
// @Produce json
// @Security BearerAuth
// @Success 200 {array} CustomOrder
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/custom-orders [get]
func (h *AdminHandler) GetCustomOrders(c *gin.Context) {
	orders, err := h.Service.GetCustomOrders()
	if err != nil {
		Logger.Error("failed to get custom orders", zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin fetched custom orders", zap.Int("count", len(orders)))

	c.JSON(http.StatusOK, orders)
}

// UpdateCustomOrderStatus godoc
// @Summary Изменить статус индивидуального заказа
// @Description Меняет статус индивидуального заказа
// @Tags admin-custom-orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID индивидуального заказа"
// @Param input body UpdateStatusRequest true "Новый статус"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /admin/custom-orders/{id}/status [patch]
func (h *AdminHandler) UpdateCustomOrderStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Logger.Warn("invalid custom order id",
			zap.String("raw_id", c.Param("id")),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid custom order id"})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid update custom order status request",
			zap.Int("custom_order_id", id),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.UpdateCustomOrderStatus(id, req.Status); err != nil {
		Logger.Error("failed to update custom order status",
			zap.Int("custom_order_id", id),
			zap.String("status", req.Status),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	NotifyCustomOrderStatusUpdated(id, req.Status)

	Logger.Info("admin updated custom order status",
		zap.Int("custom_order_id", id),
		zap.String("status", req.Status),
	)

	c.JSON(http.StatusOK, gin.H{"message": "custom order status updated"})
}

// GetModels godoc
// @Summary Получить модели
// @Description Возвращает список всех 3D-моделей
// @Tags admin-models
// @Produce json
// @Security BearerAuth
// @Success 200 {array} Model
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/models [get]
func (h *AdminHandler) GetModels(c *gin.Context) {
	models, err := h.Service.GetModels()
	if err != nil {
		Logger.Error("failed to get models", zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin fetched models", zap.Int("count", len(models)))

	c.JSON(http.StatusOK, models)
}

// CreateModel godoc
// @Summary Создать модель
// @Description Добавляет новую 3D-модель
// @Tags admin-models
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body ModelInput true "Данные модели"
// @Success 201 {object} Model
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /admin/models [post]
func (h *AdminHandler) CreateModel(c *gin.Context) {
	var req ModelInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid create model request", zap.Error(err))

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	model, err := h.Service.CreateModel(req)
	if err != nil {
		Logger.Error("failed to create model",
			zap.String("title", req.Title),
			zap.String("category", req.Category),
			zap.Int("price", req.Price),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin created model",
		zap.Int("model_id", model.ID),
		zap.String("title", model.Title),
		zap.String("category", model.Category),
		zap.Int("price", model.Price),
	)

	c.JSON(http.StatusCreated, model)
}

// UpdateModel godoc
// @Summary Обновить модель
// @Description Редактирует данные 3D-модели
// @Tags admin-models
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Param input body ModelInput true "Новые данные модели"
// @Success 200 {object} Model
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /admin/models/{id} [patch]
func (h *AdminHandler) UpdateModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Logger.Warn("invalid model id",
			zap.String("raw_id", c.Param("id")),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid model id"})
		return
	}

	var req ModelInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Logger.Warn("invalid update model request",
			zap.Int("model_id", id),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	model, err := h.Service.UpdateModel(id, req)
	if err != nil {
		Logger.Error("failed to update model",
			zap.Int("model_id", id),
			zap.String("title", req.Title),
			zap.String("category", req.Category),
			zap.Int("price", req.Price),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin updated model",
		zap.Int("model_id", model.ID),
		zap.String("title", model.Title),
		zap.String("category", model.Category),
		zap.Int("price", model.Price),
	)

	c.JSON(http.StatusOK, model)
}

// DeleteModel godoc
// @Summary Удалить модель
// @Description Удаляет 3D-модель по ID
// @Tags admin-models
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID модели"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /admin/models/{id} [delete]
func (h *AdminHandler) DeleteModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Logger.Warn("invalid model id",
			zap.String("raw_id", c.Param("id")),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid model id"})
		return
	}

	if err := h.Service.DeleteModel(id); err != nil {
		Logger.Error("failed to delete model",
			zap.Int("model_id", id),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	Logger.Info("admin deleted model", zap.Int("model_id", id))

	c.JSON(http.StatusOK, gin.H{"message": "model deleted"})
}
