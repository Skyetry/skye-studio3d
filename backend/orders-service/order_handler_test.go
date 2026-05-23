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

func setupOrderHandlerTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func newOrderTestRouter(repo *MockOrderRepository) *gin.Engine {
	service := NewOrderService(repo)
	handler := NewOrderHandler(service)

	router := gin.New()
	router.POST("/orders", handler.CreateOrder)
	router.GET("/orders", handler.GetOrdersByEmail)

	return router
}

func sendOrderJSONRequest(router *gin.Engine, method string, path string, body any) *httptest.ResponseRecorder {
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestOrderHandlerCreateOrderSuccess(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{}
	router := newOrderTestRouter(repo)

	w := sendOrderJSONRequest(router, http.MethodPost, "/orders", validOrder())

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestOrderHandlerCreateOrderInvalidJSON(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{}
	router := newOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(`{"userEmail":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestOrderHandlerCreateOrderServiceError(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{}
	router := newOrderTestRouter(repo)

	order := validOrder()
	order.TotalPrice = 0

	w := sendOrderJSONRequest(router, http.MethodPost, "/orders", order)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestOrderHandlerGetOrdersByEmailSuccess(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{
		orders: []Order{
			validOrder(),
		},
	}

	router := newOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/orders?email=test@mail.com", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestOrderHandlerGetOrdersByEmailError(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{}
	router := newOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}
