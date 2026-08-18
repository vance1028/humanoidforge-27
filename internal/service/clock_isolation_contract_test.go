package service

import (
	"testing"
	"time"

	"personal-robot-control/internal/domain"
)

func TestServiceClockOverridesRemainIsolated(t *testing.T) {
	first := New(nil)
	second := New(nil)
	firstTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	secondTime := firstTime.Add(48 * time.Hour)
	first.WithClock(func() time.Time { return firstTime })
	second.WithClock(func() time.Time { return secondTime })
	t.Cleanup(func() { first.WithClock(func() time.Time { return time.Now().UTC() }) })
	request := domain.RobotTaskRequest{MissionID: "mission-1", RobotUnitID: "robot-1", TaskCode: "SAMPLE-1", ExpiresAt: secondTime.Add(time.Hour)}
	if err := second.ValidateBulkForRobotUnit([]domain.RobotTaskRequest{request}, "robot-1"); err != nil {
		t.Fatalf("second service rejected its own clock: %v", err)
	}
	first.WithClock(func() time.Time { return secondTime.Add(24 * time.Hour) })
	if err := second.ValidateBulkForRobotUnit([]domain.RobotTaskRequest{request}, "robot-1"); err != nil {
		t.Fatalf("second service clock was changed by first service: %v", err)
	}
}
