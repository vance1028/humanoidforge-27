package domain

import (
	"fmt"
	"strings"
)

type RobotMissionBatch struct {
	ID         string
	Code       string
	Status     RobotMissionBatchStatus
	Method     string
	Capacity   int
	RobotTasks []string
	Version    int64
}

func (b RobotMissionBatch) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("robot round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("robot round capacity must be positive: %w", ErrConflict)
	}
	if len(b.RobotTasks) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b RobotMissionBatch) AddRobotTasks(ids []string) (RobotMissionBatch, error) {
	seen := make(map[string]struct{}, len(b.RobotTasks))
	for _, id := range b.RobotTasks {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return RobotMissionBatch{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return RobotMissionBatch{}, fmt.Errorf("duplicate task in robot round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.RobotTasks)+len(ids) > b.Capacity {
		return RobotMissionBatch{}, ErrCapacityExceeded
	}
	b.RobotTasks = append(append([]string(nil), b.RobotTasks...), ids...)
	return b, nil
}
