package domain

import "time"

type OrderItemInline struct {
	FlowerID string
	Quantity int
	Price    float64
}

type Order struct {
	ID              string
	UserID          string
	FloristID       string
	DeliverID       string
	Status          string
	TotalPrice      float64
	City            string
	OrderNumber     string
	DeliveryAddress string
	Items           []OrderItemInline
	CreatedAt       time.Time
}

