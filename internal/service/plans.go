package service

import (
	"context"
	"fmt"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

func (s *Service) ListMissions(ctx context.Context, filter repository.MissionFilter) ([]domain.Mission, int, error) {
	repo, ok := s.repo.(interface {
		ListMissions(context.Context, repository.MissionFilter) ([]domain.Mission, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("mission query repository unavailable")
	}
	items, total, err := repo.ListMissions(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.Mission(nil), items...), total, nil
}

func (s *Service) ListMissionRobotUnits(ctx context.Context, missionID string) ([]domain.RobotUnit, error) {
	repo, ok := s.repo.(interface {
		ListMissionRobotUnits(context.Context, string) ([]domain.RobotUnit, error)
	})
	if !ok {
		return nil, fmt.Errorf("robot query repository unavailable")
	}
	items, err := repo.ListMissionRobotUnits(ctx, missionID)
	if err != nil {
		return nil, err
	}
	return append([]domain.RobotUnit(nil), items...), nil
}
