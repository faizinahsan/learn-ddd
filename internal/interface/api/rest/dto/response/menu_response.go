// internal/interface/api/rest/dto/response/menu_responses.go
package response

import (
	"github.com/google/uuid"
	"time"
)

type MenuCategoryResponse struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type MenuItemResponse struct {
	Id              uuid.UUID `json:"id"`
	CategoryId      uuid.UUID `json:"category_id"`
	CategoryName    string    `json:"category_name,omitempty"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	Price           float64   `json:"price"`
	Cost            float64   `json:"cost,omitempty"`
	ProfitMargin    float64   `json:"profit_margin,omitempty"`
	IsAvailable     bool      `json:"is_available"`
	PreparationTime int       `json:"preparation_time"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MenuCategoryListResponse struct {
	Categories []MenuCategoryResponse `json:"categories"`
}

type MenuItemListResponse struct {
	Items []MenuItemResponse `json:"items"`
}

type MenuResponse struct {
	Categories []MenuCategoryWithItemsResponse `json:"categories"`
}

type MenuCategoryWithItemsResponse struct {
	Id          uuid.UUID          `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Items       []MenuItemResponse `json:"items"`
}
