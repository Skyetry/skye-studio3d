package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	DB *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) CreateOrder(order Order) error {
	query := `
		INSERT INTO orders (
			user_email,
			total_price,
			status
		)
		VALUES ($1, $2, $3)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		order.UserEmail,
		order.TotalPrice,
		order.Status,
	)

	return err
}

func (r *OrderRepository) GetOrdersByEmail(email string) ([]Order, error) {
	query := `
		SELECT id, user_email, total_price, status
		FROM orders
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

	orders := []Order{}

	for rows.Next() {
		var order Order

		err := rows.Scan(
			&order.ID,
			&order.UserEmail,
			&order.TotalPrice,
			&order.Status,
		)

		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	return orders, nil
}
