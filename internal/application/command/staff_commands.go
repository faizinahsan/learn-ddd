// internal/application/command/staff_commands.go
package command

import (
	"github.com/google/uuid"
)

type CreateStaffCommand struct {
	Name           string `json:"name"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	Role           string `json:"role"` // cashier, manager, admin
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type LoginCommand struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UpdateStaffCommand struct {
	Id             uuid.UUID `json:"id"`
	Name           string    `json:"name,omitempty"`
	Role           string    `json:"role,omitempty"`
	IsActive       *bool     `json:"is_active,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
}
