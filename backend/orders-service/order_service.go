package main

type OrderService struct {
	Repo *OrderRepository
}

func NewOrderService(repo *OrderRepository) *OrderService {
	return &OrderService{Repo: repo}
}

func (s *OrderService) CreateOrder(order Order) error {
	order.Status = "success"

	return s.Repo.CreateOrder(order)
}

func (s *OrderService) GetOrdersByEmail(email string) ([]Order, error) {
	return s.Repo.GetOrdersByEmail(email)
}
