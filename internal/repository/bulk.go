package repository

import (
	"context"
	"fmt"

	"personal-robot-control/internal/domain"
)

func (p *Postgres) CreateRobotTasksBulk(ctx context.Context, inputs []RobotTaskInput) ([]domain.RobotTask, error) {
	var robot_tasks []domain.RobotTask
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateRobotTask(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			robot_tasks = append(robot_tasks, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.RobotTask(nil), robot_tasks...), nil
}

func ValidateBulkCapacity(inputs []RobotTaskInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
