package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func setupCustomOrderHandlerTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func newCustomOrderTestRouter(repo *MockCustomOrderRepository) *gin.Engine {
	service := NewCustomOrderService(repo)
	handler := NewCustomOrderHandler(service)

	router := gin.New()
	router.POST("/custom-orders", handler.CreateCustomOrder)
	router.GET("/custom-orders", handler.GetCustomOrdersByEmail)

	return router
}

func sendCustomOrderJSONRequest(router *gin.Engine, method string, path string, body any) *httptest.ResponseRecorder {
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestCustomOrderHandlerCreateCustomOrderSuccess(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{}
	router := newCustomOrderTestRouter(repo)

	w := sendCustomOrderJSONRequest(router, http.MethodPost, "/custom-orders", validCustomOrder())

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestCustomOrderHandlerCreateCustomOrderInvalidJSON(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{}
	router := newCustomOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodPost, "/custom-orders", bytes.NewBufferString(`{"userEmail":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestCustomOrderHandlerCreateCustomOrderServiceError(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{}
	router := newCustomOrderTestRouter(repo)

	order := validCustomOrder()
	order.Description = "abc"

	w := sendCustomOrderJSONRequest(router, http.MethodPost, "/custom-orders", order)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestCustomOrderHandlerGetCustomOrdersByEmailSuccess(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{
		orders: []CustomOrder{
			validCustomOrder(),
		},
	}

	router := newCustomOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/custom-orders?email=test@mail.com", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestCustomOrderHandlerGetCustomOrdersByEmailError(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{}
	router := newCustomOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/custom-orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}
