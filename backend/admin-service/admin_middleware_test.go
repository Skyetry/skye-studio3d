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

func setupAdminMiddlewareTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
}

func createAdminTestToken(t *testing.T, secret string, role string) string {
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

func newAdminMiddlewareRouter(secret string) *gin.Engine {
	router := gin.New()

	router.GET("/admin/test", AdminMiddleware(secret), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	return router
}

func TestAdminMiddlewareMissingToken(t *testing.T) {
	setupAdminMiddlewareTest()

	router := newAdminMiddlewareRouter("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminMiddlewareInvalidTokenFormat(t *testing.T) {
	setupAdminMiddlewareTest()

	router := newAdminMiddlewareRouter("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Token abc")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminMiddlewareInvalidToken(t *testing.T) {
	setupAdminMiddlewareTest()

	router := newAdminMiddlewareRouter("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer bad-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminMiddlewareForbiddenUserRole(t *testing.T) {
	setupAdminMiddlewareTest()

	secret := "secret"
	router := newAdminMiddlewareRouter(secret)

	token := createAdminTestToken(t, secret, "user")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestAdminMiddlewareAdminAccess(t *testing.T) {
	setupAdminMiddlewareTest()

	secret := "secret"
	router := newAdminMiddlewareRouter(secret)

	token := createAdminTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAdminMiddlewareDeveloperAccess(t *testing.T) {
	setupAdminMiddlewareTest()

	secret := "secret"
	router := newAdminMiddlewareRouter(secret)

	token := createAdminTestToken(t, secret, "developer")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
