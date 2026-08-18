package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"personal-robot-control/internal/domain"
)

func (p *Postgres) ValidateMissionRobotUnit(ctx context.Context, missionID, robotID string) error {
	return validateMissionRobotUnit(ctx, p.pool, missionID, robotID)
}

func (t *transaction) ValidateMissionRobotUnit(ctx context.Context, missionID, robotID string) error {
	return validateMissionRobotUnit(ctx, t.tx, missionID, robotID)
}

func validateMissionRobotUnit(ctx context.Context, q sqler, missionID, robotID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM mission_robots WHERE id=$1 AND mission_id=$2)`, robotID, missionID).Scan(&exists); err != nil {
		return fmt.Errorf("validate mission robot: %w", err)
	}
	if !exists {
		return fmt.Errorf("robot does not belong to mission: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateObservationTarget(ctx context.Context, taskID, missionBatchID string) error {
	return validateObservationTarget(ctx, p.pool, taskID, missionBatchID)
}

func (t *transaction) ValidateObservationTarget(ctx context.Context, taskID, missionBatchID string) error {
	return validateObservationTarget(ctx, t.tx, taskID, missionBatchID)
}

func validateObservationTarget(ctx context.Context, q sqler, taskID, missionBatchID string) error {
	var taskStatus, missionBatchStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM mission_batch_tasks bs JOIN robot_tasks s ON s.id=bs.robot_task_id JOIN mission_batches b ON b.id=bs.mission_batch_id WHERE bs.robot_task_id=$1 AND bs.mission_batch_id=$2`, taskID, missionBatchID).Scan(&taskStatus, &missionBatchStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to missionBatch: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate telemetry target: %w", err)
	}
	if taskStatus != string(domain.RobotTaskInProgress) || missionBatchStatus != string(domain.RobotMissionBatchRunning) {
		return fmt.Errorf("task and robot round are not ready for an telemetry: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) ObservationTaskID(ctx context.Context, telemetryID string) (string, error) {
	return telemetryRobotTaskID(ctx, p.pool, telemetryID)
}

func (t *transaction) ObservationTaskID(ctx context.Context, telemetryID string) (string, error) {
	return telemetryRobotTaskID(ctx, t.tx, telemetryID)
}

func telemetryRobotTaskID(ctx context.Context, q sqler, telemetryID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT robot_task_id FROM telemetry_events WHERE id=$1`, telemetryID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get telemetry task: %w", err)
	}
	return taskID, nil
}
