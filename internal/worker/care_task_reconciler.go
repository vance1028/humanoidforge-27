package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"personal-robot-control/internal/domain"
)

type RobotTaskExpiryRepository interface {
	ExpiringRobotTasks(context.Context, time.Time, int) ([]domain.RobotTask, error)
}

type RobotTaskExpiryReconciler struct {
	repo    RobotTaskExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewRobotTaskExpiryReconciler(repo RobotTaskExpiryRepository, logger *slog.Logger, metrics *Metrics) *RobotTaskExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &RobotTaskExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *RobotTaskExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringRobotTasks(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "robot_task_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
