// internal/domain/repositories/menu_repository.go
package repositories

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
)

type MenuRepository interface {
	SaveCategory(category *entities.MenuCategory) (*entities.MenuCategory, error)
	FindCategoryById(id uuid.UUID) (*entities.MenuCategory, error)
	FindAllCategories() ([]*entities.MenuCategory, error)

	SaveMenuItem(item *entities.MenuItem) (*entities.MenuItem, error)
	FindMenuItemById(id uuid.UUID) (*entities.MenuItem, error)
	FindMenuItemsByCategory(categoryId uuid.UUID) ([]*entities.MenuItem, error)
	FindAvailableMenuItems() ([]*entities.MenuItem, error)
	UpdateMenuItem(item *entities.MenuItem) (*entities.MenuItem, error)
	DeleteMenuItem(id uuid.UUID) error
}
