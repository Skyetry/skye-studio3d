package main

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	users     map[string]User
	createErr error
	getErr    error
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: map[string]User{},
	}
}

func (m *MockUserRepository) CreateUser(user User) error {
	if m.createErr != nil {
		return m.createErr
	}

	m.users[user.Email] = user
	return nil
}

func (m *MockUserRepository) GetByEmail(email string) (*User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}

	user, ok := m.users[email]
	if !ok {
		return nil, pgx.ErrNoRows
	}

	return &user, nil
}

func setupAuthTest() {
	Logger = zap.NewNop()
	JWTSecret = "test_secret"
}

func TestRegisterSuccess(t *testing.T) {
	setupAuthTest()

	repo := NewMockUserRepository()
	service := NewAuthService(repo)

	err := service.Register("skye", "test@mail.com", "123456")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	user, err := repo.GetByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected user to be created, got %v", err)
	}

	if user.Name != "skye" {
		t.Fatalf("expected name skye, got %s", user.Name)
	}

	if user.Role != "user" {
		t.Fatalf("expected role user, got %s", user.Role)
	}

	if user.PasswordHash == "123456" {
		t.Fatal("password must be hashed")
	}
}

func TestRegisterExistingUser(t *testing.T) {
	setupAuthTest()

	repo := NewMockUserRepository()
	service := NewAuthService(repo)

	err := service.Register("skye", "test@mail.com", "123456")
	if err != nil {
		t.Fatalf("expected first register success, got %v", err)
	}

	err = service.Register("skye", "test@mail.com", "123456")
	if err == nil {
		t.Fatal("expected error for existing user")
	}
}

func TestRegisterShortPassword(t *testing.T) {
	setupAuthTest()

	repo := NewMockUserRepository()
	service := NewAuthService(repo)

	err := service.Register("skye", "test@mail.com", "123")
	if err == nil {
		t.Fatal("expected short password error")
	}
}

func TestRegisterRepositoryError(t *testing.T) {
	setupAuthTest()

	repo := NewMockUserRepository()
	repo.getErr = errors.New("database error")

	service := NewAuthService(repo)

	err := service.Register("skye", "test@mail.com", "123456")
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestLoginSuccess(t *testing.T) {
	setupAuthTest()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo := NewMockUserRepository()
	repo.users["test@mail.com"] = User{
		ID:           1,
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: string(passwordHash),
		Role:         "admin",
	}

	service := NewAuthService(repo)

	token, err := service.Login("test@mail.com", "123456")
	if err != nil {
		t.Fatalf("expected login success, got %v", err)
	}

	if token == "" {
		t.Fatal("expected token, got empty string")
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	setupAuthTest()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo := NewMockUserRepository()
	repo.users["test@mail.com"] = User{
		ID:           1,
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: string(passwordHash),
		Role:         "user",
	}

	service := NewAuthService(repo)

	_, err = service.Login("test@mail.com", "wrong-password")
	if err == nil {
		t.Fatal("expected invalid credentials error")
	}
}

func TestLoginUserNotFound(t *testing.T) {
	setupAuthTest()

	repo := NewMockUserRepository()
	service := NewAuthService(repo)

	_, err := service.Login("missing@mail.com", "123456")
	if err == nil {
		t.Fatal("expected invalid credentials error")
	}
}
