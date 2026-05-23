package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestLoadConfigFallbackValues(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ADMIN_PORT", "")

	cfg := LoadConfig()

	if cfg.DatabaseURL == "" {
		t.Fatal("expected default database url")
	}

	if cfg.JWTSecret == "" {
		t.Fatal("expected default jwt secret")
	}

	if cfg.Port != "8083" {
		t.Fatalf("expected default port 8083, got %s", cfg.Port)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://test")
	t.Setenv("JWT_SECRET", "secret")
	t.Setenv("ADMIN_PORT", "9999")

	cfg := LoadConfig()

	if cfg.DatabaseURL != "postgres://test" {
		t.Fatalf("unexpected database url: %s", cfg.DatabaseURL)
	}

	if cfg.JWTSecret != "secret" {
		t.Fatalf("unexpected jwt secret: %s", cfg.JWTSecret)
	}

	if cfg.Port != "9999" {
		t.Fatalf("unexpected port: %s", cfg.Port)
	}
}

func TestSwaggerDoc(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/admin/swagger/doc.json", SwaggerDoc)

	req := httptest.NewRequest(http.MethodGet, "/admin/swagger/doc.json", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestRequestLogger(t *testing.T) {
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
