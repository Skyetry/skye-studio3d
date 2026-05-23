package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestOrderHandlerCreateOrderRepositoryError(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{
		createErr: errors.New("database error"),
	}

	router := newOrderTestRouter(repo)

	w := sendOrderJSONRequest(router, http.MethodPost, "/orders", validOrder())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestOrderHandlerGetOrdersRepositoryError(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{
		getErr: errors.New("database error"),
	}

	router := newOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/orders?email=test@mail.com", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestOrderHandlerCreateOrderEmptyEmail(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{}
	router := newOrderTestRouter(repo)

	order := validOrder()
	order.UserEmail = ""

	w := sendOrderJSONRequest(router, http.MethodPost, "/orders", order)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestOrderHandlerCreateOrderEmptyItems(t *testing.T) {
	setupOrderHandlerTest()

	repo := &MockOrderRepository{}
	router := newOrderTestRouter(repo)

	order := validOrder()
	order.Items = []OrderItem{}

	w := sendOrderJSONRequest(router, http.MethodPost, "/orders", order)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCustomOrderHandlerCreateCustomOrderRepositoryError(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{
		createErr: errors.New("database error"),
	}

	router := newCustomOrderTestRouter(repo)

	w := sendCustomOrderJSONRequest(router, http.MethodPost, "/custom-orders", validCustomOrder())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCustomOrderHandlerGetCustomOrdersRepositoryError(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{
		getErr: errors.New("database error"),
	}

	router := newCustomOrderTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/custom-orders?email=test@mail.com", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCustomOrderHandlerCreateCustomOrderEmptyEmail(t *testing.T) {
	setupCustomOrderHandlerTest()

	repo := &MockCustomOrderRepository{}
	router := newCustomOrderTestRouter(repo)

	order := validCustomOrder()
	order.UserEmail = ""

	w := sendCustomOrderJSONRequest(router, http.MethodPost, "/custom-orders", order)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRequestLoggerOrdersService(t *testing.T) {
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
