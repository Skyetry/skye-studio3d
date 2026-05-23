package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

func setupRouterTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func createRouterTestToken(t *testing.T, secret string, role string) string {
	t.Helper()

	claims := Claims{
		Email: "test@mail.com",
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	return tokenString
}

func newRouterForTest(secret string) *gin.Engine {
	repo := &MockAdminRepository{
		users: []User{
			{
				ID:    1,
				Name:  "skye",
				Email: "test@mail.com",
				Role:  "admin",
			},
		},
		orders: []Order{
			{
				ID:         1,
				UserEmail:  "test@mail.com",
				TotalPrice: 1000,
				Status:     "success",
			},
		},
		customOrders: []CustomOrder{
			{
				ID:          1,
				UserEmail:   "test@mail.com",
				Description: "Need model",
				Status:      "pending",
			},
		},
		models: []Model{
			{
				ID:       1,
				Title:    "Magic girl",
				Category: "characters",
				Price:    13999,
			},
		},
	}

	service := NewAdminService(repo)
	handler := NewAdminHandler(service)

	return BuildAdminRouter(handler, secret)
}

func TestBuildAdminRouterHealthRoute(t *testing.T) {
	setupRouterTest()

	router := newRouterForTest("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterSwaggerDocRoute(t *testing.T) {
	setupRouterTest()

	router := newRouterForTest("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/swagger/doc.json", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterProtectedRouteWithoutToken(t *testing.T) {
	setupRouterTest()

	router := newRouterForTest("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestBuildAdminRouterProtectedRouteWithAdminToken(t *testing.T) {
	setupRouterTest()

	secret := "secret"
	router := newRouterForTest(secret)
	token := createRouterTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterProductsAlias(t *testing.T) {
	setupRouterTest()

	secret := "secret"
	router := newRouterForTest(secret)
	token := createRouterTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/products", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterOrdersRoute(t *testing.T) {
	setupRouterTest()

	secret := "secret"
	router := newRouterForTest(secret)
	token := createRouterTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/orders", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterCustomOrdersRoute(t *testing.T) {
	setupRouterTest()

	secret := "secret"
	router := newRouterForTest(secret)
	token := createRouterTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/custom-orders", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterModelsRoute(t *testing.T) {
	setupRouterTest()

	secret := "secret"
	router := newRouterForTest(secret)
	token := createRouterTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/models", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestBuildAdminRouterCorsPreflight(t *testing.T) {
	setupRouterTest()

	router := newRouterForTest("secret")

	req := httptest.NewRequest(http.MethodOptions, "/admin/users", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "Authorization")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}
