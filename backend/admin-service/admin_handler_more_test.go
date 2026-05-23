package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAdminHandlerGetOrdersError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		getOrdersErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateOrderStatusInvalidJSON(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodPatch, "/admin/orders/1/status", bytes.NewBufferString(`{"status":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateOrderStatusRepositoryError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		updateOrderErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	body := UpdateStatusRequest{
		Status: "success",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/orders/1/status", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerGetCustomOrdersError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		getCustomOrdersErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/custom-orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateCustomOrderStatusInvalidJSON(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodPatch, "/admin/custom-orders/1/status", bytes.NewBufferString(`{"status":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateCustomOrderStatusInvalidStatus(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	body := UpdateStatusRequest{
		Status: "bad_status",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/custom-orders/1/status", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateCustomOrderStatusRepositoryError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		updateCustomErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	body := UpdateStatusRequest{
		Status: "pending",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/custom-orders/1/status", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerGetModelsError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		getModelsErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/models", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestAdminHandlerCreateModelRepositoryError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		createModelErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	w := sendAdminJSONRequest(router, http.MethodPost, "/admin/models", validModelInput())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateModelInvalidJSON(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodPatch, "/admin/models/1", bytes.NewBufferString(`{"title":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateModelRepositoryError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		updateModelErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/models/1", validModelInput())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerDeleteModelRepositoryError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		deleteModelErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	req := httptest.NewRequest(http.MethodDelete, "/admin/models/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateUserRoleInvalidJSON(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodPatch, "/admin/users/1/role", bytes.NewBufferString(`{"role":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerUpdateUserRoleRepositoryError(t *testing.T) {
	setupAdminHandlerTest()

	repo := &MockAdminRepository{
		updateUserRoleErr: errors.New("database error"),
	}

	router := newAdminHandlerTestRouter(repo)

	body := UpdateRoleRequest{
		Role: "admin",
	}

	w := sendAdminJSONRequest(router, http.MethodPatch, "/admin/users/1/role", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAdminHandlerMethodNotFound(t *testing.T) {
	setupAdminHandlerTest()

	router := newAdminHandlerTestRouter(&MockAdminRepository{})

	req := httptest.NewRequest(http.MethodGet, "/admin/unknown", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestAdminHandlerEmptyRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	req := httptest.NewRequest(http.MethodGet, "/nothing", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}
