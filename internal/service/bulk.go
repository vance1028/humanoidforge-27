package service

import (
	"context"
	"fmt"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

func (s *Service) CreateRobotTasksBulk(ctx context.Context, meta RequestMeta, requests []domain.RobotTaskRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.RobotTaskInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.RobotTaskInput{MissionID: request.MissionID, RobotUnitID: request.RobotUnitID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var robot_tasks []domain.RobotTask
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidateMissionRobotUnit(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidateMissionRobotUnit(ctx, input.MissionID, input.RobotUnitID); err != nil {
				return err
			}
			task, err := tx.CreateRobotTask(ctx, input)
			if err != nil {
				return err
			}
			robot_tasks = append(robot_tasks, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_missionBatch", requests[0].MissionID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(robot_tasks))
	for i, task := range robot_tasks {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, RobotTaskID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForRobotUnit(requests []domain.RobotTaskRequest, robotID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.RobotUnitID != robotID {
			return fmt.Errorf("task robot differs from missionBatch robot: %w", domain.ErrConflict)
		}
	}
	return nil
}
