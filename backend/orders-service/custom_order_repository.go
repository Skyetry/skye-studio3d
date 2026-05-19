package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomOrderRepository struct {
	DB *pgxpool.Pool
}

func NewCustomOrderRepository(db *pgxpool.Pool) *CustomOrderRepository {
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

	return err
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
			return nil, err
		}

		orders = append(orders, order)
	}

	return orders, nil
}
