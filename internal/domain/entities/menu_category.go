// internal/domain/entities/menu_category.go
package entities

import (
	"errors"
	"github.com/google/uuid"
	"time"
)

type MenuCategory struct {
	Id          uuid.UUID
	Name        string
	Description string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (c *MenuCategory) validate() error {
	if c.Name == "" {
		return errors.New("category name is required")
	}
	return nil
}

func NewMenuCategory(name, description string) (*MenuCategory, error) {
	category := &MenuCategory{
		Id:          uuid.Must(uuid.NewV7()),
		Name:        name,
		Description: description,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := category.validate(); err != nil {
		return nil, err
	}
	return category, nil
}

func (c *MenuCategory) Update(name, description string) error {
	c.Name = name
	c.Description = description
	c.UpdatedAt = time.Now()
	return c.validate()
}

func (c *MenuCategory) SetActive(active bool) {
	c.IsActive = active
	c.UpdatedAt = time.Now()
}
