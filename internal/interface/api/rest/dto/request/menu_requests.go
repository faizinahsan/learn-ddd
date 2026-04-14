package request

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/application/command"
)

type CreateMenuCategoryRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description,omitempty"`
}

func (r *CreateMenuCategoryRequest) ToCreateMenuCategoryCommand() *command.CreateMenuCategoryCommand {
	return &command.CreateMenuCategoryCommand{
		Name:        r.Name,
		Description: r.Description,
	}
}

type CreateMenuItemRequest struct {
	CategoryId      uuid.UUID `json:"category_id" validate:"required"`
	Name            string    `json:"name" validate:"required,min=1,max=200"`
	Description     string    `json:"description,omitempty"`
	Price           float64   `json:"price" validate:"required,min=0"`
	Cost            float64   `json:"cost,omitempty,min=0"`
	PreparationTime int       `json:"preparation_time,omitempty,min=0"`
}

func (r *CreateMenuItemRequest) ToCreateMenuItemCommand() *command.CreateMenuItemCommand {
	return &command.CreateMenuItemCommand{
		CategoryId:      r.CategoryId,
		Name:            r.Name,
		Description:     r.Description,
		Price:           r.Price,
		Cost:            r.Cost,
		PreparationTime: r.PreparationTime,
	}
}

type UpdateMenuItemRequest struct {
	Name            *string  `json:"name,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Price           *float64 `json:"price,omitempty,min=0"`
	Cost            *float64 `json:"cost,omitempty,min=0"`
	PreparationTime *int     `json:"preparation_time,omitempty,min=0"`
	IsAvailable     *bool    `json:"is_available,omitempty"`
}

func (r *UpdateMenuItemRequest) ToUpdateMenuItemCommand(id uuid.UUID) *command.UpdateMenuItemCommand {
	return &command.UpdateMenuItemCommand{
		Id:              id,
		Name:            r.Name,
		Description:     r.Description,
		Price:           r.Price,
		Cost:            r.Cost,
		PreparationTime: r.PreparationTime,
		IsAvailable:     r.IsAvailable,
	}
}