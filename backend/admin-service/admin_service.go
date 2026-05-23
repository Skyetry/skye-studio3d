package main

import (
	"errors"
	"strings"

	"go.uber.org/zap"
)

type AdminStore interface {
	GetUsers() ([]User, error)
	UpdateUserRole(id int, role string) error

	GetOrders() ([]Order, error)
	UpdateOrderStatus(id int, status string) error

	GetCustomOrders() ([]CustomOrder, error)
	UpdateCustomOrderStatus(id int, status string) error

	GetModels() ([]Model, error)
	CreateModel(input ModelInput) (*Model, error)
	UpdateModel(id int, input ModelInput) (*Model, error)
	DeleteModel(id int) error
}

type AdminService struct {
	Repo AdminStore
}

func NewAdminService(repo AdminStore) *AdminService {
	return &AdminService{Repo: repo}
}

func (s *AdminService) GetUsers() ([]User, error) {
	users, err := s.Repo.GetUsers()
	if err != nil {
		Logger.Error("failed to get users from repository", zap.Error(err))
		return nil, err
	}

	return users, nil
}

func (s *AdminService) UpdateUserRole(id int, role string) error {
	role = strings.TrimSpace(role)

	if role != "user" && role != "developer" && role != "admin" {
		Logger.Warn("invalid user role",
			zap.Int("user_id", id),
			zap.String("role", role),
		)

		return errors.New("invalid role")
	}

	if err := s.Repo.UpdateUserRole(id, role); err != nil {
		Logger.Error("failed to update user role in repository",
			zap.Int("user_id", id),
			zap.String("role", role),
			zap.Error(err),
		)

		return err
	}

	Logger.Info("user role updated",
		zap.Int("user_id", id),
		zap.String("role", role),
	)

	return nil
}

func (s *AdminService) GetOrders() ([]Order, error) {
	orders, err := s.Repo.GetOrders()
	if err != nil {
		Logger.Error("failed to get orders from repository", zap.Error(err))
		return nil, err
	}

	return orders, nil
}

func (s *AdminService) UpdateOrderStatus(id int, status string) error {
	status = strings.TrimSpace(status)

	if !isValidStatus(status) {
		Logger.Warn("invalid order status",
			zap.Int("order_id", id),
			zap.String("status", status),
		)

		return errors.New("invalid status")
	}

	if err := s.Repo.UpdateOrderStatus(id, status); err != nil {
		Logger.Error("failed to update order status in repository",
			zap.Int("order_id", id),
			zap.String("status", status),
			zap.Error(err),
		)

		return err
	}

	Logger.Info("order status updated",
		zap.Int("order_id", id),
		zap.String("status", status),
	)

	return nil
}

func (s *AdminService) GetCustomOrders() ([]CustomOrder, error) {
	orders, err := s.Repo.GetCustomOrders()
	if err != nil {
		Logger.Error("failed to get custom orders from repository", zap.Error(err))
		return nil, err
	}

	return orders, nil
}

func (s *AdminService) UpdateCustomOrderStatus(id int, status string) error {
	status = strings.TrimSpace(status)

	if !isValidStatus(status) {
		Logger.Warn("invalid custom order status",
			zap.Int("custom_order_id", id),
			zap.String("status", status),
		)

		return errors.New("invalid status")
	}

	if err := s.Repo.UpdateCustomOrderStatus(id, status); err != nil {
		Logger.Error("failed to update custom order status in repository",
			zap.Int("custom_order_id", id),
			zap.String("status", status),
			zap.Error(err),
		)

		return err
	}

	Logger.Info("custom order status updated",
		zap.Int("custom_order_id", id),
		zap.String("status", status),
	)

	return nil
}

func (s *AdminService) GetModels() ([]Model, error) {
	models, err := s.Repo.GetModels()
	if err != nil {
		Logger.Error("failed to get models from repository", zap.Error(err))
		return nil, err
	}

	return models, nil
}

func (s *AdminService) CreateModel(input ModelInput) (*Model, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	input.Category = strings.TrimSpace(input.Category)

	if input.Title == "" {
		Logger.Warn("empty model title")
		return nil, errors.New("title is required")
	}

	if input.Category == "" {
		Logger.Warn("empty model category",
			zap.String("title", input.Title),
		)

		return nil, errors.New("category is required")
	}

	if input.Price <= 0 {
		Logger.Warn("invalid model price",
			zap.String("title", input.Title),
			zap.Int("price", input.Price),
		)

		return nil, errors.New("price must be greater than zero")
	}

	if input.IsDiscounted && input.DiscountPrice <= 0 {
		Logger.Warn("invalid discount price",
			zap.String("title", input.Title),
			zap.Int("price", input.Price),
			zap.Int("discount_price", input.DiscountPrice),
		)

		return nil, errors.New("discount price must be greater than zero")
	}

	model, err := s.Repo.CreateModel(input)
	if err != nil {
		Logger.Error("failed to create model in repository",
			zap.String("title", input.Title),
			zap.String("category", input.Category),
			zap.Int("price", input.Price),
			zap.Error(err),
		)

		return nil, err
	}

	Logger.Info("model created",
		zap.Int("model_id", model.ID),
		zap.String("title", model.Title),
		zap.String("category", model.Category),
		zap.Int("price", model.Price),
	)

	return model, nil
}

func (s *AdminService) UpdateModel(id int, input ModelInput) (*Model, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	input.Category = strings.TrimSpace(input.Category)

	if input.Title == "" {
		Logger.Warn("empty model title on update",
			zap.Int("model_id", id),
		)

		return nil, errors.New("title is required")
	}

	if input.Category == "" {
		Logger.Warn("empty model category on update",
			zap.Int("model_id", id),
			zap.String("title", input.Title),
		)

		return nil, errors.New("category is required")
	}

	if input.Price <= 0 {
		Logger.Warn("invalid model price on update",
			zap.Int("model_id", id),
			zap.String("title", input.Title),
			zap.Int("price", input.Price),
		)

		return nil, errors.New("price must be greater than zero")
	}

	if input.IsDiscounted && input.DiscountPrice <= 0 {
		Logger.Warn("invalid discount price on update",
			zap.Int("model_id", id),
			zap.String("title", input.Title),
			zap.Int("price", input.Price),
			zap.Int("discount_price", input.DiscountPrice),
		)

		return nil, errors.New("discount price must be greater than zero")
	}

	model, err := s.Repo.UpdateModel(id, input)
	if err != nil {
		Logger.Error("failed to update model in repository",
			zap.Int("model_id", id),
			zap.String("title", input.Title),
			zap.String("category", input.Category),
			zap.Int("price", input.Price),
			zap.Error(err),
		)

		return nil, err
	}

	Logger.Info("model updated",
		zap.Int("model_id", model.ID),
		zap.String("title", model.Title),
		zap.String("category", model.Category),
		zap.Int("price", model.Price),
	)

	return model, nil
}

func (s *AdminService) DeleteModel(id int) error {
	if err := s.Repo.DeleteModel(id); err != nil {
		Logger.Error("failed to delete model in repository",
			zap.Int("model_id", id),
			zap.Error(err),
		)

		return err
	}

	Logger.Info("model deleted",
		zap.Int("model_id", id),
	)

	return nil
}

func isValidStatus(status string) bool {
	switch status {
	case "pending", "in_progress", "processing", "success", "completed", "canceled", "cancelled", "rejected":
		return true
	default:
		return false
	}
}
