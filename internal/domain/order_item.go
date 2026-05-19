package domain

import "time"

type OrderItem struct {
	ID        string
	OrderID   string
	FlowerID  string
	Quantity  int
	Price     float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

