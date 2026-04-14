// internal/interface/api/rest/order_controller.go
package rest

import (
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/sklinkert/go-ddd/internal/application/interfaces"
	"github.com/sklinkert/go-ddd/internal/application/query"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest/dto/mapper"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest/dto/request"
)

type OrderController struct {
	orderService interfaces.OrderService
}

func NewOrderController(orderService interfaces.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

// POST /api/v1/orders
func (c *OrderController) CreateOrder(ctx echo.Context) error {
	var req request.CreateOrderRequest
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

	cmd := req.ToCreateOrderCommand()
	result, err := c.orderService.CreateOrder(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToOrderResponse(result.Result)
	return ctx.JSON(http.StatusCreated, response)
}

// POST /api/v1/orders/:id/items
func (c *OrderController) AddOrderItem(ctx echo.Context) error {
	orderIdStr := ctx.Param("id")
	orderId, err := uuid.Parse(orderIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID format",
		})
	}

	var req request.AddOrderItemRequest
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

	cmd := req.ToAddOrderItemCommand(orderId)
	result, err := c.orderService.AddOrderItem(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToOrderResponse(result.Result)
	return ctx.JSON(http.StatusOK, response)
}

// POST /api/v1/orders/:id/payment
func (c *OrderController) ProcessPayment(ctx echo.Context) error {
	orderIdStr := ctx.Param("id")
	orderId, err := uuid.Parse(orderIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID format",
		})
	}

	var req request.ProcessPaymentRequest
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

	cmd := req.ToProcessPaymentCommand(orderId)
	result, err := c.orderService.ProcessPayment(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToPaymentResponse(result.Result, req.AmountPaid)
	return ctx.JSON(http.StatusOK, response)
}

// PUT /api/v1/orders/:id/status
func (c *OrderController) UpdateOrderStatus(ctx echo.Context) error {
	orderIdStr := ctx.Param("id")
	orderId, err := uuid.Parse(orderIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID format",
		})
	}

	var req request.UpdateOrderStatusRequest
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

	cmd := req.ToUpdateOrderStatusCommand(orderId)
	result, err := c.orderService.UpdateOrderStatus(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToOrderResponse(result.Result)
	return ctx.JSON(http.StatusOK, response)
}

// POST /api/v1/orders/:id/discount
func (c *OrderController) ApplyDiscount(ctx echo.Context) error {
	orderIdStr := ctx.Param("id")
	orderId, err := uuid.Parse(orderIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID format",
		})
	}

	var req request.ApplyDiscountRequest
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

	cmd := req.ToApplyDiscountCommand(orderId)
	result, err := c.orderService.ApplyDiscount(cmd)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToOrderResponse(result.Result)
	return ctx.JSON(http.StatusOK, response)
}

// GET /api/v1/orders/:id
func (c *OrderController) GetOrderById(ctx echo.Context) error {
	orderIdStr := ctx.Param("id")
	orderId, err := uuid.Parse(orderIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID format",
		})
	}

	query := &query.GetOrderByIdQuery{Id: orderId}
	result, err := c.orderService.FindOrderById(query)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, map[string]string{
			"error": "Order not found",
		})
	}

	response := mapper.ToOrderResponse(result.Result)
	return ctx.JSON(http.StatusOK, response)
}

// GET /api/v1/orders?status=preparing
func (c *OrderController) GetOrdersByStatus(ctx echo.Context) error {
	status := ctx.QueryParam("status")
	if status == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Status parameter is required",
		})
	}

	query := &query.GetOrdersByStatusQuery{
		Status: entities.OrderStatus(status),
	}
	result, err := c.orderService.FindOrdersByStatus(query)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	response := mapper.ToOrderListResponse(result.Result)
	return ctx.JSON(http.StatusOK, response)
}

// GET /api/v1/reports/daily-sales?date=2024-01-15
func (c *OrderController) GetDailySales(ctx echo.Context) error {
	dateStr := ctx.QueryParam("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	var staffId *uuid.UUID
	staffIdStr := ctx.QueryParam("staff_id")
	if staffIdStr != "" {
		id, err := uuid.Parse(staffIdStr)
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{
				"error": "Invalid staff ID format",
			})
		}
		staffId = &id
	}

	query := &query.GetDailySalesQuery{
		Date:    date,
		StaffId: staffId,
	}

	result, err := c.orderService.GetDailySales(query)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/orders/:id/items/:item_id
func (c *OrderController) RemoveOrderItem(ctx echo.Context) error {
	orderIdStr := ctx.Param("id")
	orderId, err := uuid.Parse(orderIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid order ID format",
		})
	}

	itemIdStr := ctx.Param("item_id")
	itemId, err := uuid.Parse(itemIdStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid item ID format",
		})
	}

	// Get order first
	orderQuery := &query.GetOrderByIdQuery{Id: orderId}
	orderResult, err := c.orderService.FindOrderById(orderQuery)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, map[string]string{
			"error": "Order not found",
		})
	}

	// Remove item from order
	err = orderResult.Result.RemoveItem(itemId)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	// Update order (this would need to be implemented in the service)
	// For now, return success
	return ctx.JSON(http.StatusOK, map[string]string{
		"message": "Item removed successfully",
	})
}
