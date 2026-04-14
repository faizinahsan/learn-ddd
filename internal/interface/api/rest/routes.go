package rest

import (
	"github.com/labstack/echo/v4"
)

type Controllers struct {
	OrderController *OrderController
	MenuController  *MenuController
}

func RegisterRoutes(e *echo.Echo, controllers *Controllers) {
	// API v1 group
	v1 := e.Group("/api/v1")

	// Health check
	v1.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status":  "ok",
			"service": "pancake-pos-api",
			"message": "POS system is running with sqlc integration",
		})
	})

	// Order routes (minimal) - only if controller exists
	if controllers.OrderController != nil {
		orders := v1.Group("/orders")
		{
			orders.POST("", controllers.OrderController.CreateOrder)
			orders.GET("/:id", controllers.OrderController.GetOrderById)
		}
	}

	// Menu routes (minimal) - only if controller exists
	if controllers.MenuController != nil {
		menu := v1.Group("/menu")
		{
			menu.POST("/categories", controllers.MenuController.CreateCategory)
			menu.GET("/categories", controllers.MenuController.GetAllCategories)
			menu.POST("/items", controllers.MenuController.CreateMenuItem)
		}
	}
}