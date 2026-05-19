package main

type CustomOrderService struct {
	Repo *CustomOrderRepository
}

func NewCustomOrderService(repo *CustomOrderRepository) *CustomOrderService {
	return &CustomOrderService{Repo: repo}
}

func (s *CustomOrderService) CreateCustomOrder(order CustomOrder) error {
	order.Status = "pending"

	return s.Repo.CreateCustomOrder(order)
}

func (s *CustomOrderService) GetCustomOrdersByEmail(email string) ([]CustomOrder, error) {
	return s.Repo.GetCustomOrdersByEmail(email)
}
