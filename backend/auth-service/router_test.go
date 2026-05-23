package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func setupAuthRouterTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
	JWTSecret = "test_secret"
}

func newAuthRouterForTest() *gin.Engine {
	repo := NewHandlerMockUserRepository()

	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

	repo.users["test@mail.com"] = User{
		ID:           1,
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: string(passwordHash),
		Role:         "admin",
	}

	service := NewAuthService(repo)
	handler := NewAuthHandler(service)

	return BuildAuthRouter(handler)
}

func TestBuildAuthRouterRegisterRoute(t *testing.T) {
	setupAuthRouterTest()

	router := newAuthRouterForTest()

	body := RegisterRequest{
		Name:     "new-user",
		Email:    "new@mail.com",
		Password: "123456",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/register", body)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildAuthRouterLoginRoute(t *testing.T) {
	setupAuthRouterTest()

	router := newAuthRouterForTest()

	body := LoginRequest{
		Email:    "test@mail.com",
		Password: "123456",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/login", body)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestBuildAuthRouterLoginWrongPassword(t *testing.T) {
	setupAuthRouterTest()

	router := newAuthRouterForTest()

	body := LoginRequest{
		Email:    "test@mail.com",
		Password: "wrong-password",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/login", body)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestBuildAuthRouterNotFound(t *testing.T) {
	setupAuthRouterTest()

	router := newAuthRouterForTest()

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestBuildAuthRouterCorsPreflight(t *testing.T) {
	setupAuthRouterTest()

	router := newAuthRouterForTest()

	req := httptest.NewRequest(http.MethodOptions, "/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}

func TestHandlerMockUserRepositoryMissingUser(t *testing.T) {
	repo := NewHandlerMockUserRepository()

	_, err := repo.GetByEmail("missing@mail.com")
	if err != pgx.ErrNoRows {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}
