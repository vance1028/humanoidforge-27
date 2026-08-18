package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxRobotTasksPerRobotMissionBatch int
	MinimumRemainingTTL               time.Duration
	RequireHandoffChain               bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxRobotTasksPerRobotMissionBatch < 1 {
		return fmt.Errorf("max robot_tasks per missionBatch must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsRobotTask(task RobotTask, now time.Time) bool {
	if task.Status != RobotTaskAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SameMission(robot_tasks []RobotTask) bool {
	if len(robot_tasks) < 2 {
		return true
	}
	mission := robot_tasks[0].MissionID
	for _, task := range robot_tasks[1:] {
		if task.MissionID != mission {
			return false
		}
	}
	return true
}
