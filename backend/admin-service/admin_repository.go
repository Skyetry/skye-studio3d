package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type AdminRepository struct {
	DB *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{DB: db}
}

func (r *AdminRepository) GetUsers() ([]User, error) {
	query := `
		SELECT id, name, email, role, created_at
		FROM users
		ORDER BY id DESC
	`

	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
		Logger.Error("failed to query users", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	users := []User{}

	for rows.Next() {
		var user User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Role,
			&user.CreatedAt,
		)

		if err != nil {
			Logger.Error("failed to scan user row", zap.Error(err))
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("users rows error", zap.Error(err))
		return nil, err
	}

	return users, nil
}

func (r *AdminRepository) UpdateUserRole(id int, role string) error {
	query := `
		UPDATE users
		SET role = $1
		WHERE id = $2
	`

	_, err := r.DB.Exec(context.Background(), query, role, id)
	if err != nil {
		Logger.Error("failed to update user role in database",
			zap.Int("user_id", id),
			zap.String("role", role),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (r *AdminRepository) GetOrders() ([]Order, error) {
	query := `
		SELECT id, user_email, total_price, status, created_at
		FROM orders
		ORDER BY id DESC
	`

	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
		Logger.Error("failed to query orders", zap.Error(err))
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
			&order.CreatedAt,
		)

		if err != nil {
			Logger.Error("failed to scan order row", zap.Error(err))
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
		Logger.Error("orders rows error", zap.Error(err))
		return nil, err
	}

	return orders, nil
}

func (r *AdminRepository) GetOrderItems(orderID int) ([]OrderItem, error) {
	query := `
		SELECT
			oi.id,
			oi.model_id,
			COALESCE(m.title, ''),
			COALESCE(m.image_url, ''),
			oi.quantity,
			oi.price
		FROM order_items oi
		LEFT JOIN models m ON m.id = oi.model_id
		WHERE oi.order_id = $1
		ORDER BY oi.id
	`

	rows, err := r.DB.Query(context.Background(), query, orderID)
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

func (r *AdminRepository) UpdateOrderStatus(id int, status string) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`

	_, err := r.DB.Exec(context.Background(), query, status, id)
	if err != nil {
		Logger.Error("failed to update order status in database",
			zap.Int("order_id", id),
			zap.String("status", status),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (r *AdminRepository) GetCustomOrders() ([]CustomOrder, error) {
	query := `
		SELECT id, user_email, description, COALESCE(image_url, ''), status, created_at
		FROM custom_orders
		ORDER BY id DESC
	`

	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
		Logger.Error("failed to query custom orders", zap.Error(err))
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
			&order.CreatedAt,
		)

		if err != nil {
			Logger.Error("failed to scan custom order row", zap.Error(err))
			return nil, err
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("custom orders rows error", zap.Error(err))
		return nil, err
	}

	return orders, nil
}

func (r *AdminRepository) UpdateCustomOrderStatus(id int, status string) error {
	query := `
		UPDATE custom_orders
		SET status = $1
		WHERE id = $2
	`

	_, err := r.DB.Exec(context.Background(), query, status, id)
	if err != nil {
		Logger.Error("failed to update custom order status in database",
			zap.Int("custom_order_id", id),
			zap.String("status", status),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (r *AdminRepository) GetModels() ([]Model, error) {
	query := `
		SELECT id, title, image_url, category, price,
		       is_discounted, discount_price, views, comments, stars, created_at
		FROM models
		ORDER BY id DESC
	`

	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
		Logger.Error("failed to query models", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	models := []Model{}

	for rows.Next() {
		var model Model

		err := rows.Scan(
			&model.ID,
			&model.Title,
			&model.ImageURL,
			&model.Category,
			&model.Price,
			&model.IsDiscounted,
			&model.DiscountPrice,
			&model.Views,
			&model.Comments,
			&model.Stars,
			&model.CreatedAt,
		)

		if err != nil {
			Logger.Error("failed to scan model row", zap.Error(err))
			return nil, err
		}

		models = append(models, model)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("models rows error", zap.Error(err))
		return nil, err
	}

	return models, nil
}

func (r *AdminRepository) CreateModel(input ModelInput) (*Model, error) {
	query := `
		INSERT INTO models (
			title,
			image_url,
			category,
			price,
			is_discounted,
			discount_price,
			views,
			comments,
			stars
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, title, image_url, category, price,
		          is_discounted, discount_price, views, comments, stars, created_at
	`

	var model Model

	err := r.DB.QueryRow(
		context.Background(),
		query,
		input.Title,
		input.ImageURL,
		input.Category,
		input.Price,
		input.IsDiscounted,
		input.DiscountPrice,
		input.Views,
		input.Comments,
		input.Stars,
	).Scan(
		&model.ID,
		&model.Title,
		&model.ImageURL,
		&model.Category,
		&model.Price,
		&model.IsDiscounted,
		&model.DiscountPrice,
		&model.Views,
		&model.Comments,
		&model.Stars,
		&model.CreatedAt,
	)

	if err != nil {
		Logger.Error("failed to create model in database",
			zap.String("title", input.Title),
			zap.String("category", input.Category),
			zap.Int("price", input.Price),
			zap.Error(err),
		)
		return nil, err
	}

	return &model, nil
}

func (r *AdminRepository) UpdateModel(id int, input ModelInput) (*Model, error) {
	query := `
		UPDATE models
		SET title = $1,
		    image_url = $2,
		    category = $3,
		    price = $4,
		    is_discounted = $5,
		    discount_price = $6,
		    views = $7,
		    comments = $8,
		    stars = $9
		WHERE id = $10
		RETURNING id, title, image_url, category, price,
		          is_discounted, discount_price, views, comments, stars, created_at
	`

	var model Model

	err := r.DB.QueryRow(
		context.Background(),
		query,
		input.Title,
		input.ImageURL,
		input.Category,
		input.Price,
		input.IsDiscounted,
		input.DiscountPrice,
		input.Views,
		input.Comments,
		input.Stars,
		id,
	).Scan(
		&model.ID,
		&model.Title,
		&model.ImageURL,
		&model.Category,
		&model.Price,
		&model.IsDiscounted,
		&model.DiscountPrice,
		&model.Views,
		&model.Comments,
		&model.Stars,
		&model.CreatedAt,
	)

	if err != nil {
		Logger.Error("failed to update model in database",
			zap.Int("model_id", id),
			zap.String("title", input.Title),
			zap.String("category", input.Category),
			zap.Int("price", input.Price),
			zap.Error(err),
		)
		return nil, err
	}

	return &model, nil
}

func (r *AdminRepository) DeleteModel(id int) error {
	query := `
		DELETE FROM models
		WHERE id = $1
	`

	_, err := r.DB.Exec(context.Background(), query, id)
	if err != nil {
		Logger.Error("failed to delete model from database",
			zap.Int("model_id", id),
			zap.Error(err),
		)
		return err
	}

	return nil
}
