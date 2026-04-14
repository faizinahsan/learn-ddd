package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sklinkert/go-ddd/internal/domain/entities"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
	db "github.com/sklinkert/go-ddd/internal/infrastructure/db/sqlc"
)

type SqlcStaffRepository struct {
	queries *db.Queries
}

func NewSqlcStaffRepository(queries *db.Queries) repositories.StaffRepository {
	return &SqlcStaffRepository{queries: queries}
}

func (r *SqlcStaffRepository) Save(staff *entities.Staff) (*entities.Staff, error) {
	row, err := r.queries.CreateStaff(context.Background(), db.CreateStaffParams{
		Name:         staff.Name,
		Username:     staff.Username,
		PasswordHash: staff.PasswordHash,
		Role:         pgtype.Text{String: string(staff.Role), Valid: true},
		IsActive:     pgtype.Bool{Bool: staff.IsActive, Valid: true},
		CreatedAt:    timestamptzFromTime(staff.CreatedAt),
		UpdatedAt:    timestamptzFromTime(staff.UpdatedAt),
	})
	if err != nil {
		return nil, err
	}
	return r.toStaffEntity(row), nil
}

func (r *SqlcStaffRepository) FindById(id uuid.UUID) (*entities.Staff, error) {
	row, err := r.queries.GetStaffById(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return r.toStaffEntity(row), nil
}

func (r *SqlcStaffRepository) FindByUsername(username string) (*entities.Staff, error) {
	row, err := r.queries.GetStaffByUsername(context.Background(), username)
	if err != nil {
		return nil, err
	}
	return r.toStaffEntity(row), nil
}

func (r *SqlcStaffRepository) FindAll() ([]*entities.Staff, error) {
	rows, err := r.queries.GetAllStaff(context.Background())
	if err != nil {
		return nil, err
	}
	var staff []*entities.Staff
	for _, row := range rows {
		staff = append(staff, r.toStaffEntity(row))
	}
	return staff, nil
}

func (r *SqlcStaffRepository) Update(staff *entities.Staff) (*entities.Staff, error) {
	row, err := r.queries.UpdateStaff(context.Background(), db.UpdateStaffParams{
		ID:        staff.Id,
		Name:      staff.Name,
		Role:      pgtype.Text{String: string(staff.Role), Valid: true},
		IsActive:  pgtype.Bool{Bool: staff.IsActive, Valid: true},
		UpdatedAt: timestamptzFromTime(time.Now()),
	})
	if err != nil {
		return nil, err
	}
	return r.toStaffEntity(row), nil
}

func (r *SqlcStaffRepository) Delete(id uuid.UUID) error {
	staff, err := r.FindById(id)
	if err != nil {
		return err
	}
	staff.IsActive = false
	_, err = r.Update(staff)
	return err
}

// Mapper
func (r *SqlcStaffRepository) toStaffEntity(row db.Staff) *entities.Staff {
	return &entities.Staff{
		Id:           row.ID,
		Name:         row.Name,
		Username:     row.Username,
		PasswordHash: row.PasswordHash,
		Role:         entities.StaffRole(row.Role.String),
		IsActive:     row.IsActive.Bool,
		CreatedAt:    timeFromTimestamptz(row.CreatedAt),
		UpdatedAt:    timeFromTimestamptz(row.UpdatedAt),
	}
}
