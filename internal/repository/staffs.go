package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"personal-robot-control/internal/domain"
)

func (p *Postgres) CreateStaffMember(ctx context.Context, operator domain.StaffMember) error {
	return createStaffMember(ctx, p.pool, operator)
}
func (t *transaction) CreateStaffMember(ctx context.Context, operator domain.StaffMember) error {
	return createStaffMember(ctx, t.tx, operator)
}

func (p *Postgres) GetStaffMember(ctx context.Context, id string) (domain.StaffMember, error) {
	return getStaffMember(ctx, p.pool, id)
}
func (t *transaction) GetStaffMember(ctx context.Context, id string) (domain.StaffMember, error) {
	return getStaffMember(ctx, t.tx, id)
}

func createStaffMember(ctx context.Context, q sqler, operator domain.StaffMember) error {
	if err := operator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO operators(id,name,role) VALUES ($1,$2,$3)`, operator.ID, operator.Name, operator.Role)
	return wrapWrite(err)
}

func getStaffMember(ctx context.Context, q sqler, id string) (domain.StaffMember, error) {
	var operator domain.StaffMember
	err := q.QueryRow(ctx, `SELECT id,name,role FROM operators WHERE id=$1`, id).Scan(&operator.ID, &operator.Name, &operator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StaffMember{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.StaffMember{}, fmt.Errorf("get operator: %w", err)
	}
	return operator, nil
}
