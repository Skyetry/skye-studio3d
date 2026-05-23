package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func setupModelsRouterTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func newModelsRouterForTest() *gin.Engine {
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
		model: &Model{
			ID:       1,
			Title:    "Magic girl",
			Category: "characters",
			Price:    13999,
		},
	}

	service := NewModelService(repo)
	handler := NewModelHandler(service)

	return BuildModelsRouter(handler)
}

func TestBuildModelsRouterGetModelsRoute(t *testing.T) {
	setupModelsRouterTest()

	router := newModelsRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/models", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildModelsRouterGetModelsByCategoryRoute(t *testing.T) {
	setupModelsRouterTest()

	router := newModelsRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/models?category=characters", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildModelsRouterGetModelByIDRoute(t *testing.T) {
	setupModelsRouterTest()

	router := newModelsRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/models/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildModelsRouterGetModelByInvalidIDRoute(t *testing.T) {
	setupModelsRouterTest()

	router := newModelsRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/models/abc", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestBuildModelsRouterNotFound(t *testing.T) {
	setupModelsRouterTest()

	router := newModelsRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestBuildModelsRouterCorsPreflight(t *testing.T) {
	setupModelsRouterTest()

	router := newModelsRouterForTest()

	req := httptest.NewRequest(http.MethodOptions, "/models", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}
