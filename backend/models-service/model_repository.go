package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ModelRepository struct {
	DB *pgxpool.Pool
}

func NewModelRepository(db *pgxpool.Pool) *ModelRepository {
	return &ModelRepository{DB: db}
}

func (r *ModelRepository) GetAllModels() ([]Model, error) {
	query := `
		SELECT id, title, image_url, category, price,
		       is_discounted, discount_price, views, comments, stars
		FROM models
	`

	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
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
		)

		if err != nil {
			return nil, err
		}

		models = append(models, model)
	}

	return models, nil
}

func (r *ModelRepository) GetModelByID(id int) (*Model, error) {
	query := `
		SELECT id, title, image_url, category, price,
		       is_discounted, discount_price, views, comments, stars
		FROM models
		WHERE id = $1
	`

	var model Model

	err := r.DB.QueryRow(
		context.Background(),
		query,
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
	)

	if err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ModelRepository) GetModelsByCategory(category string) ([]Model, error) {
	query := `
		SELECT id, title, image_url, category, price,
		       is_discounted, discount_price, views, comments, stars
		FROM models
		WHERE category = $1
	`

	rows, err := r.DB.Query(context.Background(), query, category)
	if err != nil {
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
		)

		if err != nil {
			return nil, err
		}

		models = append(models, model)
	}

	return models, nil
}
