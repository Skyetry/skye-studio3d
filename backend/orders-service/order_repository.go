package main

import (
	"context"

	"go.uber.org/zap"
)

type OrderRepository struct {
	DB DBTX
}

func NewOrderRepository(db DBTX) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) CreateOrder(order Order) error {
	ctx := context.Background()

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		Logger.Error("failed to begin order transaction",
			zap.String("user_email", order.UserEmail),
			zap.Error(err),
		)
		return err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	var orderID int

	err = tx.QueryRow(
		ctx,
		`
		INSERT INTO orders (
			user_email,
			total_price,
			status
		)
		VALUES ($1, $2, $3)
		RETURNING id
		`,
		order.UserEmail,
		order.TotalPrice,
		order.Status,
	).Scan(&orderID)

	if err != nil {
		Logger.Error("failed to insert order",
			zap.String("user_email", order.UserEmail),
			zap.Int("total_price", order.TotalPrice),
			zap.String("status", order.Status),
			zap.Error(err),
		)
		return err
	}

	for _, item := range order.Items {
		_, err = tx.Exec(
			ctx,
			`
			INSERT INTO order_items (
				order_id,
				model_id,
				quantity,
				price
			)
			VALUES ($1, $2, $3, $4)
			`,
			orderID,
			item.ModelID,
			item.Quantity,
			item.Price,
		)

		if err != nil {
			Logger.Error("failed to insert order item",
				zap.Int("order_id", orderID),
				zap.Int("model_id", item.ModelID),
				zap.Int("quantity", item.Quantity),
				zap.Int("price", item.Price),
				zap.Error(err),
			)
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		Logger.Error("failed to commit order transaction",
			zap.Int("order_id", orderID),
			zap.Error(err),
		)
		return err
	}

	committed = true

	Logger.Info("order transaction committed",
		zap.Int("order_id", orderID),
		zap.String("user_email", order.UserEmail),
		zap.Int("items_count", len(order.Items)),
	)

	return nil
}

func (r *OrderRepository) GetOrdersByEmail(email string) ([]Order, error) {
	query := `
		SELECT id, user_email, total_price, status
		FROM orders
		WHERE user_email = $1
		ORDER BY id DESC
	`

	rows, err := r.DB.Query(
		context.Background(),
		query,
		email,
	)

	if err != nil {
		Logger.Error("failed to query orders by email",
			zap.String("email", email),
			zap.Error(err),
		)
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
			Logger.Error("failed to scan order row",
				zap.String("email", email),
				zap.Error(err),
			)
			return nil, err
		}

		items, err := r.GetOrderItems(order.ID)
		if err != nil {
			Logger.Error("failed to get order items",
				zap.Int("order_id", order.ID),
				zap.Error(err),
			)
			return nil, err
		}

		order.Items = items
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("orders rows error",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) GetOrderItems(orderID int) ([]OrderItem, error) {
	query := `
		SELECT 
			oi.id,
			oi.model_id,
			m.title,
			m.image_url,
			oi.quantity,
			oi.price
		FROM order_items oi
		JOIN models m ON m.id = oi.model_id
		WHERE oi.order_id = $1
	`

	rows, err := r.DB.Query(
		context.Background(),
		query,
		orderID,
	)

	if err != nil {
		Logger.Error("failed to query order items",
			zap.Int("order_id", orderID),
			zap.Error(err),
		)
		return nil, err
	}

	defer rows.Close()

	items := []OrderItem{}

	for rows.Next() {
		var item OrderItem

		err := rows.Scan(
			&item.ID,
			&item.ModelID,
			&item.Title,
			&item.ImageURL,
			&item.Quantity,
			&item.Price,
		)

		if err != nil {
			Logger.Error("failed to scan order item row",
				zap.Int("order_id", orderID),
				zap.Error(err),
			)
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("order items rows error",
			zap.Int("order_id", orderID),
			zap.Error(err),
		)
		return nil, err
	}

	return items, nil
}
