package service

import (
	"context"
	"errors"
	"testing"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

type operatorTransactionRepository struct {
	repository.Repository
	operators map[string]domain.StaffMember
	auditErr  error
}

func (r *operatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.StaffMember, len(r.operators))
	for id, operator := range r.operators {
		pending[id] = operator
	}
	tx := &operatorTransactionRepository{operators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.operators = pending
	return nil
}

func (r *operatorTransactionRepository) CreateStaffMemberOutsideTransaction(_ context.Context, operator domain.StaffMember) error {
	r.operators[operator.ID] = operator
	return nil
}

func (r *operatorTransactionRepository) CreateStaffMember(_ context.Context, operator domain.StaffMember) error {
	r.operators[operator.ID] = operator
	return nil
}

func (r *operatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestStaffMemberRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &operatorTransactionRepository{operators: map[string]domain.StaffMember{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterStaffMember(t.Context(), RequestMeta{RequestID: "operator-create"}, "Rollback StaffMember", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("operator registration succeeded despite audit failure")
	}
	if len(repo.operators) != 0 {
		t.Fatalf("persisted operators=%d", len(repo.operators))
	}
}
