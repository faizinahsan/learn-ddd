package common

import "github.com/sklinkert/go-ddd/internal/domain/entities"

type MenuCategoryResult struct {
	Result *entities.MenuCategory `json:"result"`
}

type MenuItemResult struct {
	Result *entities.MenuItem `json:"result"`
}

type StaffResult struct {
	Result *entities.Staff `json:"result"`
}

type LoginResult struct {
	Staff *entities.Staff `json:"staff"`
	Token string          `json:"token,omitempty"`
}