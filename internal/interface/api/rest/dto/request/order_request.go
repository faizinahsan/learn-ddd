// internal/interface/api/rest/dto/request/order_requests.go
package request

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/application/command"
)

type CreateOrderRequest struct {
	StaffId       uuid.UUID `json:"staff_id" validate:"required"`
	CustomerName  string    `json:"customer_name,omitempty"`
	CustomerPhone string    `json:"customer_phone,omitempty"`
	Notes         string    `json:"notes,omitempty"`
}

func (r *CreateOrderRequest) ToCreateOrderCommand() *command.CreateOrderCommand {
	return &command.CreateOrderCommand{
		StaffId:       r.StaffId,
		CustomerName:  r.CustomerName,
		CustomerPhone: r.CustomerPhone,
		Notes:         r.Notes,
	}
}

type AddOrderItemRequest struct {
	MenuItemId          uuid.UUID `json:"menu_item_id" validate:"required"`
	Quantity            int       `json:"quantity" validate:"required,min=1"`
	SpecialInstructions string    `json:"special_instructions,omitempty"`
}

func (r *AddOrderItemRequest) ToAddOrderItemCommand(orderId uuid.UUID) *command.AddOrderItemCommand {
	return &command.AddOrderItemCommand{
		OrderId:             orderId,
		MenuItemId:          r.MenuItemId,
		Quantity:            r.Quantity,
		SpecialInstructions: r.SpecialInstructions,
	}
}

type ProcessPaymentRequest struct {
	PaymentMethod string  `json:"payment_method" validate:"required,oneof=cash card ewallet qris"`
	AmountPaid    float64 `json:"amount_paid" validate:"required,min=0"`
}

func (r *ProcessPaymentRequest) ToProcessPaymentCommand(orderId uuid.UUID) *command.ProcessPaymentCommand {
	return &command.ProcessPaymentCommand{
		OrderId:       orderId,
		PaymentMethod: r.PaymentMethod,
		AmountPaid:    r.AmountPaid,
	}
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=new confirmed preparing ready completed cancelled"`
}

func (r *UpdateOrderStatusRequest) ToUpdateOrderStatusCommand(orderId uuid.UUID) *command.UpdateOrderStatusCommand {
	return &command.UpdateOrderStatusCommand{
		OrderId: orderId,
		Status:  r.Status,
	}
}

type ApplyDiscountRequest struct {
	DiscountAmount float64 `json:"discount_amount" validate:"required,min=0"`
	Reason         string  `json:"reason,omitempty"`
}

func (r *ApplyDiscountRequest) ToApplyDiscountCommand(orderId uuid.UUID) *command.ApplyDiscountCommand {
	return &command.ApplyDiscountCommand{
		OrderId:        orderId,
		DiscountAmount: r.DiscountAmount,
		Reason:         r.Reason,
	}
}
