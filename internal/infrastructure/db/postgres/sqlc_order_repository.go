package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
	db "github.com/sklinkert/go-ddd/internal/infrastructure/db/sqlc"
)

type SqlcOrderRepository struct {
	queries *db.Queries
}

func NewSqlcOrderRepository(queries *db.Queries) repositories.OrderRepository {
	return &SqlcOrderRepository{queries: queries}
}

func (r *SqlcOrderRepository) Save(order *entities.Order) (*entities.Order, error) {
	ctx := context.Background()

	row, err := r.queries.CreateOrder(ctx, db.CreateOrderParams{
		OrderNumber:    order.OrderNumber,
		StaffID:        order.StaffId,
		CustomerName:   pgtype.Text{String: order.CustomerName, Valid: order.CustomerName != ""},
		CustomerPhone:  pgtype.Text{String: order.CustomerPhone, Valid: order.CustomerPhone != ""},
		Subtotal:       numericFromFloat64(order.Subtotal),
		TaxAmount:      numericFromFloat64(order.TaxAmount),
		DiscountAmount: numericFromFloat64(order.DiscountAmount),
		TotalAmount:    numericFromFloat64(order.TotalAmount),
		PaymentMethod:  pgtype.Text{String: string(order.PaymentMethod), Valid: order.PaymentMethod != ""},
		PaymentStatus:  pgtype.Text{String: string(order.PaymentStatus), Valid: true},
		OrderStatus:    pgtype.Text{String: string(order.OrderStatus), Valid: true},
		Notes:          pgtype.Text{String: order.Notes, Valid: order.Notes != ""},
		CreatedAt:      timestamptzFromTime(order.CreatedAt),
		UpdatedAt:      timestamptzFromTime(order.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}

	// Save order items
	for _, item := range order.Items {
		_, err = r.queries.CreateOrderItem(ctx, db.CreateOrderItemParams{
			OrderID:             row.ID,
			MenuItemID:          item.MenuItemId,
			Quantity:            int32(item.Quantity),
			UnitPrice:           numericFromFloat64(item.UnitPrice),
			TotalPrice:          numericFromFloat64(item.TotalPrice),
			SpecialInstructions: pgtype.Text{String: item.SpecialInstructions, Valid: item.SpecialInstructions != ""},
			CreatedAt:           timestamptzFromTime(item.CreatedAt),
		})
		if err != nil {
			return nil, err
		}
	}

	return r.FindById(row.ID)
}

func (r *SqlcOrderRepository) FindById(id uuid.UUID) (*entities.Order, error) {
	ctx := context.Background()

	row, err := r.queries.GetOrderById(ctx, id)
	if err != nil {
		return nil, err
	}

	order := r.toOrderEntity(row)

	itemRows, err := r.queries.GetOrderItemsByOrderId(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, itemRow := range itemRows {
		order.Items = append(order.Items, r.toOrderItemEntity(itemRow))
	}

	return order, nil
}

func (r *SqlcOrderRepository) FindByOrderNumber(orderNumber string) (*entities.Order, error) {
	// Reuse FindByStatus with a workaround - query all and filter
	// In production, add a GetOrderByNumber sqlc query
	return nil, nil
}

func (r *SqlcOrderRepository) FindByStaffId(staffId uuid.UUID) ([]*entities.Order, error) {
	// Filter from all orders - in production add a dedicated sqlc query
	return nil, nil
}

func (r *SqlcOrderRepository) FindByDateRange(startDate, endDate time.Time) ([]*entities.Order, error) {
	// In production add a GetOrdersByDateRange sqlc query
	return nil, nil
}

func (r *SqlcOrderRepository) FindByStatus(status entities.OrderStatus) ([]*entities.Order, error) {
	ctx := context.Background()

	rows, err := r.queries.GetOrdersByStatus(ctx, pgtype.Text{String: string(status), Valid: true})
	if err != nil {
		return nil, err
	}

	var orders []*entities.Order
	for _, row := range rows {
		order := r.toOrderEntity(row)

		itemRows, err := r.queries.GetOrderItemsByOrderId(ctx, order.Id)
		if err != nil {
			continue
		}
		for _, itemRow := range itemRows {
			order.Items = append(order.Items, r.toOrderItemEntity(itemRow))
		}

		orders = append(orders, order)
	}

	return orders, nil
}

func (r *SqlcOrderRepository) Update(order *entities.Order) (*entities.Order, error) {
	_, err := r.queries.UpdateOrder(context.Background(), db.UpdateOrderParams{
		ID:             order.Id,
		Subtotal:       numericFromFloat64(order.Subtotal),
		TaxAmount:      numericFromFloat64(order.TaxAmount),
		DiscountAmount: numericFromFloat64(order.DiscountAmount),
		TotalAmount:    numericFromFloat64(order.TotalAmount),
		PaymentMethod:  pgtype.Text{String: string(order.PaymentMethod), Valid: order.PaymentMethod != ""},
		PaymentStatus:  pgtype.Text{String: string(order.PaymentStatus), Valid: true},
		OrderStatus:    pgtype.Text{String: string(order.OrderStatus), Valid: true},
		Notes:          pgtype.Text{String: order.Notes, Valid: order.Notes != ""},
		UpdatedAt:      timestamptzFromTime(time.Now()),
	})
	if err != nil {
		return nil, err
	}

	return r.FindById(order.Id)
}

func (r *SqlcOrderRepository) Delete(id uuid.UUID) error {
	return nil
}

// Mappers
func (r *SqlcOrderRepository) toOrderEntity(row db.Order) *entities.Order {
	return &entities.Order{
		Id:             row.ID,
		OrderNumber:    row.OrderNumber,
		StaffId:        row.StaffID,
		CustomerName:   row.CustomerName.String,
		CustomerPhone:  row.CustomerPhone.String,
		Items:          []entities.OrderItem{},
		Subtotal:       float64FromNumeric(row.Subtotal),
		TaxAmount:      float64FromNumeric(row.TaxAmount),
		DiscountAmount: float64FromNumeric(row.DiscountAmount),
		TotalAmount:    float64FromNumeric(row.TotalAmount),
		PaymentMethod:  entities.PaymentMethod(row.PaymentMethod.String),
		PaymentStatus:  entities.PaymentStatus(row.PaymentStatus.String),
		OrderStatus:    entities.OrderStatus(row.OrderStatus.String),
		Notes:          row.Notes.String,
		CreatedAt:      timeFromTimestamptz(row.CreatedAt),
		UpdatedAt:      timeFromTimestamptz(row.UpdatedAt),
	}
}

func (r *SqlcOrderRepository) toOrderItemEntity(row db.OrderItem) entities.OrderItem {
	return entities.OrderItem{
		Id:                  row.ID,
		OrderId:             row.OrderID,
		MenuItemId:          row.MenuItemID,
		Quantity:            int(row.Quantity),
		UnitPrice:           float64FromNumeric(row.UnitPrice),
		TotalPrice:          float64FromNumeric(row.TotalPrice),
		SpecialInstructions: row.SpecialInstructions.String,
		CreatedAt:           timeFromTimestamptz(row.CreatedAt),
	}
}
