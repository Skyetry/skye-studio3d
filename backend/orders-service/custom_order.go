package main

type CustomOrder struct {
	ID          int    `json:"id"`
	UserEmail   string `json:"userEmail"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
	Status      string `json:"status"`
}
