package domain

import (
	"errors"
	"strings"
)

type Category struct {
	ID   string
	Name string
}

func (c Category) Validate() error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("name is required")
	}
	return nil
}

