package domain

import (
	"errors"
	"strings"
	"time"
)

type City struct {
	ID        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c City) Validate() error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("city name is required")
	}
	return nil
}

