package main

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

type Order struct {
	ID         int         `json:"id"`
	UserEmail  string      `json:"userEmail"`
	TotalPrice int         `json:"totalPrice"`
	Status     string      `json:"status"`
	CreatedAt  time.Time   `json:"createdAt"`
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

type CustomOrder struct {
	ID          int       `json:"id"`
	UserEmail   string    `json:"userEmail"`
	Description string    `json:"description"`
	ImageURL    string    `json:"imageUrl"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Model struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	ImageURL      string    `json:"imageUrl"`
	Category      string    `json:"category"`
	Price         int       `json:"price"`
	IsDiscounted  bool      `json:"isDiscounted"`
	DiscountPrice int       `json:"discountPrice"`
	Views         int       `json:"views"`
	Comments      int       `json:"comments"`
	Stars         int       `json:"stars"`
	CreatedAt     time.Time `json:"createdAt"`
}

type ModelInput struct {
	Title         string `json:"title" binding:"required"`
	ImageURL      string `json:"imageUrl" binding:"required"`
	Category      string `json:"category" binding:"required"`
	Price         int    `json:"price" binding:"required,min=1"`
	IsDiscounted  bool   `json:"isDiscounted"`
	DiscountPrice int    `json:"discountPrice"`
	Views         int    `json:"views"`
	Comments      int    `json:"comments"`
	Stars         int    `json:"stars"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type UpdateRoleRequest struct {
	Role string `json:"role" binding:"required"`
}
