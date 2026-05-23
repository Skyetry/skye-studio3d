package main

import (
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"go.uber.org/zap"
)

func setupOrderRepositoryTest() {
	Logger = zap.NewNop()
}

func TestOrderRepositoryCreateOrderSuccess(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	order := validOrder()
	order.Status = "success"

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO orders").
		WithArgs(order.UserEmail, order.TotalPrice, order.Status).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(1))

	mock.ExpectExec("INSERT INTO order_items").
		WithArgs(1, order.Items[0].ModelID, order.Items[0].Quantity, order.Items[0].Price).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	mock.ExpectCommit()

	err = repo.CreateOrder(order)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestOrderRepositoryCreateOrderBeginError(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	mock.ExpectBegin().WillReturnError(errors.New("begin error"))

	err = repo.CreateOrder(validOrder())
	if err == nil {
		t.Fatal("expected begin error")
	}
}

func TestOrderRepositoryCreateOrderInsertOrderError(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	order := validOrder()
	order.Status = "success"

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO orders").
		WithArgs(order.UserEmail, order.TotalPrice, order.Status).
		WillReturnError(errors.New("insert order error"))
	mock.ExpectRollback()

	err = repo.CreateOrder(order)
	if err == nil {
		t.Fatal("expected insert order error")
	}
}

func TestOrderRepositoryCreateOrderInsertItemError(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	order := validOrder()
	order.Status = "success"

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO orders").
		WithArgs(order.UserEmail, order.TotalPrice, order.Status).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(1))

	mock.ExpectExec("INSERT INTO order_items").
		WithArgs(1, order.Items[0].ModelID, order.Items[0].Quantity, order.Items[0].Price).
		WillReturnError(errors.New("insert item error"))

	mock.ExpectRollback()

	err = repo.CreateOrder(order)
	if err == nil {
		t.Fatal("expected insert item error")
	}
}

func TestOrderRepositoryGetOrdersByEmailSuccess(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	mock.ExpectQuery("SELECT id, user_email, total_price, status").
		WithArgs("test@mail.com").
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "user_email", "total_price", "status"}).
				AddRow(1, "test@mail.com", 1000, "success"),
		)

	mock.ExpectQuery("FROM order_items").
		WithArgs(1).
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "model_id", "title", "image_url", "quantity", "price"}).
				AddRow(1, 1, "Magic girl", "/img.png", 1, 1000),
		)

	orders, err := repo.GetOrdersByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}

	if len(orders[0].Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(orders[0].Items))
	}
}

func TestOrderRepositoryGetOrdersByEmailQueryError(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	mock.ExpectQuery("SELECT id, user_email, total_price, status").
		WithArgs("test@mail.com").
		WillReturnError(errors.New("query error"))

	_, err = repo.GetOrdersByEmail("test@mail.com")
	if err == nil {
		t.Fatal("expected query error")
	}
}

func TestOrderRepositoryGetOrderItemsSuccess(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	mock.ExpectQuery("FROM order_items").
		WithArgs(1).
		WillReturnRows(
			pgxmock.NewRows([]string{"id", "model_id", "title", "image_url", "quantity", "price"}).
				AddRow(1, 1, "Magic girl", "/img.png", 1, 1000),
		)

	items, err := repo.GetOrderItems(1)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
}

func TestOrderRepositoryGetOrderItemsQueryError(t *testing.T) {
	setupOrderRepositoryTest()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock pool: %v", err)
	}
	defer mock.Close()

	repo := NewOrderRepository(mock)

	mock.ExpectQuery("FROM order_items").
		WithArgs(1).
		WillReturnError(errors.New("query error"))

	_, err = repo.GetOrderItems(1)
	if err == nil {
		t.Fatal("expected query error")
	}
}
