package service

import (
	"errors"
	"testing"
	"time"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

func TestCreateRobotMissionBatchRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateRobotMissionBatch(t.Context(), RequestMeta{}, repository.RobotMissionBatchInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty missionBatch error = %v", err)
	}
	if _, err := svc.CreateRobotMissionBatch(t.Context(), RequestMeta{}, repository.RobotMissionBatchInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized missionBatch error = %v", err)
	}
}

func TestCreateMissionRejectsMissingRobotUnitsBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreateMission(t.Context(), RequestMeta{}, CreateMissionRequest{Code: "P", Name: "Mission", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "operator", RobotUnits: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing robots error = %v", err)
	}
}

func TestReviewObservationRejectsInvalidRobotTaskVersion(t *testing.T) {
	if domain.RobotTaskStatus("in_progress").CanMoveTo(domain.RobotTaskRejected) == false {
		t.Fatal("in-progress robot should support rejection")
	}
	if domain.RobotTaskStatus("queued").CanMoveTo(domain.RobotTaskRejected) {
		t.Fatal("queued task cannot be rejected")
	}
}
