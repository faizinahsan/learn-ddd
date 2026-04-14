// internal/application/command/create_order_command.go
package command

import (
	"github.com/google/uuid"
)

type CreateOrderCommand struct {
	StaffId        uuid.UUID `json:"staff_id"`
	CustomerName   string    `json:"customer_name,omitempty"`
	CustomerPhone  string    `json:"customer_phone,omitempty"`
	Notes          string    `json:"notes,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
}

type AddOrderItemCommand struct {
	OrderId             uuid.UUID `json:"order_id"`
	MenuItemId          uuid.UUID `json:"menu_item_id"`
	Quantity            int       `json:"quantity"`
	SpecialInstructions string    `json:"special_instructions,omitempty"`
	IdempotencyKey      string    `json:"idempotency_key,omitempty"`
}

type ProcessPaymentCommand struct {
	OrderId        uuid.UUID `json:"order_id"`
	PaymentMethod  string    `json:"payment_method"` // cash, card, ewallet
	AmountPaid     float64   `json:"amount_paid"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
}

type UpdateOrderStatusCommand struct {
	OrderId        uuid.UUID `json:"order_id"`
	Status         string    `json:"status"` // preparing, ready, completed, cancelled
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
}

type ApplyDiscountCommand struct {
	OrderId        uuid.UUID `json:"order_id"`
	DiscountAmount float64   `json:"discount_amount"`
	Reason         string    `json:"reason,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
}
