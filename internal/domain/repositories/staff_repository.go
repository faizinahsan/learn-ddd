// internal/domain/repositories/staff_repository.go
package repositories

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
)

type StaffRepository interface {
	Save(staff *entities.Staff) (*entities.Staff, error)
	FindById(id uuid.UUID) (*entities.Staff, error)
	FindByUsername(username string) (*entities.Staff, error)
	FindAll() ([]*entities.Staff, error)
	Update(staff *entities.Staff) (*entities.Staff, error)
	Delete(id uuid.UUID) error
}
