package main

type Model struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	ImageURL      string `json:"imageUrl"`
	Category      string `json:"category"`
	Price         int    `json:"price"`
	IsDiscounted  bool   `json:"isDiscounted"`
	DiscountPrice int    `json:"discountPrice"`
	Views         int    `json:"views"`
	Comments      int    `json:"comments"`
	Stars         int    `json:"stars"`
}
