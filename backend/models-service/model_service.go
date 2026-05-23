package main

import (
	"errors"
	"strings"

	"go.uber.org/zap"
)

type ModelStore interface {
	GetAllModels() ([]Model, error)
	GetModelByID(id int) (*Model, error)
	GetModelsByCategory(category string) ([]Model, error)
}

type ModelService struct {
	Repo ModelStore
}

func NewModelService(repo ModelStore) *ModelService {
	return &ModelService{Repo: repo}
}

func (s *ModelService) GetAllModels() ([]Model, error) {
	models, err := s.Repo.GetAllModels()
	if err != nil {
		Logger.Error("failed to get all models from repository", zap.Error(err))
		return nil, err
	}

	return models, nil
}

func (s *ModelService) GetModelByID(id int) (*Model, error) {
	if id <= 0 {
		Logger.Warn("invalid model id in service", zap.Int("model_id", id))
		return nil, errors.New("invalid model id")
	}

	model, err := s.Repo.GetModelByID(id)
	if err != nil {
		Logger.Warn("failed to get model by id from repository",
			zap.Int("model_id", id),
			zap.Error(err),
		)
		return nil, err
	}

	return model, nil
}

func (s *ModelService) GetModelsByCategory(category string) ([]Model, error) {
	category = strings.TrimSpace(category)

	if category == "" {
		Logger.Warn("empty category in service")
		return nil, errors.New("category is required")
	}

	models, err := s.Repo.GetModelsByCategory(category)
	if err != nil {
		Logger.Error("failed to get models by category from repository",
			zap.String("category", category),
			zap.Error(err),
		)
		return nil, err
	}

	return models, nil
}
