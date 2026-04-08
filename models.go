package main

import (
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone,omitempty"`
	Address   string    `json:"address,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type MenuItem struct {
	ID          int64     `json:"id"`
	CategoryID  *int64    `json:"category_id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Price       float64   `json:"price"`
	IsAvailable bool      `json:"is_available"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

type Order struct {
	ID              int64     `json:"id"`
	UserID          *int64    `json:"user_id,omitempty"`
	OrderDate       time.Time `json:"order_date,omitempty"`
	TotalAmount     float64   `json:"total_amount"`
	Status          string    `json:"status"`
	PaymentMethod   string    `json:"payment_method,omitempty"`
	DeliveryAddress string    `json:"delivery_address,omitempty"`
}

type OrderItem struct {
	ID         int64     `json:"id"`
	OrderID    int64     `json:"order_id"`
	MenuItemID *int64    `json:"menu_item_id,omitempty"`
	Quantity   int       `json:"quantity"`
	Price      float64   `json:"price"`
	Subtotal   float64   `json:"subtotal"`
	CreatedAt  time.Time `json:"created_at,omitempty"`
}
