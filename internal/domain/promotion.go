package domain

import "time"

type Promotion struct {
	ID        string
	Title     string
	Subtitle  string
	ImageURL  string
	IsActive  bool
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

