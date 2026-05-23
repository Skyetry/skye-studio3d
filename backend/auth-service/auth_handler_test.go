package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type HandlerMockUserRepository struct {
	users map[string]User
}

func NewHandlerMockUserRepository() *HandlerMockUserRepository {
	return &HandlerMockUserRepository{
		users: map[string]User{},
	}
}

func (m *HandlerMockUserRepository) CreateUser(user User) error {
	m.users[user.Email] = user
	return nil
}

func (m *HandlerMockUserRepository) GetByEmail(email string) (*User, error) {
	user, ok := m.users[email]
	if !ok {
		return nil, pgx.ErrNoRows
	}

	return &user, nil
}

func setupAuthHandlerTest() {
	gin.SetMode(gin.TestMode)
	Logger = zap.NewNop()
	JWTSecret = "test_secret"
}

func newAuthTestRouter(repo *HandlerMockUserRepository) *gin.Engine {
	service := NewAuthService(repo)
	handler := NewAuthHandler(service)

	router := gin.New()
	router.POST("/auth/register", handler.Register)
	router.POST("/auth/login", handler.Login)

	return router
}

func sendJSONRequest(router *gin.Engine, method string, path string, body any) *httptest.ResponseRecorder {
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestAuthHandlerRegisterSuccess(t *testing.T) {
	setupAuthHandlerTest()

	repo := NewHandlerMockUserRepository()
	router := newAuthTestRouter(repo)

	body := RegisterRequest{
		Name:     "skye",
		Email:    "test@mail.com",
		Password: "123456",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/register", body)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	user, err := repo.GetByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected user to be created, got error: %v", err)
	}

	if user.Name != "skye" {
		t.Fatalf("expected name skye, got %s", user.Name)
	}

	if user.Role != "user" {
		t.Fatalf("expected role user, got %s", user.Role)
	}
}

func TestAuthHandlerRegisterInvalidJSON(t *testing.T) {
	setupAuthHandlerTest()

	repo := NewHandlerMockUserRepository()
	router := newAuthTestRouter(repo)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"email":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestAuthHandlerRegisterExistingUser(t *testing.T) {
	setupAuthHandlerTest()

	repo := NewHandlerMockUserRepository()
	router := newAuthTestRouter(repo)

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo.users["test@mail.com"] = User{
		ID:           1,
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: string(passwordHash),
		Role:         "user",
	}

	body := RegisterRequest{
		Name:     "skye",
		Email:    "test@mail.com",
		Password: "123456",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/register", body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestAuthHandlerLoginSuccess(t *testing.T) {
	setupAuthHandlerTest()

	repo := NewHandlerMockUserRepository()
	router := newAuthTestRouter(repo)

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo.users["test@mail.com"] = User{
		ID:           1,
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: string(passwordHash),
		Role:         "admin",
	}

	body := LoginRequest{
		Email:    "test@mail.com",
		Password: "123456",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/login", body)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var response LoginResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Token == "" {
		t.Fatal("expected token, got empty string")
	}

	if response.User.Email != "test@mail.com" {
		t.Fatalf("expected email test@mail.com, got %s", response.User.Email)
	}
}

func TestAuthHandlerLoginInvalidPassword(t *testing.T) {
	setupAuthHandlerTest()

	repo := NewHandlerMockUserRepository()
	router := newAuthTestRouter(repo)

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo.users["test@mail.com"] = User{
		ID:           1,
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: string(passwordHash),
		Role:         "user",
	}

	body := LoginRequest{
		Email:    "test@mail.com",
		Password: "wrong-password",
	}

	w := sendJSONRequest(router, http.MethodPost, "/auth/login", body)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestAuthHandlerLoginInvalidJSON(t *testing.T) {
	setupAuthHandlerTest()

	repo := NewHandlerMockUserRepository()
	router := newAuthTestRouter(repo)

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}
