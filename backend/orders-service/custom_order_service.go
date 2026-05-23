package main

import (
	"errors"
	"strings"

	"go.uber.org/zap"
)

type CustomOrderStore interface {
	CreateCustomOrder(order CustomOrder) error
	GetCustomOrdersByEmail(email string) ([]CustomOrder, error)
}

type CustomOrderService struct {
	Repo CustomOrderStore
}

func NewCustomOrderService(repo CustomOrderStore) *CustomOrderService {
	return &CustomOrderService{Repo: repo}
}

func (s *CustomOrderService) CreateCustomOrder(order CustomOrder) error {
	order.UserEmail = strings.TrimSpace(order.UserEmail)
	order.Description = strings.TrimSpace(order.Description)
	order.ImageURL = strings.TrimSpace(order.ImageURL)

	if order.UserEmail == "" {
		Logger.Warn("create custom order validation failed: empty email")
		return errors.New("email is required")
	}

	if len(order.Description) < 5 {
		Logger.Warn("create custom order validation failed: short description",
			zap.String("user_email", order.UserEmail),
		)
		return errors.New("description is too short")
	}

	order.Status = "pending"

	if err := s.Repo.CreateCustomOrder(order); err != nil {
		Logger.Error("failed to create custom order in repository",
			zap.String("user_email", order.UserEmail),
			zap.Error(err),
		)
		return err
	}

	Logger.Info("custom order created in service",
		zap.String("user_email", order.UserEmail),
	)

	return nil
}

func (s *CustomOrderService) GetCustomOrdersByEmail(email string) ([]CustomOrder, error) {
	email = strings.TrimSpace(email)

	if email == "" {
		Logger.Warn("get custom orders validation failed: empty email")
		return nil, errors.New("email is required")
	}

	orders, err := s.Repo.GetCustomOrdersByEmail(email)
	if err != nil {
		Logger.Error("failed to get custom orders from repository",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, err
	}

	return orders, nil
}
