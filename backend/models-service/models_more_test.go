package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestRequestLoggerModelsService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()

	router := gin.New()
	router.Use(RequestLogger())

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestModelServiceGetAllModelsEmptyResult(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		models: []Model{},
	}

	service := NewModelService(repo)

	models, err := service.GetAllModels()
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 0 {
		t.Fatalf("expected 0 models, got %d", len(models))
	}
}

func TestModelServiceGetModelByIDNegativeID(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{}
	service := NewModelService(repo)

	_, err := service.GetModelByID(-10)
	if err == nil {
		t.Fatal("expected invalid model id error")
	}
}

func TestModelServiceGetModelsByCategoryTrimSpaces(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{
		models: []Model{
			{
				ID:       1,
				Title:    "Magic girl",
				Category: "characters",
				Price:    13999,
			},
		},
	}

	service := NewModelService(repo)

	models, err := service.GetModelsByCategory(" characters ")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(models))
	}
}

func TestModelServiceGetModelsByCategoryOnlySpaces(t *testing.T) {
	setupModelServiceTest()

	repo := &MockModelRepository{}
	service := NewModelService(repo)

	_, err := service.GetModelsByCategory("    ")
	if err == nil {
		t.Fatal("expected category error")
	}
}

func TestModelHandlerGetModelsByCategoryRepositoryError(t *testing.T) {
	setupModelHandlerTest()

	repo := &MockModelRepository{
		getCatErr: errors.New("database error"),
	}

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models?category=characters", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestModelHandlerGetModelByIDRepositoryError(t *testing.T) {
	setupModelHandlerTest()

	repo := &MockModelRepository{
		getByIDErr: errors.New("database error"),
	}

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}
