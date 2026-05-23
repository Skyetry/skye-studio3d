package main

import (
	"context"

	"go.uber.org/zap"
)

type ModelRepository struct {
	DB DBTX
}

func NewModelRepository(db DBTX) *ModelRepository {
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
		Logger.Error("failed to query all models", zap.Error(err))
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
		Logger.Warn("failed to query model by id",
			zap.Int("model_id", id),
			zap.Error(err),
		)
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
		Logger.Error("failed to query models by category",
			zap.String("category", category),
			zap.Error(err),
		)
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
			Logger.Error("failed to scan model row by category",
				zap.String("category", category),
				zap.Error(err),
			)
			return nil, err
		}

		models = append(models, model)
	}

	if err := rows.Err(); err != nil {
		Logger.Error("models by category rows error",
			zap.String("category", category),
			zap.Error(err),
		)
		return nil, err
	}

	return models, nil
}
