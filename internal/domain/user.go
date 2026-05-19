package domain

import (
	"errors"
	"strings"
	"time"
)

type UserRole string

const (
	UserRoleUser   UserRole = "user"
	UserRoleAdmin  UserRole = "admin"
	UserRoleFlorist UserRole = "florist"
	UserRoleDeliver UserRole = "deliver"
)

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Role         UserRole
	City         string
	Phone        string
	ShopName     string
	Address      string
	Description  string
	Status       string
	ProfileImage string
	LastActivity *time.Time
	VehicleType  string
	Rating       float64
	TotalReviews int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u User) ValidateForRegister() error {
	if strings.TrimSpace(u.Name) == "" || strings.TrimSpace(u.Email) == "" || strings.TrimSpace(u.PasswordHash) == "" {
		return errors.New("validation error")
	}
	return nil
}
