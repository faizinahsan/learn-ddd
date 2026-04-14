// internal/application/query/order_queries.go
package query

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"time"
)

type GetOrderByIdQuery struct {
	Id uuid.UUID `json:"id"`
}

type GetOrderByNumberQuery struct {
	OrderNumber string `json:"order_number"`
}

type GetOrdersByStaffQuery struct {
	StaffId   uuid.UUID  `json:"staff_id"`
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
}

type GetOrdersByStatusQuery struct {
	Status entities.OrderStatus `json:"status"`
}

type GetDailySalesQuery struct {
	Date    time.Time  `json:"date"`
	StaffId *uuid.UUID `json:"staff_id,omitempty"`
}

type OrderQueryResult struct {
	Result *entities.Order `json:"result"`
}

type OrderListQueryResult struct {
	Result []*entities.Order `json:"result"`
	Total  int               `json:"total"`
}

type DailySalesResult struct {
	Date          time.Time        `json:"date"`
	TotalOrders   int              `json:"total_orders"`
	TotalRevenue  float64          `json:"total_revenue"`
	TotalDiscount float64          `json:"total_discount"`
	TotalTax      float64          `json:"total_tax"`
	TopItems      []TopSellingItem `json:"top_items"`
}

type TopSellingItem struct {
	MenuItemId   uuid.UUID `json:"menu_item_id"`
	MenuItemName string    `json:"menu_item_name"`
	Quantity     int       `json:"quantity"`
	Revenue      float64   `json:"revenue"`
}
