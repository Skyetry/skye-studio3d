package main

type Order struct {
	ID         int         `json:"id"`
	UserEmail  string      `json:"userEmail"`
	TotalPrice int         `json:"totalPrice"`
	Status     string      `json:"status"`
	Items      []OrderItem `json:"items"`
}

type OrderItem struct {
	ID       int    `json:"id"`
	ModelID  int    `json:"modelId"`
	Title    string `json:"title"`
	ImageURL string `json:"imageUrl"`
	Quantity int    `json:"quantity"`
	Price    int    `json:"price"`
}
