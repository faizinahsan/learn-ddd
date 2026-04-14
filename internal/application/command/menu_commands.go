// internal/application/command/menu_commands.go
package command

import (
	"github.com/google/uuid"
)

type CreateMenuCategoryCommand struct {
	Name           string `json:"name"`
	Description    string `json:"description,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type CreateMenuItemCommand struct {
	CategoryId      uuid.UUID `json:"category_id"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	Price           float64   `json:"price"`
	Cost            float64   `json:"cost,omitempty"`
	PreparationTime int       `json:"preparation_time,omitempty"`
	IdempotencyKey  string    `json:"idempotency_key,omitempty"`
}

type UpdateMenuItemCommand struct {
	Id              uuid.UUID `json:"id"`
	Name            string    `json:"name,omitempty"`
	Description     string    `json:"description,omitempty"`
	Price           *float64  `json:"price,omitempty"`
	Cost            *float64  `json:"cost,omitempty"`
	PreparationTime *int      `json:"preparation_time,omitempty"`
	IsAvailable     *bool     `json:"is_available,omitempty"`
	IdempotencyKey  string    `json:"idempotency_key,omitempty"`
}
