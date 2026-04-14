// internal/application/query/staff_queries.go
package query

import (
	"github.com/google/uuid"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
)

type GetStaffByIdQuery struct {
	Id uuid.UUID `json:"id"`
}

type GetStaffByUsernameQuery struct {
	Username string `json:"username"`
}

type GetAllStaffQuery struct{}

type StaffQueryResult struct {
	Result *entities.Staff `json:"result"`
}

type StaffListQueryResult struct {
	Result []*entities.Staff `json:"result"`
}
