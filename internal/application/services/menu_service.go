package services

import (
	"context"
	"errors"
	"github.com/sklinkert/go-ddd/internal/application/command"
	"github.com/sklinkert/go-ddd/internal/application/common"
	menuquery "github.com/sklinkert/go-ddd/internal/application/query"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
)

type MenuService struct {
	menuRepo        repositories.MenuRepository
	idempotencyRepo repositories.IdempotencyRepository
}

func NewMenuService(
	menuRepo repositories.MenuRepository,
	idempotencyRepo repositories.IdempotencyRepository,
) *MenuService {
	return &MenuService{
		menuRepo:        menuRepo,
		idempotencyRepo: idempotencyRepo,
	}
}

func (s *MenuService) CreateCategory(cmd *command.CreateMenuCategoryCommand) (*common.MenuCategoryResult, error) {
	ctx := context.Background()
	
	// Check idempotency
	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(ctx, cmd.IdempotencyKey); err == nil {
			var result common.MenuCategoryResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	category, err := entities.NewMenuCategory(cmd.Name, cmd.Description)
	if err != nil {
		return nil, err
	}

	savedCategory, err := s.menuRepo.SaveCategory(category)
	if err != nil {
		return nil, err
	}

	result := &common.MenuCategoryResult{Result: savedCategory}

	// Save idempotency record
	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(ctx, cmd.IdempotencyKey, cmd, result, 201)
	}

	return result, nil
}

func (s *MenuService) CreateMenuItem(cmd *command.CreateMenuItemCommand) (*common.MenuItemResult, error) {
	ctx := context.Background()
	
	// Check idempotency
	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(ctx, cmd.IdempotencyKey); err == nil {
			var result common.MenuItemResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	// Validate category exists
	_, err := s.menuRepo.FindCategoryById(cmd.CategoryId)
	if err != nil {
		return nil, errors.New("category not found")
	}

	menuItem, err := entities.NewMenuItem(
		cmd.CategoryId,
		cmd.Name,
		cmd.Description,
		cmd.Price,
		cmd.Cost,
		cmd.PreparationTime,
	)
	if err != nil {
		return nil, err
	}

	savedItem, err := s.menuRepo.SaveMenuItem(menuItem)
	if err != nil {
		return nil, err
	}

	result := &common.MenuItemResult{Result: savedItem}

	// Save idempotency record
	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(ctx, cmd.IdempotencyKey, cmd, result, 201)
	}

	return result, nil
}

func (s *MenuService) UpdateMenuItem(cmd *command.UpdateMenuItemCommand) (*common.MenuItemResult, error) {
	menuItem, err := s.menuRepo.FindMenuItemById(cmd.Id)
	if err != nil {
		return nil, errors.New("menu item not found")
	}

	// Update fields if provided
	if cmd.Name != nil {
		menuItem.Name = *cmd.Name
	}
	if cmd.Description != nil {
		menuItem.Description = *cmd.Description
	}
	if cmd.Price != nil {
		err = menuItem.UpdatePrice(*cmd.Price)
		if err != nil {
			return nil, err
		}
	}
	if cmd.Cost != nil {
		menuItem.Cost = *cmd.Cost
	}
	if cmd.PreparationTime != nil {
		menuItem.PreparationTime = *cmd.PreparationTime
	}
	if cmd.IsAvailable != nil {
		menuItem.SetAvailability(*cmd.IsAvailable)
	}

	updatedItem, err := s.menuRepo.UpdateMenuItem(menuItem)
	if err != nil {
		return nil, err
	}

	return &common.MenuItemResult{Result: updatedItem}, nil
}

// Query methods
func (s *MenuService) FindAllCategories() (*menuquery.MenuCategoryListQueryResult, error) {
	categories, err := s.menuRepo.FindAllCategories()
	if err != nil {
		return nil, err
	}
	return &menuquery.MenuCategoryListQueryResult{Result: categories}, nil
}

func (s *MenuService) FindAvailableMenuItems() (*menuquery.MenuItemListQueryResult, error) {
	items, err := s.menuRepo.FindAvailableMenuItems()
	if err != nil {
		return nil, err
	}
	return &menuquery.MenuItemListQueryResult{Result: items}, nil
}

func (s *MenuService) FindMenuItemsByCategory(q *menuquery.GetMenuItemsByCategoryQuery) (*menuquery.MenuItemListQueryResult, error) {
	items, err := s.menuRepo.FindMenuItemsByCategory(q.CategoryId)
	if err != nil {
		return nil, err
	}
	return &menuquery.MenuItemListQueryResult{Result: items}, nil
}