package main

import (
	"errors"
	"testing"

	"go.uber.org/zap"
)

type MockModelRepository struct {
	models     []Model
	model      *Model
	getAllErr  error
	getByIDErr error
	getCatErr  error
}

func (m *MockModelRepository) GetAllModels() ([]Model, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}

	return m.models, nil
}

func (m *MockModelRepository) GetModelByID(id int) (*Model, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}

	return m.model, nil
}

func (m *MockModelRepository) GetModelsByCategory(category string) ([]Model, error) {
	if m.getCatErr != nil {
		return nil, m.getCatErr
	}

	filtered := []Model{}

	for _, model := range m.models {
		if model.Category == category {
			filtered = append(filtered, model)
		}
	}

	return filtered, nil
}

func setupModelServiceTest() {
	Logger = zap.NewNop()
}

func TestGetAllModelsSuccess(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		models: []Model{
			{
				ID:       1,
				Title:    "Magic girl",
				Category: "characters",
				Price:    13999,
			},
			{
				ID:       2,
				Title:    "House",
				Category: "architectures",
				Price:    8999,
			},
		},
	}

	service := NewModelService(repo)

	models, err := service.GetAllModels()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
}

func TestGetAllModelsRepositoryError(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		getAllErr: errors.New("database error"),
	}

	service := NewModelService(repo)

	_, err := service.GetAllModels()
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestGetModelByIDSuccess(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		model: &Model{
			ID:       1,
			Title:    "Magic girl",
			Category: "characters",
			Price:    13999,
		},
	}

	service := NewModelService(repo)

	model, err := service.GetModelByID(1)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if model.ID != 1 {
		t.Fatalf("expected model id 1, got %d", model.ID)
	}
}

func TestGetModelByIDInvalidID(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{}
	service := NewModelService(repo)

	_, err := service.GetModelByID(0)
	if err == nil {
		t.Fatal("expected invalid model id error")
	}
}

func TestGetModelByIDRepositoryError(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		getByIDErr: errors.New("model not found"),
	}

	service := NewModelService(repo)

	_, err := service.GetModelByID(999)
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestGetModelsByCategorySuccess(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		models: []Model{
			{
				ID:       1,
				Title:    "Magic girl",
				Category: "characters",
				Price:    13999,
			},
			{
				ID:       2,
				Title:    "House",
				Category: "architectures",
				Price:    8999,
			},
		},
	}

	service := NewModelService(repo)

	models, err := service.GetModelsByCategory("characters")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(models))
	}

	if models[0].Category != "characters" {
		t.Fatalf("expected category characters, got %s", models[0].Category)
	}
}

func TestGetModelsByCategoryEmptyCategory(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{}
	service := NewModelService(repo)

	_, err := service.GetModelsByCategory("")
	if err == nil {
		t.Fatal("expected category error")
	}
}

func TestGetModelsByCategoryRepositoryError(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		getCatErr: errors.New("database error"),
	}

	service := NewModelService(repo)

	_, err := service.GetModelsByCategory("characters")
	if err == nil {
		t.Fatal("expected repository error")
	}
}
