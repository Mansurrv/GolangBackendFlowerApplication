package domain

import "time"

type Favorite struct {
	ID        string
	UserID    string
	FlowerID  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

