package service

import (
	"context"
	"fmt"
	"time"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

func (s *Service) MarkExpiredRobotTasks(ctx context.Context, now time.Time, limit int) (repository.ReconcileResult, error) {
	repo, ok := s.repo.(interface {
		MarkExpiredRobotTasks(context.Context, time.Time, int) (repository.ReconcileResult, error)
	})
	if !ok {
		return repository.ReconcileResult{}, fmt.Errorf("reconcile repository unavailable")
	}
	return repo.MarkExpiredRobotTasks(ctx, now, limit)
}

func (s *Service) SearchRobotTasksAdvanced(ctx context.Context, request domain.SearchRequest) (repository.Page, error) {
	repo, ok := s.repo.(interface {
		SearchRobotTasks(context.Context, domain.SearchRequest) (repository.Page, error)
	})
	if !ok {
		return repository.Page{}, fmt.Errorf("search repository unavailable")
	}
	return repo.SearchRobotTasks(ctx, request)
}
