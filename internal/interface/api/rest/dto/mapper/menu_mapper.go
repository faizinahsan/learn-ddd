// internal/interface/api/rest/dto/mapper/menu_mapper.go
package mapper

import (
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest/dto/response"
)

func ToMenuCategoryResponse(category *entities.MenuCategory) response.MenuCategoryResponse {
	return response.MenuCategoryResponse{
		Id:          category.Id,
		Name:        category.Name,
		Description: category.Description,
		IsActive:    category.IsActive,
		CreatedAt:   category.CreatedAt,
	}
}

func ToMenuItemResponse(item *entities.MenuItem) response.MenuItemResponse {
	profitMargin := item.CalculateProfit()

	return response.MenuItemResponse{
		Id:              item.Id,
		CategoryId:      item.CategoryId,
		Name:            item.Name,
		Description:     item.Description,
		Price:           item.Price,
		Cost:            item.Cost,
		ProfitMargin:    profitMargin,
		IsAvailable:     item.IsAvailable,
		PreparationTime: item.PreparationTime,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
}

func ToMenuCategoryListResponse(categories []*entities.MenuCategory) response.MenuCategoryListResponse {
	var categoryResponses []response.MenuCategoryResponse
	for _, category := range categories {
		categoryResponses = append(categoryResponses, ToMenuCategoryResponse(category))
	}

	return response.MenuCategoryListResponse{
		Categories: categoryResponses,
	}
}

func ToMenuItemListResponse(items []*entities.MenuItem) response.MenuItemListResponse {
	var itemResponses []response.MenuItemResponse
	for _, item := range items {
		itemResponses = append(itemResponses, ToMenuItemResponse(item))
	}

	return response.MenuItemListResponse{
		Items: itemResponses,
	}
}
