// internal/application/services/order_service.go
package services

import (
	"errors"
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/application/command"
	"github.com/sklinkert/go-ddd/internal/application/common"
	"github.com/sklinkert/go-ddd/internal/application/interfaces"
	"github.com/sklinkert/go-ddd/internal/application/query"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
	"time"
)

type OrderService struct {
	orderRepo       repositories.OrderRepository
	menuRepo        repositories.MenuRepository
	staffRepo       repositories.StaffRepository
	idempotencyRepo repositories.IdempotencyRepository
}

func NewOrderService(
	orderRepo repositories.OrderRepository,
	menuRepo repositories.MenuRepository,
	staffRepo repositories.StaffRepository,
	idempotencyRepo repositories.IdempotencyRepository,
) interfaces.OrderService {
	return &OrderService{
		orderRepo:       orderRepo,
		menuRepo:        menuRepo,
		staffRepo:       staffRepo,
		idempotencyRepo: idempotencyRepo,
	}
}

func (s *OrderService) CreateOrder(cmd *command.CreateOrderCommand) (*common.OrderResult, error) {
	// Check idempotency
	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(cmd.IdempotencyKey); err == nil {
			var result common.OrderResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	// Validate staff exists
	staff, err := s.staffRepo.FindById(cmd.StaffId)
	if err != nil {
		return nil, errors.New("staff not found")
	}
	if !staff.IsActive {
		return nil, errors.New("staff is not active")
	}

	// Create order
	order := entities.NewOrder(cmd.StaffId, cmd.CustomerName, cmd.CustomerPhone)
	order.Notes = cmd.Notes

	savedOrder, err := s.orderRepo.Save(order)
	if err != nil {
		return nil, err
	}

	result := &common.OrderResult{Result: savedOrder}

	// Save idempotency record
	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(cmd.IdempotencyKey, cmd, result, 201)
	}

	return result, nil
}

func (s *OrderService) AddOrderItem(cmd *command.AddOrderItemCommand) (*common.OrderResult, error) {
	// Check idempotency
	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(cmd.IdempotencyKey); err == nil {
			var result common.OrderResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	// Get order
	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.PaymentStatus == entities.PaymentStatusPaid {
		return nil, errors.New("cannot modify paid order")
	}

	// Get menu item
	menuItem, err := s.menuRepo.FindMenuItemById(cmd.MenuItemId)
	if err != nil {
		return nil, errors.New("menu item not found")
	}

	// Add item to order
	err = order.AddItem(menuItem, cmd.Quantity, cmd.SpecialInstructions)
	if err != nil {
		return nil, err
	}

	// Save order
	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	result := &common.OrderResult{Result: updatedOrder}

	// Save idempotency record
	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(cmd.IdempotencyKey, cmd, result, 200)
	}

	return result, nil
}

func (s *OrderService) ProcessPayment(cmd *command.ProcessPaymentCommand) (*common.OrderResult, error) {
	// Check idempotency
	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(cmd.IdempotencyKey); err == nil {
			var result common.OrderResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	// Get order
	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	// Validate payment amount
	if cmd.AmountPaid < order.TotalAmount {
		return nil, errors.New("insufficient payment amount")
	}

	// Process payment
	paymentMethod := entities.PaymentMethod(cmd.PaymentMethod)
	err = order.ProcessPayment(paymentMethod)
	if err != nil {
		return nil, err
	}

	// Save order
	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	result := &common.OrderResult{Result: updatedOrder}

	// Save idempotency record
	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(cmd.IdempotencyKey, cmd, result, 200)
	}

	return result, nil
}

func (s *OrderService) UpdateOrderStatus(cmd *command.UpdateOrderStatusCommand) (*common.OrderResult, error) {
	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	status := entities.OrderStatus(cmd.Status)
	err = order.UpdateStatus(status)
	if err != nil {
		return nil, err
	}

	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	return &common.OrderResult{Result: updatedOrder}, nil
}

func (s *OrderService) ApplyDiscount(cmd *command.ApplyDiscountCommand) (*common.OrderResult, error) {
	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.PaymentStatus == entities.PaymentStatusPaid {
		return nil, errors.New("cannot apply discount to paid order")
	}

	err = order.ApplyDiscount(cmd.DiscountAmount)
	if err != nil {
		return nil, err
	}

	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	return &common.OrderResult{Result: updatedOrder}, nil
}

// Query methods
func (s *OrderService) FindOrderById(query *query.GetOrderByIdQuery) (*query.OrderQueryResult, error) {
	order, err := s.orderRepo.FindById(query.Id)
	if err != nil {
		return nil, err
	}
	return &query.OrderQueryResult{Result: order}, nil
}

func (s *OrderService) FindOrdersByStatus(query *query.GetOrdersByStatusQuery) (*query.OrderListQueryResult, error) {
	orders, err := s.orderRepo.FindByStatus(query.Status)
	if err != nil {
		return nil, err
	}
	return &query.OrderListQueryResult{Result: orders, Total: len(orders)}, nil
}

func (s *OrderService) GetDailySales(query *query.GetDailySalesQuery) (*query.DailySalesResult, error) {
	startOfDay := time.Date(query.Date.Year(), query.Date.Month(), query.Date.Day(), 0, 0, 0, 0, query.Date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	orders, err := s.orderRepo.FindByDateRange(startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}

	// Filter by staff if specified
	if query.StaffId != nil {
		var filteredOrders []*entities.Order
		for _, order := range orders {
			if order.StaffId == *query.StaffId {
				filteredOrders = append(filteredOrders, order)
			}
		}
		orders = filteredOrders
	}

	// Calculate totals
	var totalRevenue, totalDiscount, totalTax float64
	itemSales := make(map[uuid.UUID]*query.TopSellingItem)

	for _, order := range orders {
		if order.PaymentStatus == entities.PaymentStatusPaid {
			totalRevenue += order.TotalAmount
			totalDiscount += order.DiscountAmount
			totalTax += order.TaxAmount

			// Track item sales
			for _, item := range order.Items {
				if existing, exists := itemSales[item.MenuItemId]; exists {
					existing.Quantity += item.Quantity
					existing.Revenue += item.TotalPrice
				} else {
					itemSales[item.MenuItemId] = &query.TopSellingItem{
						MenuItemId:   item.MenuItemId,
						MenuItemName: item.MenuItem.Name,
						Quantity:     item.Quantity,
						Revenue:      item.TotalPrice,
					}
				}
			}
		}
	}

	// Convert map to slice for top items
	var topItems []query.TopSellingItem
	for _, item := range itemSales {
		topItems = append(topItems, *item)
	}

	return &query.DailySalesResult{
		Date:          query.Date,
		TotalOrders:   len(orders),
		TotalRevenue:  totalRevenue,
		TotalDiscount: totalDiscount,
		TotalTax:      totalTax,
		TopItems:      topItems,
	}, nil
}
