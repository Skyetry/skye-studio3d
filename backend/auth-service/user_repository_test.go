package main

import (
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"go.uber.org/zap"
)

func setupUserRepositoryTest() {
	Logger = zap.NewNop()
}

func TestUserRepositoryCreateUserSuccess(t *testing.T) {
	setupUserRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewUserRepository(mock)

	user := User{
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: "hashed-password",
		Role:         "user",
	}

	mock.ExpectExec("INSERT INTO users").
		WithArgs(user.Name, user.Email, user.PasswordHash, user.Role).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.CreateUser(user)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUserRepositoryCreateUserError(t *testing.T) {
	setupUserRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewUserRepository(mock)

	user := User{
		Name:         "skye",
		Email:        "test@mail.com",
		PasswordHash: "hashed-password",
		Role:         "user",
	}

	mock.ExpectExec("INSERT INTO users").
		WithArgs(user.Name, user.Email, user.PasswordHash, user.Role).
		WillReturnError(errors.New("insert error"))

	err = repo.CreateUser(user)
	if err == nil {
		t.Fatal("expected insert error")
	}
}

func TestUserRepositoryGetByEmailSuccess(t *testing.T) {
	setupUserRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewUserRepository(mock)

	mock.ExpectQuery("SELECT").
		WithArgs("test@mail.com").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "name", "email", "password_hash", "role"}).
				AddRow(1, "skye", "test@mail.com", "hashed-password", "admin"),
		)

	user, err := repo.GetByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if user.ID != 1 {
		t.Fatalf("expected user id 1, got %d", user.ID)
	}

	if user.Email != "test@mail.com" {
		t.Fatalf("expected email test@mail.com, got %s", user.Email)
	}

	if user.Role != "admin" {
		t.Fatalf("expected role admin, got %s", user.Role)
	}
}

func TestUserRepositoryGetByEmailError(t *testing.T) {
	setupUserRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewUserRepository(mock)

	mock.ExpectQuery("SELECT").
		WithArgs("missing@mail.com").
		WillReturnError(errors.New("not found"))

	_, err = repo.GetByEmail("missing@mail.com")
	if err == nil {
		t.Fatal("expected get by email error")
	}
}
