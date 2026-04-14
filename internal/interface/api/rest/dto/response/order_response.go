// internal/interface/api/rest/dto/response/order_responses.go
package response

import (
	"github.com/google/uuid"
	"time"
)

type OrderResponse struct {
	Id             uuid.UUID           `json:"id"`
	OrderNumber    string              `json:"order_number"`
	StaffId        uuid.UUID           `json:"staff_id"`
	CustomerName   string              `json:"customer_name,omitempty"`
	CustomerPhone  string              `json:"customer_phone,omitempty"`
	Items          []OrderItemResponse `json:"items"`
	Subtotal       float64             `json:"subtotal"`
	TaxAmount      float64             `json:"tax_amount"`
	DiscountAmount float64             `json:"discount_amount"`
	TotalAmount    float64             `json:"total_amount"`
	PaymentMethod  string              `json:"payment_method,omitempty"`
	PaymentStatus  string              `json:"payment_status"`
	OrderStatus    string              `json:"order_status"`
	Notes          string              `json:"notes,omitempty"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type OrderItemResponse struct {
	Id                  uuid.UUID `json:"id"`
	MenuItemId          uuid.UUID `json:"menu_item_id"`
	MenuItemName        string    `json:"menu_item_name"`
	Quantity            int       `json:"quantity"`
	UnitPrice           float64   `json:"unit_price"`
	TotalPrice          float64   `json:"total_price"`
	SpecialInstructions string    `json:"special_instructions,omitempty"`
}

type OrderListResponse struct {
	Orders []OrderResponse `json:"orders"`
	Total  int             `json:"total"`
}

type DailySalesResponse struct {
	Date          time.Time                `json:"date"`
	TotalOrders   int                      `json:"total_orders"`
	TotalRevenue  float64                  `json:"total_revenue"`
	TotalDiscount float64                  `json:"total_discount"`
	TotalTax      float64                  `json:"total_tax"`
	TopItems      []TopSellingItemResponse `json:"top_items"`
}

type TopSellingItemResponse struct {
	MenuItemId   uuid.UUID `json:"menu_item_id"`
	MenuItemName string    `json:"menu_item_name"`
	Quantity     int       `json:"quantity"`
	Revenue      float64   `json:"revenue"`
}

type PaymentResponse struct {
	OrderId       uuid.UUID `json:"order_id"`
	TotalAmount   float64   `json:"total_amount"`
	AmountPaid    float64   `json:"amount_paid"`
	ChangeAmount  float64   `json:"change_amount"`
	PaymentMethod string    `json:"payment_method"`
	PaymentStatus string    `json:"payment_status"`
}
