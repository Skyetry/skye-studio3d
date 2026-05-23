package main

import (
	"errors"
	"strings"

	"go.uber.org/zap"
)

type OrderStore interface {
	CreateOrder(order Order) error
	GetOrdersByEmail(email string) ([]Order, error)
}

type OrderService struct {
	Repo OrderStore
}

func NewOrderService(repo OrderStore) *OrderService {
	return &OrderService{Repo: repo}
}

func (s *OrderService) CreateOrder(order Order) error {
	order.UserEmail = strings.TrimSpace(order.UserEmail)

	if order.UserEmail == "" {
		Logger.Warn("create order validation failed: empty email")
		return errors.New("email is required")
	}

	if order.TotalPrice <= 0 {
		Logger.Warn("create order validation failed: invalid total price",
			zap.String("user_email", order.UserEmail),
			zap.Int("total_price", order.TotalPrice),
		)
		return errors.New("total price must be greater than zero")
	}

	if len(order.Items) == 0 {
		Logger.Warn("create order validation failed: empty items",
			zap.String("user_email", order.UserEmail),
		)
		return errors.New("order items are required")
	}

	for _, item := range order.Items {
		if item.ModelID <= 0 {
			Logger.Warn("create order validation failed: invalid model id",
				zap.String("user_email", order.UserEmail),
				zap.Int("model_id", item.ModelID),
			)
			return errors.New("invalid model id")
		}

		if item.Quantity <= 0 {
			Logger.Warn("create order validation failed: invalid quantity",
				zap.String("user_email", order.UserEmail),
				zap.Int("model_id", item.ModelID),
				zap.Int("quantity", item.Quantity),
			)
			return errors.New("quantity must be greater than zero")
		}

		if item.Price <= 0 {
			Logger.Warn("create order validation failed: invalid item price",
				zap.String("user_email", order.UserEmail),
				zap.Int("model_id", item.ModelID),
				zap.Int("price", item.Price),
			)
			return errors.New("item price must be greater than zero")
		}
	}

	order.Status = "success"

	if err := s.Repo.CreateOrder(order); err != nil {
		Logger.Error("failed to create order in repository",
			zap.String("user_email", order.UserEmail),
			zap.Int("total_price", order.TotalPrice),
			zap.Int("items_count", len(order.Items)),
			zap.Error(err),
		)
		return err
	}

	Logger.Info("order created in service",
		zap.String("user_email", order.UserEmail),
		zap.Int("total_price", order.TotalPrice),
		zap.Int("items_count", len(order.Items)),
	)

	return nil
}

func (s *OrderService) GetOrdersByEmail(email string) ([]Order, error) {
	email = strings.TrimSpace(email)

	if email == "" {
		Logger.Warn("get orders validation failed: empty email")
		return nil, errors.New("email is required")
	}

	orders, err := s.Repo.GetOrdersByEmail(email)
	if err != nil {
		Logger.Error("failed to get orders from repository",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, err
	}

	return orders, nil
}
