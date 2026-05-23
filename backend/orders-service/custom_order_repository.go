package main

import (
	"context"

	"go.uber.org/zap"
)

type CustomOrderRepository struct {
	DB DBTX
}

func NewCustomOrderRepository(db DBTX) *CustomOrderRepository {
	return &CustomOrderRepository{DB: db}
}

func (r *CustomOrderRepository) CreateCustomOrder(order CustomOrder) error {
	query := `
		INSERT INTO custom_orders (
			user_email,
			description,
			image_url,
			status
		)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		order.UserEmail,
		order.Description,
		order.ImageURL,
		order.Status,
	)

	if err != nil {
		Logger.Error("failed to insert custom order",
			zap.String("user_email", order.UserEmail),
			zap.String("status", order.Status),
			zap.Error(err),
		)
		return err
	}

	Logger.Info("custom order inserted into database",
		zap.String("user_email", order.UserEmail),
		zap.String("status", order.Status),
	)

	return nil
}

func (r *CustomOrderRepository) GetCustomOrdersByEmail(email string) ([]CustomOrder, error) {
	query := `
		SELECT id, user_email, description, image_url, status
		FROM custom_orders
		WHERE user_email = $1
	`

	rows, err := r.DB.Query(
		context.Background(),
		query,
		email,
	)

	if err != nil {
		Logger.Error("failed to query custom orders by email",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, err
	}

	defer rows.Close()

	orders := []CustomOrder{}

	for rows.Next() {
		var order CustomOrder

		err := rows.Scan(
			&order.ID,
			&order.UserEmail,
			&order.Description,
			&order.ImageURL,
			&order.Status,
		)

		if err != nil {
			Logger.Error("failed to scan custom order row",
				zap.String("email", email),
				zap.Error(err),
			)
			return nil, err
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("custom orders rows error",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, err
	}

	return orders, nil
}
