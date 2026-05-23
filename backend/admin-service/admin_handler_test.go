package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func setupAdminHandlerTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func newAdminHandlerTestRouter(repo *MockAdminRepository) *gin.Engine {
	service := NewAdminService(repo)
	handler := NewAdminHandler(service)

	router := gin.New()

	router.GET("/admin/health", handler.Health)

	router.GET("/admin/users", handler.GetUsers)
	router.PATCH("/admin/users/:id/role", handler.UpdateUserRole)

	router.GET("/admin/orders", handler.GetOrders)
	router.PATCH("/admin/orders/:id/status", handler.UpdateOrderStatus)

	router.GET("/admin/custom-orders", handler.GetCustomOrders)
	router.PATCH("/admin/custom-orders/:id/status", handler.UpdateCustomOrderStatus)

	router.GET("/admin/models", handler.GetModels)
	router.POST("/admin/models", handler.CreateModel)
	router.PATCH("/admin/models/:id", handler.UpdateModel)
	router.DELETE("/admin/models/:id", handler.DeleteModel)

	return router
}

func sendAdminJSONRequest(router *gin.Engine, method string, path string, body any) *httptest.ResponseRecorder {
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestAdminHandlerHealth(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodGet, "/admin/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminHandlerGetUsersSuccess(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		users: []User{
			{ID: 1, Name: "skye", Email: "test@mail.com", Role: "admin"},
		},
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminHandlerGetUsersError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		getUsersErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateUserRoleSuccess(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{}
	router := newAdminHandlerTestRouter(repo)

	body := UpdateRoleRequest{
		Role: "admin",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/users/1/role", body)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestAdminHandlerUpdateUserRoleInvalidID(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateRoleRequest{
		Role: "admin",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/users/abc/role", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateUserRoleInvalidRole(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateRoleRequest{
		Role: "bad_role",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/users/1/role", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerGetOrdersSuccess(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		orders: []Order{
			{ID: 1, UserEmail: "test@mail.com", TotalPrice: 1000, Status: "success"},
		},
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateOrderStatusSuccess(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateStatusRequest{
		Status: "success",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/orders/1/status", body)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestAdminHandlerUpdateOrderStatusInvalidID(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateStatusRequest{
		Status: "success",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/orders/abc/status", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateOrderStatusInvalidStatus(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateStatusRequest{
		Status: "bad_status",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/orders/1/status", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerGetCustomOrdersSuccess(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		customOrders: []CustomOrder{
			{ID: 1, UserEmail: "test@mail.com", Description: "Need model", Status: "pending"},
		},
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/custom-orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateCustomOrderStatusSuccess(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateStatusRequest{
		Status: "in_progress",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/custom-orders/1/status", body)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestAdminHandlerUpdateCustomOrderStatusInvalidID(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateStatusRequest{
		Status: "pending",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/custom-orders/abc/status", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerGetModelsSuccess(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		models: []Model{
			{ID: 1, Title: "Magic girl", Category: "characters", Price: 13999},
		},
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/models", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminHandlerCreateModelSuccess(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	w := sendAdminJSONRequest(router, http.MethodPost, "/admin/models", validModelInput())

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestAdminHandlerCreateModelInvalidBody(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodPost, "/admin/models", bytes.NewBufferString(`{"title":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerCreateModelServiceError(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	input := validModelInput()
	input.Price = 0

	w := sendAdminJSONRequest(router, http.MethodPost, "/admin/models", input)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateModelSuccess(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/models/1", validModelInput())

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestAdminHandlerUpdateModelInvalidID(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/models/abc", validModelInput())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateModelServiceError(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	input := validModelInput()
	input.Title = ""

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/models/1", input)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerDeleteModelSuccess(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{}
	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodDelete, "/admin/models/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if repo.deletedModelID != 1 {
		t.Fatalf("expected deleted model id 1, got %d", repo.deletedModelID)
	}
}

func TestAdminHandlerDeleteModelInvalidID(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodDelete, "/admin/models/abc", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
