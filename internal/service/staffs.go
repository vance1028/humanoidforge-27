package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

func (s *Service) RegisterStaffMember(ctx context.Context, meta RequestMeta, name string, role domain.StaffMemberRole) (domain.StaffMember, error) {
	operator := domain.StaffMember{ID: uuid.NewString(), Name: name, Role: role}
	if err := operator.Validate(); err != nil {
		return domain.StaffMember{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateStaffMember(context.Context, domain.StaffMember) error
		})
		if !ok {
			return fmt.Errorf("operator repository unavailable")
		}
		if err := repo.CreateStaffMember(ctx, operator); err != nil {
			return fmt.Errorf("register operator: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "operator", operator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.StaffMember{}, err
	}
	return operator, nil
}

func (s *Service) LoadStaffMember(ctx context.Context, id string) (domain.StaffMember, error) {
	if repo, ok := s.repo.(interface {
		GetStaffMember(context.Context, string) (domain.StaffMember, error)
	}); ok {
		return repo.GetStaffMember(ctx, id)
	}
	return domain.StaffMember{}, fmt.Errorf("operator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
