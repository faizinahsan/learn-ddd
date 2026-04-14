// internal/interface/api/rest/menu_controller.go
package rest

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sklinkert/go-ddd/internal/application/interfaces"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest/dto/mapper"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest/dto/request"
)

type MenuController struct {
	menuService interfaces.MenuService
}

func NewMenuController(menuService interfaces.MenuService) *MenuController {
	return &MenuController{
		menuService: menuService,
	}
}

// POST /api/v1/menu/categories
func (c *MenuController) CreateCategory(ctx echo.Context) error {
	var req request.CreateMenuCategoryRequest
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if err := ctx.Validate(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	cmd := req.ToCreateMenuCategoryCommand()
	result, err := c.menuService.CreateCategory(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToMenuCategoryResponse(result.Result)
	return ctx.JSON(http.StatusCreated, response)
}

// GET /api/v1/menu/categories
func (c *MenuController) GetAllCategories(ctx echo.Context) error {
	result, err := c.menuService.FindAllCategories()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToMenuCategoryListResponse(result.Result)
	return ctx.JSON(http.StatusOK, response)
}

// POST /api/v1/menu/items
func (c *MenuController) CreateMenuItem(ctx echo.Context) error {
	var req request.CreateMenuItemRequest
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if err := ctx.Validate(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	cmd := req.ToCreateMenuItemCommand()
	result, err := c.menuService.CreateMenuItem(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToMenuItemResponse(result.Result)
	return ctx.JSON(http.StatusCreated, response)
}
