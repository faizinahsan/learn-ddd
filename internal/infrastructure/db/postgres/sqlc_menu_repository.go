package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
	db "github.com/sklinkert/go-ddd/internal/infrastructure/db/sqlc"
)

type SqlcMenuRepository struct {
	queries *db.Queries
}

func NewSqlcMenuRepository(queries *db.Queries) repositories.MenuRepository {
	return &SqlcMenuRepository{queries: queries}
}

func (r *SqlcMenuRepository) SaveCategory(category *entities.MenuCategory) (*entities.MenuCategory, error) {
	row, err := r.queries.CreateMenuCategory(context.Background(), db.CreateMenuCategoryParams{
		Name:        category.Name,
		Description: pgtype.Text{String: category.Description, Valid: category.Description != ""},
		IsActive:    pgtype.Bool{Bool: category.IsActive, Valid: true},
		CreatedAt:   timestamptzFromTime(category.CreatedAt),
		UpdatedAt:   timestamptzFromTime(category.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}
	return r.toMenuCategoryEntity(row), nil
}

func (r *SqlcMenuRepository) FindCategoryById(id uuid.UUID) (*entities.MenuCategory, error) {
	row, err := r.queries.GetMenuCategoryById(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return r.toMenuCategoryEntity(row), nil
}

func (r *SqlcMenuRepository) FindAllCategories() ([]*entities.MenuCategory, error) {
	rows, err := r.queries.GetAllMenuCategories(context.Background())
	if err != nil {
		return nil, err
	}
	var categories []*entities.MenuCategory
	for _, row := range rows {
		categories = append(categories, r.toMenuCategoryEntity(row))
	}
	return categories, nil
}

func (r *SqlcMenuRepository) SaveMenuItem(item *entities.MenuItem) (*entities.MenuItem, error) {
	row, err := r.queries.CreateMenuItem(context.Background(), db.CreateMenuItemParams{
		CategoryID:      item.CategoryId,
		Name:            item.Name,
		Description:     pgtype.Text{String: item.Description, Valid: item.Description != ""},
		Price:           numericFromFloat64(item.Price),
		Cost:            numericFromFloat64(item.Cost),
		IsAvailable:     pgtype.Bool{Bool: item.IsAvailable, Valid: true},
		PreparationTime: pgtype.Int4{Int32: int32(item.PreparationTime), Valid: true},
		CreatedAt:       timestamptzFromTime(item.CreatedAt),
		UpdatedAt:       timestamptzFromTime(item.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}
	return r.toMenuItemEntity(row), nil
}

func (r *SqlcMenuRepository) FindMenuItemById(id uuid.UUID) (*entities.MenuItem, error) {
	row, err := r.queries.GetMenuItemById(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return r.toMenuItemEntity(row), nil
}

func (r *SqlcMenuRepository) FindMenuItemsByCategory(categoryId uuid.UUID) ([]*entities.MenuItem, error) {
	// GetAvailableMenuItems filtered by category - reuse available items and filter
	rows, err := r.queries.GetAvailableMenuItems(context.Background())
	if err != nil {
		return nil, err
	}
	var items []*entities.MenuItem
	for _, row := range rows {
		if row.CategoryID == categoryId {
			items = append(items, r.toMenuItemEntity(row))
		}
	}
	return items, nil
}

func (r *SqlcMenuRepository) FindAvailableMenuItems() ([]*entities.MenuItem, error) {
	rows, err := r.queries.GetAvailableMenuItems(context.Background())
	if err != nil {
		return nil, err
	}
	var items []*entities.MenuItem
	for _, row := range rows {
		items = append(items, r.toMenuItemEntity(row))
	}
	return items, nil
}

func (r *SqlcMenuRepository) UpdateMenuItem(item *entities.MenuItem) (*entities.MenuItem, error) {
	row, err := r.queries.UpdateMenuItem(context.Background(), db.UpdateMenuItemParams{
		ID:              item.Id,
		Name:            item.Name,
		Description:     pgtype.Text{String: item.Description, Valid: item.Description != ""},
		Price:           numericFromFloat64(item.Price),
		Cost:            numericFromFloat64(item.Cost),
		IsAvailable:     pgtype.Bool{Bool: item.IsAvailable, Valid: true},
		PreparationTime: pgtype.Int4{Int32: int32(item.PreparationTime), Valid: true},
		UpdatedAt:       timestamptzFromTime(item.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}
	return r.toMenuItemEntity(row), nil
}

func (r *SqlcMenuRepository) DeleteMenuItem(id uuid.UUID) error {
	item, err := r.FindMenuItemById(id)
	if err != nil {
		return err
	}
	item.SetAvailability(false)
	_, err = r.UpdateMenuItem(item)
	return err
}

// Mappers
func (r *SqlcMenuRepository) toMenuCategoryEntity(row db.MenuCategory) *entities.MenuCategory {
	return &entities.MenuCategory{
		Id:          row.ID,
		Name:        row.Name,
		Description: row.Description.String,
		IsActive:    row.IsActive.Bool,
		CreatedAt:   timeFromTimestamptz(row.CreatedAt),
		UpdatedAt:   timeFromTimestamptz(row.UpdatedAt),
	}
}

func (r *SqlcMenuRepository) toMenuItemEntity(row db.MenuItem) *entities.MenuItem {
	return &entities.MenuItem{
		Id:              row.ID,
		CategoryId:      row.CategoryID,
		Name:            row.Name,
		Description:     row.Description.String,
		Price:           float64FromNumeric(row.Price),
		Cost:            float64FromNumeric(row.Cost),
		IsAvailable:     row.IsAvailable.Bool,
		PreparationTime: int(row.PreparationTime.Int32),
		CreatedAt:       timeFromTimestamptz(row.CreatedAt),
		UpdatedAt:       timeFromTimestamptz(row.UpdatedAt),
	}
}
