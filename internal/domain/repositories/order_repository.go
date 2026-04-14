// internal/domain/repositories/order_repository.go
package repositories

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"time"
)

type OrderRepository interface {
	Save(order *entities.Order) (*entities.Order, error)
	FindById(id uuid.UUID) (*entities.Order, error)
	FindByOrderNumber(orderNumber string) (*entities.Order, error)
	FindByStaffId(staffId uuid.UUID) ([]*entities.Order, error)
	FindByDateRange(startDate, endDate time.Time) ([]*entities.Order, error)
	FindByStatus(status entities.OrderStatus) ([]*entities.Order, error)
	Update(order *entities.Order) (*entities.Order, error)
	Delete(id uuid.UUID) error
}
