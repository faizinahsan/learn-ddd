package mapper // internal/interface/api/rest/dto/mapper/order_mapper.go

import (
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest/dto/response"
)

func ToOrderResponse(order *entities.Order) response.OrderResponse {
	var items []response.OrderItemResponse
	for _, item := range order.Items {
		items = append(items, response.OrderItemResponse{
			Id:                  item.Id,
			MenuItemId:          item.MenuItemId,
			MenuItemName:        item.MenuItem.Name,
			Quantity:            item.Quantity,
			UnitPrice:           item.UnitPrice,
			TotalPrice:          item.TotalPrice,
			SpecialInstructions: item.SpecialInstructions,
		})
	}

	return response.OrderResponse{
		Id:             order.Id,
		OrderNumber:    order.OrderNumber,
		StaffId:        order.StaffId,
		CustomerName:   order.CustomerName,
		CustomerPhone:  order.CustomerPhone,
		Items:          items,
		Subtotal:       order.Subtotal,
		TaxAmount:      order.TaxAmount,
		DiscountAmount: order.DiscountAmount,
		TotalAmount:    order.TotalAmount,
		PaymentMethod:  string(order.PaymentMethod),
		PaymentStatus:  string(order.PaymentStatus),
		OrderStatus:    string(order.OrderStatus),
		Notes:          order.Notes,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
	}
}

func ToOrderListResponse(orders []*entities.Order) response.OrderListResponse {
	var orderResponses []response.OrderResponse
	for _, order := range orders {
		orderResponses = append(orderResponses, ToOrderResponse(order))
	}

	return response.OrderListResponse{
		Orders: orderResponses,
		Total:  len(orderResponses),
	}
}

func ToPaymentResponse(order *entities.Order, amountPaid float64) response.PaymentResponse {
	changeAmount := 0.0
	if amountPaid > order.TotalAmount {
		changeAmount = amountPaid - order.TotalAmount
	}

	return response.PaymentResponse{
		OrderId:       order.Id,
		TotalAmount:   order.TotalAmount,
		AmountPaid:    amountPaid,
		ChangeAmount:  changeAmount,
		PaymentMethod: string(order.PaymentMethod),
		PaymentStatus: string(order.PaymentStatus),
	}
}
