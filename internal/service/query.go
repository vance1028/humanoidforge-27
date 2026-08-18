package service

import (
	"context"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/pagination"
)

func (s *Service) SearchRobotTasks(ctx context.Context, query pagination.Query, missionID string, status domain.RobotTaskStatus) (pagination.Page[domain.RobotTask], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListRobotTasks(ctx, query.Offset, query.Limit, missionID, status)
	if err != nil {
		return pagination.Page[domain.RobotTask]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
