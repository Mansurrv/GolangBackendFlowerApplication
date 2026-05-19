package domain

import "time"

type UserLite struct {
	ID           string
	Name         string
	Email        string
	Phone        string
	City         string
	ShopName     string
	ProfileImage string
	LastActivity *time.Time
	VehicleType  string
}

