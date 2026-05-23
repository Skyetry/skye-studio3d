package main

import (
	"errors"
	"testing"

	"go.uber.org/zap"
)

type MockCustomOrderRepository struct {
	orders       []CustomOrder
	createErr    error
	getErr       error
	createdOrder CustomOrder
	createCalled bool
}

func (m *MockCustomOrderRepository) CreateCustomOrder(order CustomOrder) error {
	m.createCalled = true
	m.createdOrder = order

	if m.createErr != nil {
		return m.createErr
	}

	return nil
}

func (m *MockCustomOrderRepository) GetCustomOrdersByEmail(email string) ([]CustomOrder, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}

	return m.orders, nil
}

func setupCustomOrderServiceTest() {
	Logger = zap.NewNop()
}

func validCustomOrder() CustomOrder {
	return CustomOrder{
		UserEmail:   "test@mail.com",
		Description: "Нужна 3D модель персонажа",
		ImageURL:    "/images/example.png",
	}
}

func TestCreateCustomOrderSuccess(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{}
	service := NewCustomOrderService(repo)

	err := service.CreateCustomOrder(validCustomOrder())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !repo.createCalled {
		t.Fatal("expected CreateCustomOrder to be called")
	}

	if repo.createdOrder.Status != "pending" {
		t.Fatalf("expected status pending, got %s", repo.createdOrder.Status)
	}
}

func TestCreateCustomOrderEmptyEmail(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{}
	service := NewCustomOrderService(repo)

	order := validCustomOrder()
	order.UserEmail = ""

	err := service.CreateCustomOrder(order)
	if err == nil {
		t.Fatal("expected email error")
	}
}

func TestCreateCustomOrderShortDescription(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{}
	service := NewCustomOrderService(repo)

	order := validCustomOrder()
	order.Description = "abc"

	err := service.CreateCustomOrder(order)
	if err == nil {
		t.Fatal("expected description error")
	}
}

func TestCreateCustomOrderRepositoryError(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{
		createErr: errors.New("database error"),
	}

	service := NewCustomOrderService(repo)

	err := service.CreateCustomOrder(validCustomOrder())
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestGetCustomOrdersByEmailSuccess(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{
		orders: []CustomOrder{
			validCustomOrder(),
		},
	}

	service := NewCustomOrderService(repo)

	orders, err := service.GetCustomOrdersByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(orders) != 1 {
		t.Fatalf("expected 1 custom order, got %d", len(orders))
	}
}

func TestGetCustomOrdersByEmailEmptyEmail(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{}
	service := NewCustomOrderService(repo)

	_, err := service.GetCustomOrdersByEmail("")
	if err == nil {
		t.Fatal("expected email error")
	}
}

func TestGetCustomOrdersByEmailRepositoryError(t *testing.T) {
	setupCustomOrderServiceTest()

	repo := &MockCustomOrderRepository{
		getErr: errors.New("database error"),
	}

	service := NewCustomOrderService(repo)

	_, err := service.GetCustomOrdersByEmail("test@mail.com")
	if err == nil {
		t.Fatal("expected repository error")
	}
}
