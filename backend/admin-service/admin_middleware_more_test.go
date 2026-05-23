package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func createExpiredAdminTestToken(t *testing.T, secret string, role string) string {
	t.Helper()

	claims := Claims{
		Email: "test@mail.com",
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to create expired token: %v", err)
	}

	return tokenString
}

func TestAdminMiddlewareExpiredToken(t *testing.T) {
	setupAdminMiddlewareTest()

	secret := "secret"
	router := newAdminMiddlewareRouter(secret)

	token := createExpiredAdminTestToken(t, secret, "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminMiddlewareWrongSecret(t *testing.T) {
	setupAdminMiddlewareTest()

	router := newAdminMiddlewareRouter("correct-secret")

	token := createAdminTestToken(t, "wrong-secret", "admin")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminMiddlewareEmptyBearerToken(t *testing.T) {
	setupAdminMiddlewareTest()

	router := newAdminMiddlewareRouter("secret")

	req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer ")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminMiddlewareSetsContextValues(t *testing.T) {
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
