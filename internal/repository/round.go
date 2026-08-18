package repository

import (
	"context"
	"fmt"

	"personal-robot-control/internal/domain"
)

func (p *Postgres) StartRobotMissionBatch(ctx context.Context, id string, version int64) error {
	return changeRobotMissionBatch(ctx, p.pool, id, domain.RobotMissionBatchRunning, version)
}
func (p *Postgres) CompleteRobotMissionBatch(ctx context.Context, id string, version int64) error {
	return changeRobotMissionBatch(ctx, p.pool, id, domain.RobotMissionBatchCompleted, version)
}
func (p *Postgres) CancelRobotMissionBatch(ctx context.Context, id string, version int64) error {
	return changeRobotMissionBatch(ctx, p.pool, id, domain.RobotMissionBatchCancelled, version)
}
func (t *transaction) StartRobotMissionBatch(ctx context.Context, id string, version int64) error {
	return changeRobotMissionBatch(ctx, t.tx, id, domain.RobotMissionBatchRunning, version)
}
func (t *transaction) CompleteRobotMissionBatch(ctx context.Context, id string, version int64) error {
	return changeRobotMissionBatch(ctx, t.tx, id, domain.RobotMissionBatchCompleted, version)
}
func (t *transaction) CancelRobotMissionBatch(ctx context.Context, id string, version int64) error {
	return changeRobotMissionBatch(ctx, t.tx, id, domain.RobotMissionBatchCancelled, version)
}

func changeRobotMissionBatch(ctx context.Context, q sqler, id string, status domain.RobotMissionBatchStatus, version int64) error {
	if status == domain.RobotMissionBatchCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE mission_batches SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('queued','running')
			AND NOT EXISTS (SELECT 1 FROM telemetry_events WHERE mission_batch_id=$1)
			RETURNING id
		), restored AS (
			UPDATE robot_tasks s SET status='accepted',version=version+1
			FROM mission_batch_tasks bs, changed
			WHERE bs.mission_batch_id=changed.id AND s.id=bs.robot_task_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel missionBatch: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.RobotMissionBatchRunning:
		allowedFrom = []string{string(domain.RobotMissionBatchQueued)}
	case domain.RobotMissionBatchCompleted:
		allowedFrom = []string{string(domain.RobotMissionBatchRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE mission_batches SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM mission_batch_tasks bs
			LEFT JOIN telemetry_events r ON r.mission_batch_id=bs.mission_batch_id AND r.robot_task_id=bs.robot_task_id
			WHERE bs.mission_batch_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change missionBatch: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
