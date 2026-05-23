package main

import (
	"errors"
	"testing"

	"go.uber.org/zap"
)

type MockOrderRepository struct {
	orders       []Order
	createErr    error
	getErr       error
	createdOrder Order
	createCalled bool
}

func (m *MockOrderRepository) CreateOrder(order Order) error {
	m.createCalled = true
	m.createdOrder = order

	if m.createErr != nil {
		return m.createErr
	}

	return nil
}

func (m *MockOrderRepository) GetOrdersByEmail(email string) ([]Order, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}

	return m.orders, nil
}

func setupOrderServiceTest() {
	Logger = zap.NewNop()
}

func validOrder() Order {
	return Order{
		UserEmail:  "test@mail.com",
		TotalPrice: 1000,
		Items: []OrderItem{
			{
				ModelID:  1,
				Quantity: 1,
				Price:    1000,
			},
		},
	}
}

func TestCreateOrderSuccess(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	err := service.CreateOrder(validOrder())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !repo.createCalled {
		t.Fatal("expected CreateOrder to be called")
	}

	if repo.createdOrder.Status != "success" {
		t.Fatalf("expected status success, got %s", repo.createdOrder.Status)
	}
}

func TestCreateOrderEmptyEmail(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	order := validOrder()
	order.UserEmail = ""

	err := service.CreateOrder(order)
	if err == nil {
		t.Fatal("expected email error")
	}
}

func TestCreateOrderInvalidTotalPrice(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	order := validOrder()
	order.TotalPrice = 0

	err := service.CreateOrder(order)
	if err == nil {
		t.Fatal("expected total price error")
	}
}

func TestCreateOrderEmptyItems(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	order := validOrder()
	order.Items = []OrderItem{}

	err := service.CreateOrder(order)
	if err == nil {
		t.Fatal("expected items error")
	}
}

func TestCreateOrderInvalidModelID(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	order := validOrder()
	order.Items[0].ModelID = 0

	err := service.CreateOrder(order)
	if err == nil {
		t.Fatal("expected model id error")
	}
}

func TestCreateOrderInvalidQuantity(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	order := validOrder()
	order.Items[0].Quantity = 0

	err := service.CreateOrder(order)
	if err == nil {
		t.Fatal("expected quantity error")
	}
}

func TestCreateOrderInvalidItemPrice(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	order := validOrder()
	order.Items[0].Price = 0

	err := service.CreateOrder(order)
	if err == nil {
		t.Fatal("expected item price error")
	}
}

func TestCreateOrderRepositoryError(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{
		createErr: errors.New("database error"),
	}

	service := NewOrderService(repo)

	err := service.CreateOrder(validOrder())
	if err == nil {
		t.Fatal("expected repository error")
	}
}

func TestGetOrdersByEmailSuccess(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{
		orders: []Order{
			validOrder(),
		},
	}

	service := NewOrderService(repo)

	orders, err := service.GetOrdersByEmail("test@mail.com")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}
}

func TestGetOrdersByEmailEmptyEmail(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{}
	service := NewOrderService(repo)

	_, err := service.GetOrdersByEmail("")
	if err == nil {
		t.Fatal("expected email error")
	}
}

func TestGetOrdersByEmailRepositoryError(t *testing.T) {
	setupOrderServiceTest()

	repo := &MockOrderRepository{
		getErr: errors.New("database error"),
	}

	service := NewOrderService(repo)

	_, err := service.GetOrdersByEmail("test@mail.com")
	if err == nil {
		t.Fatal("expected repository error")
	}
}
