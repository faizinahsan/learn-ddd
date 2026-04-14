// internal/domain/entities/staff.go
package entities

import (
	"errors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type StaffRole string

const (
	RoleCashier StaffRole = "cashier"
	RoleManager StaffRole = "manager"
	RoleAdmin   StaffRole = "admin"
)

type Staff struct {
	Id           uuid.UUID
	Name         string
	Username     string
	PasswordHash string
	Role         StaffRole
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (s *Staff) validate() error {
	if s.Name == "" {
		return errors.New("staff name is required")
	}
	if s.Username == "" {
		return errors.New("username is required")
	}
	if len(s.Username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	return nil
}

func NewStaff(name, username, password string, role StaffRole) (*Staff, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	staff := &Staff{
		Id:           uuid.Must(uuid.NewV7()),
		Name:         name,
		Username:     username,
		PasswordHash: string(hashedPassword),
		Role:         role,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := staff.validate(); err != nil {
		return nil, err
	}
	return staff, nil
}

func (s *Staff) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(s.PasswordHash), []byte(password))
	return err == nil
}

func (s *Staff) UpdatePassword(newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	s.PasswordHash = string(hashedPassword)
	s.UpdatedAt = time.Now()
	return nil
}

func (s *Staff) HasPermission(action string) bool {
	switch s.Role {
	case RoleAdmin:
		return true
	case RoleManager:
		return action != "manage_staff"
	case RoleCashier:
		return action == "create_order" || action == "view_menu"
	default:
		return false
	}
}
