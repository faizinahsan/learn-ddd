// internal/application/query/menu_queries.go
package query

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
)

type GetMenuCategoriesQuery struct{}

type GetMenuItemsByCategoryQuery struct {
	CategoryId uuid.UUID `json:"category_id"`
}

type GetAvailableMenuItemsQuery struct{}

type GetMenuItemByIdQuery struct {
	Id uuid.UUID `json:"id"`
}

type MenuCategoryQueryResult struct {
	Result *entities.MenuCategory `json:"result"`
}

type MenuCategoryListQueryResult struct {
	Result []*entities.MenuCategory `json:"result"`
}

type MenuItemQueryResult struct {
	Result *entities.MenuItem `json:"result"`
}

type MenuItemListQueryResult struct {
	Result []*entities.MenuItem `json:"result"`
}
