// internal/domain/entities/order.go
package entities

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"time"
)

type OrderStatus string
type PaymentMethod string
type PaymentStatus string

const (
	OrderStatusNew       OrderStatus = "new"
	OrderStatusPreparing OrderStatus = "preparing"
	OrderStatusReady     OrderStatus = "ready"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"

	PaymentMethodCash    PaymentMethod = "cash"
	PaymentMethodCard    PaymentMethod = "card"
	PaymentMethodEWallet PaymentMethod = "ewallet"

	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

type Order struct {
	Id             uuid.UUID
	OrderNumber    string
	StaffId        uuid.UUID
	CustomerName   string
	CustomerPhone  string
	Items          []OrderItem
	Subtotal       float64
	TaxAmount      float64
	DiscountAmount float64
	TotalAmount    float64
	PaymentMethod  PaymentMethod
	PaymentStatus  PaymentStatus
	OrderStatus    OrderStatus
	Notes          string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type OrderItem struct {
	Id                  uuid.UUID
	OrderId             uuid.UUID
	MenuItemId          uuid.UUID
	MenuItem            *MenuItem // For display purposes
	Quantity            int
	UnitPrice           float64
	TotalPrice          float64
	SpecialInstructions string
	CreatedAt           time.Time
}

func (o *Order) validate() error {
	if o.StaffId == uuid.Nil {
		return errors.New("staff id is required")
	}
	if len(o.Items) == 0 {
		return errors.New("order must have at least one item")
	}
	if o.TotalAmount <= 0 {
		return errors.New("total amount must be greater than 0")
	}
	return nil
}

func NewOrder(staffId uuid.UUID, customerName, customerPhone string) *Order {
	now := time.Now()
	orderNumber := fmt.Sprintf("POS-%d%02d%02d-%d",
		now.Year(), now.Month(), now.Day(), now.Unix()%10000)

	return &Order{
		Id:            uuid.Must(uuid.NewV7()),
		OrderNumber:   orderNumber,
		StaffId:       staffId,
		CustomerName:  customerName,
		CustomerPhone: customerPhone,
		Items:         make([]OrderItem, 0),
		PaymentStatus: PaymentStatusPending,
		OrderStatus:   OrderStatusNew,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func (o *Order) AddItem(menuItem *MenuItem, quantity int, specialInstructions string) error {
	if !menuItem.IsAvailable {
		return errors.New("menu item is not available")
	}
	if quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	item := OrderItem{
		Id:                  uuid.Must(uuid.NewV7()),
		OrderId:             o.Id,
		MenuItemId:          menuItem.Id,
		MenuItem:            menuItem,
		Quantity:            quantity,
		UnitPrice:           menuItem.Price,
		TotalPrice:          menuItem.Price * float64(quantity),
		SpecialInstructions: specialInstructions,
		CreatedAt:           time.Now(),
	}

	o.Items = append(o.Items, item)
	o.calculateTotals()
	return nil
}

func (o *Order) RemoveItem(itemId uuid.UUID) error {
	for i, item := range o.Items {
		if item.Id == itemId {
			o.Items = append(o.Items[:i], o.Items[i+1:]...)
			o.calculateTotals()
			return nil
		}
	}
	return errors.New("item not found in order")
}

func (o *Order) calculateTotals() {
	o.Subtotal = 0
	for _, item := range o.Items {
		o.Subtotal += item.TotalPrice
	}

	// Tax 10%
	o.TaxAmount = o.Subtotal * 0.10
	o.TotalAmount = o.Subtotal + o.TaxAmount - o.DiscountAmount
	o.UpdatedAt = time.Now()
}

func (o *Order) ApplyDiscount(amount float64) error {
	if amount < 0 {
		return errors.New("discount amount cannot be negative")
	}
	if amount > o.Subtotal {
		return errors.New("discount cannot exceed subtotal")
	}

	o.DiscountAmount = amount
	o.calculateTotals()
	return nil
}

func (o *Order) ProcessPayment(method PaymentMethod) error {
	if o.PaymentStatus == PaymentStatusPaid {
		return errors.New("order is already paid")
	}

	o.PaymentMethod = method
	o.PaymentStatus = PaymentStatusPaid
	o.OrderStatus = OrderStatusPreparing
	o.UpdatedAt = time.Now()

	return o.validate()
}

func (o *Order) UpdateStatus(status OrderStatus) error {
	if o.PaymentStatus != PaymentStatusPaid && status != OrderStatusCancelled {
		return errors.New("cannot update status of unpaid order")
	}

	o.OrderStatus = status
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) Cancel() error {
	if o.PaymentStatus == PaymentStatusPaid {
		return errors.New("cannot cancel paid order")
	}

	o.OrderStatus = OrderStatusCancelled
	o.PaymentStatus = PaymentStatusCancelled
	o.UpdatedAt = time.Now()
	return nil
}
