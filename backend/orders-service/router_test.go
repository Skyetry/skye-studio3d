package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func setupOrdersRouterTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func newOrdersRouterForTest() *gin.Engine {
	orderRepo := &MockOrderRepository{
		orders: []Order{
			validOrder(),
		},
	}

	orderService := NewOrderService(orderRepo)
	orderHandler := NewOrderHandler(orderService)

	customOrderRepo := &MockCustomOrderRepository{
		orders: []CustomOrder{
			validCustomOrder(),
		},
	}

	customOrderService := NewCustomOrderService(customOrderRepo)
	customOrderHandler := NewCustomOrderHandler(customOrderService)

	return BuildOrdersRouter(orderHandler, customOrderHandler)
}

func TestBuildOrdersRouterGetOrdersRoute(t *testing.T) {
	setupOrdersRouterTest()

	router := newOrdersRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/orders?email=test@mail.com", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildOrdersRouterCreateOrderRoute(t *testing.T) {
	setupOrdersRouterTest()

	router := newOrdersRouterForTest()

	w := sendOrderJSONRequest(router, http.MethodPost, "/orders", validOrder())

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildOrdersRouterGetCustomOrdersRoute(t *testing.T) {
	setupOrdersRouterTest()

	router := newOrdersRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/custom-orders?email=test@mail.com", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildOrdersRouterCreateCustomOrderRoute(t *testing.T) {
	setupOrdersRouterTest()

	router := newOrdersRouterForTest()

	w := sendCustomOrderJSONRequest(router, http.MethodPost, "/custom-orders", validCustomOrder())

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildOrdersRouterNotFound(t *testing.T) {
	setupOrdersRouterTest()

	router := newOrdersRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestBuildOrdersRouterCorsPreflight(t *testing.T) {
	setupOrdersRouterTest()

	router := newOrdersRouterForTest()

	req := httptest.NewRequest(http.MethodOptions, "/orders", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}
