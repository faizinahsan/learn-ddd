// internal/application/common/menu_result.go
package common

import "github.com/sklinkert/go-ddd/internal/domain/entities"

type MenuCategoryResult struct {
	Result *entities.MenuCategory `json:"result"`
}

type MenuItemResult struct {
	Result *entities.MenuItem `json:"result"`
}
