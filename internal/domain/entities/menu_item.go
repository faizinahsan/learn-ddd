// internal/domain/entities/menu_item.go
package entities

import (
	"errors"
	"github.com/google/uuid"
	"time"
)

type MenuItem struct {
	Id              uuid.UUID
	CategoryId      uuid.UUID
	Name            string
	Description     string
	Price           float64
	Cost            float64
	IsAvailable     bool
	PreparationTime int // minutes
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

func (m *MenuItem) validate() error {
	if m.Name == "" {
		return errors.New("menu item name must not be empty")
	}
	if m.Price <= 0 {
		return errors.New("price must be greater than 0")
	}
	if m.Cost < 0 {
		return errors.New("cost cannot be negative")
	}
	return nil
}

func NewMenuItem(categoryId uuid.UUID, name, description string, price, cost float64, prepTime int) (*MenuItem, error) {
	item := &MenuItem{
		Id:              uuid.Must(uuid.NewV7()),
		CategoryId:      categoryId,
		Name:            name,
		Description:     description,
		Price:           price,
		Cost:            cost,
		IsAvailable:     true,
		PreparationTime: prepTime,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := item.validate(); err != nil {
		return nil, err
	}
	return item, nil
}

func (m *MenuItem) UpdatePrice(price float64) error {
	m.Price = price
	m.UpdatedAt = time.Now()
	return m.validate()
}

func (m *MenuItem) SetAvailability(available bool) {
	m.IsAvailable = available
	m.UpdatedAt = time.Now()
}

func (m *MenuItem) CalculateProfit() float64 {
	return m.Price - m.Cost
}
