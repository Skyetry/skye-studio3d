package main

import (
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"go.uber.org/zap"
)

func setupCustomOrderRepositoryTest() {
	Logger = zap.NewNop()
}

func TestCustomOrderRepositoryCreateCustomOrderSuccess(t *testing.T) {
	setupCustomOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewCustomOrderRepository(mock)

	order := validCustomOrder()
	order.Status = "pending"

	mock.ExpectExec("INSERT INTO custom_orders").
		WithArgs(order.UserEmail, order.Description, order.ImageURL, order.Status).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.CreateCustomOrder(order)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestCustomOrderRepositoryCreateCustomOrderError(t *testing.T) {
	setupCustomOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewCustomOrderRepository(mock)

	order := validCustomOrder()
	order.Status = "pending"

	mock.ExpectExec("INSERT INTO custom_orders").
		WithArgs(order.UserEmail, order.Description, order.ImageURL, order.Status).
		WillReturnError(errors.New("insert error"))

	err = repo.CreateCustomOrder(order)
	if err == nil {
		t.Fatal("expected insert error")
	}
}

func TestCustomOrderRepositoryGetCustomOrdersByEmailSuccess(t *testing.T) {
	setupCustomOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewCustomOrderRepository(mock)

	mock.ExpectQuery("SELECT id, user_email, description, image_url, status").
		WithArgs("test@mail.com").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "user_email", "description", "image_url", "status"}).
				AddRow(1, "test@mail.com", "Need model", "/img.png", "pending"),
		)

	orders, err := repo.GetCustomOrdersByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(orders) != 1 {
		t.Fatalf("expected 1 custom order, got %d", len(orders))
	}
}

func TestCustomOrderRepositoryGetCustomOrdersByEmailQueryError(t *testing.T) {
	setupCustomOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewCustomOrderRepository(mock)

	mock.ExpectQuery("SELECT id, user_email, description, image_url, status").
		WithArgs("test@mail.com").
		WillReturnError(errors.New("query error"))

	_, err = repo.GetCustomOrdersByEmail("test@mail.com")
	if err == nil {
		t.Fatal("expected query error")
	}
}
