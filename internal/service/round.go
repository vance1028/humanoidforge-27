package service

import (
	"context"
	"fmt"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

func (s *Service) StartRobotMissionBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeRobotMissionBatch(ctx, meta, id, version, domain.RobotMissionBatchRunning, "start")
}

func (s *Service) CompleteRobotMissionBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeRobotMissionBatch(ctx, meta, id, version, domain.RobotMissionBatchCompleted, "complete")
}

func (s *Service) CancelRobotMissionBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeRobotMissionBatch(ctx, meta, id, version, domain.RobotMissionBatchCancelled, "cancel")
}

func (s *Service) changeRobotMissionBatch(ctx context.Context, meta RequestMeta, id string, version int64, next domain.RobotMissionBatchStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartRobotMissionBatch(context.Context, string, int64) error
			CompleteRobotMissionBatch(context.Context, string, int64) error
			CancelRobotMissionBatch(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("missionBatch repository unavailable")
		}
		var err error
		switch next {
		case domain.RobotMissionBatchRunning:
			err = repo.StartRobotMissionBatch(ctx, id, version)
		case domain.RobotMissionBatchCompleted:
			err = repo.CompleteRobotMissionBatch(ctx, id, version)
		case domain.RobotMissionBatchCancelled:
			err = repo.CancelRobotMissionBatch(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "mission_batch", id, action, "success", nil))
	})
}
