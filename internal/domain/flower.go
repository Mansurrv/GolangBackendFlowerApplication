package domain

import "time"

type Flower struct {
	ID          string
	Name        string
	Price       float64
	Description string
	ImageURL    string
	Available   bool
	CategoryID  string
	FloristID   string
	City        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

