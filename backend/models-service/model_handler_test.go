package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func setupModelHandlerTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func newModelTestRouter(repo *MockModelRepository) *gin.Engine {
	service := NewModelService(repo)
	handler := NewModelHandler(service)

	router := gin.New()
	router.GET("/models", handler.GetModels)
	router.GET("/models/:id", handler.GetModelByID)

	return router
}

func TestModelHandlerGetModelsSuccess(t *testing.T) {
	setupModelHandlerTest()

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

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestModelHandlerGetModelsByCategorySuccess(t *testing.T) {
	setupModelHandlerTest()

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

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models?category=characters", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestModelHandlerGetModelsRepositoryError(t *testing.T) {
	setupModelHandlerTest()

	repo := &MockModelRepository{
		getAllErr: errTestDatabase,
	}

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func TestModelHandlerGetModelByIDSuccess(t *testing.T) {
	setupModelHandlerTest()

	repo := &MockModelRepository{
		model: &Model{
			ID:       1,
			Title:    "Magic girl",
			Category: "characters",
			Price:    13999,
		},
	}

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestModelHandlerGetModelByIDInvalidID(t *testing.T) {
	setupModelHandlerTest()

	repo := &MockModelRepository{}
	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models/abc", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestModelHandlerGetModelByIDNotFound(t *testing.T) {
	setupModelHandlerTest()

	repo := &MockModelRepository{
		getByIDErr: errTestNotFound,
	}

	router := newModelTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/models/999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}
