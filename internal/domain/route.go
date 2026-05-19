package domain

import "time"

type Route struct {
	ID         string
	OrderID    string
	StartPoint string
	EndPoint   string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

