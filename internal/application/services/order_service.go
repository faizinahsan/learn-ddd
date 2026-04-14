package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/application/command"
	"github.com/sklinkert/go-ddd/internal/application/common"
	q "github.com/sklinkert/go-ddd/internal/application/query"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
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
) *OrderService {
	return &OrderService{
		orderRepo:       orderRepo,
		menuRepo:        menuRepo,
		staffRepo:       staffRepo,
		idempotencyRepo: idempotencyRepo,
	}
}

func (s *OrderService) CreateOrder(cmd *command.CreateOrderCommand) (*common.OrderResult, error) {
	ctx := context.Background()

	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(ctx, cmd.IdempotencyKey); err == nil {
			var result common.OrderResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	staff, err := s.staffRepo.FindById(cmd.StaffId)
	if err != nil {
		return nil, errors.New("staff not found")
	}
	if !staff.IsActive {
		return nil, errors.New("staff is not active")
	}

	order := entities.NewOrder(cmd.StaffId, cmd.CustomerName, cmd.CustomerPhone)
	order.Notes = cmd.Notes

	savedOrder, err := s.orderRepo.Save(order)
	if err != nil {
		return nil, err
	}

	result := &common.OrderResult{Result: savedOrder}

	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(ctx, cmd.IdempotencyKey, cmd, result, 201)
	}

	return result, nil
}

func (s *OrderService) AddOrderItem(cmd *command.AddOrderItemCommand) (*common.OrderResult, error) {
	ctx := context.Background()

	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(ctx, cmd.IdempotencyKey); err == nil {
			var result common.OrderResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.PaymentStatus == entities.PaymentStatusPaid {
		return nil, errors.New("cannot modify paid order")
	}

	menuItem, err := s.menuRepo.FindMenuItemById(cmd.MenuItemId)
	if err != nil {
		return nil, errors.New("menu item not found")
	}

	if err = order.AddItem(menuItem, cmd.Quantity, cmd.SpecialInstructions); err != nil {
		return nil, err
	}

	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	result := &common.OrderResult{Result: updatedOrder}

	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(ctx, cmd.IdempotencyKey, cmd, result, 200)
	}

	return result, nil
}

func (s *OrderService) ProcessPayment(cmd *command.ProcessPaymentCommand) (*common.OrderResult, error) {
	ctx := context.Background()

	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(ctx, cmd.IdempotencyKey); err == nil {
			var result common.OrderResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if cmd.AmountPaid < order.TotalAmount {
		return nil, errors.New("insufficient payment amount")
	}

	if err = order.ProcessPayment(entities.PaymentMethod(cmd.PaymentMethod)); err != nil {
		return nil, err
	}

	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	result := &common.OrderResult{Result: updatedOrder}

	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(ctx, cmd.IdempotencyKey, cmd, result, 200)
	}

	return result, nil
}

func (s *OrderService) UpdateOrderStatus(cmd *command.UpdateOrderStatusCommand) (*common.OrderResult, error) {
	order, err := s.orderRepo.FindById(cmd.OrderId)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if err = order.UpdateStatus(entities.OrderStatus(cmd.Status)); err != nil {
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

	if err = order.ApplyDiscount(cmd.DiscountAmount); err != nil {
		return nil, err
	}

	updatedOrder, err := s.orderRepo.Update(order)
	if err != nil {
		return nil, err
	}

	return &common.OrderResult{Result: updatedOrder}, nil
}

func (s *OrderService) FindOrderById(query *q.GetOrderByIdQuery) (*q.OrderQueryResult, error) {
	order, err := s.orderRepo.FindById(query.Id)
	if err != nil {
		return nil, err
	}
	return &q.OrderQueryResult{Result: order}, nil
}

func (s *OrderService) FindOrdersByStatus(query *q.GetOrdersByStatusQuery) (*q.OrderListQueryResult, error) {
	orders, err := s.orderRepo.FindByStatus(query.Status)
	if err != nil {
		return nil, err
	}
	return &q.OrderListQueryResult{Result: orders, Total: len(orders)}, nil
}

func (s *OrderService) GetDailySales(query *q.GetDailySalesQuery) (*q.DailySalesResult, error) {
	startOfDay := time.Date(query.Date.Year(), query.Date.Month(), query.Date.Day(), 0, 0, 0, 0, query.Date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	orders, err := s.orderRepo.FindByDateRange(startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}

	if query.StaffId != nil {
		var filtered []*entities.Order
		for _, order := range orders {
			if order.StaffId == *query.StaffId {
				filtered = append(filtered, order)
			}
		}
		orders = filtered
	}

	var totalRevenue, totalDiscount, totalTax float64
	itemSales := make(map[uuid.UUID]*q.TopSellingItem)

	for _, order := range orders {
		if order.PaymentStatus == entities.PaymentStatusPaid {
			totalRevenue += order.TotalAmount
			totalDiscount += order.DiscountAmount
			totalTax += order.TaxAmount

			for _, item := range order.Items {
				if existing, exists := itemSales[item.MenuItemId]; exists {
					existing.Quantity += item.Quantity
					existing.Revenue += item.TotalPrice
				} else {
					itemSales[item.MenuItemId] = &q.TopSellingItem{
						MenuItemId:   item.MenuItemId,
						MenuItemName: item.MenuItem.Name,
						Quantity:     item.Quantity,
						Revenue:      item.TotalPrice,
					}
				}
			}
		}
	}

	var topItems []q.TopSellingItem
	for _, item := range itemSales {
		topItems = append(topItems, *item)
	}

	return &q.DailySalesResult{
		Date:          query.Date,
		TotalOrders:   len(orders),
		TotalRevenue:  totalRevenue,
		TotalDiscount: totalDiscount,
		TotalTax:      totalTax,
		TopItems:      topItems,
	}, nil
}
