package services

import (
	"context"
	"errors"

	"github.com/sklinkert/go-ddd/internal/application/command"
	"github.com/sklinkert/go-ddd/internal/application/common"
	q "github.com/sklinkert/go-ddd/internal/application/query"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
)

type StaffService struct {
	staffRepo       repositories.StaffRepository
	idempotencyRepo repositories.IdempotencyRepository
}

func NewStaffService(
	staffRepo repositories.StaffRepository,
	idempotencyRepo repositories.IdempotencyRepository,
) *StaffService {
	return &StaffService{
		staffRepo:       staffRepo,
		idempotencyRepo: idempotencyRepo,
	}
}

func (s *StaffService) CreateStaff(cmd *command.CreateStaffCommand) (*common.StaffResult, error) {
	ctx := context.Background()

	if cmd.IdempotencyKey != "" {
		if record, err := s.idempotencyRepo.FindByKey(ctx, cmd.IdempotencyKey); err == nil {
			var result common.StaffResult
			if err := record.UnmarshalResponse(&result); err == nil {
				return &result, nil
			}
		}
	}

	if _, err := s.staffRepo.FindByUsername(cmd.Username); err == nil {
		return nil, errors.New("username already exists")
	}

	staff, err := entities.NewStaff(cmd.Name, cmd.Username, cmd.Password, entities.StaffRole(cmd.Role))
	if err != nil {
		return nil, err
	}

	savedStaff, err := s.staffRepo.Save(staff)
	if err != nil {
		return nil, err
	}

	result := &common.StaffResult{Result: savedStaff}

	if cmd.IdempotencyKey != "" {
		s.idempotencyRepo.Save(ctx, cmd.IdempotencyKey, cmd, result, 201)
	}

	return result, nil
}

func (s *StaffService) Login(cmd *command.LoginCommand) (*common.LoginResult, error) {
	staff, err := s.staffRepo.FindByUsername(cmd.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if !staff.IsActive {
		return nil, errors.New("staff account is inactive")
	}

	if !staff.CheckPassword(cmd.Password) {
		return nil, errors.New("invalid username or password")
	}

	return &common.LoginResult{Staff: staff}, nil
}

func (s *StaffService) UpdateStaff(cmd *command.UpdateStaffCommand) (*common.StaffResult, error) {
	staff, err := s.staffRepo.FindById(cmd.Id)
	if err != nil {
		return nil, errors.New("staff not found")
	}

	if cmd.Name != nil {
		staff.Name = *cmd.Name
	}
	if cmd.Role != nil {
		staff.Role = entities.StaffRole(*cmd.Role)
	}
	if cmd.IsActive != nil {
		staff.IsActive = *cmd.IsActive
	}

	updatedStaff, err := s.staffRepo.Update(staff)
	if err != nil {
		return nil, err
	}

	return &common.StaffResult{Result: updatedStaff}, nil
}

func (s *StaffService) FindAllStaff() (*q.StaffListQueryResult, error) {
	staff, err := s.staffRepo.FindAll()
	if err != nil {
		return nil, err
	}
	return &q.StaffListQueryResult{Result: staff}, nil
}

func (s *StaffService) FindStaffById(query *q.GetStaffByIdQuery) (*q.StaffQueryResult, error) {
	staff, err := s.staffRepo.FindById(query.Id)
	if err != nil {
		return nil, err
	}
	return &q.StaffQueryResult{Result: staff}, nil
}
