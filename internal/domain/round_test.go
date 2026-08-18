package domain

import (
	"errors"
	"testing"
)

func TestRobotMissionBatchAddsRobotTasksWithoutSharingSlice(t *testing.T) {
	b := RobotMissionBatch{Code: "B-1", Method: "water-ph", Capacity: 3, RobotTasks: []string{"s1"}}
	updated, err := b.AddRobotTasks([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.RobotTasks[0] = "changed"
	if b.RobotTasks[0] != "s1" {
		t.Fatal("missionBatch input slice was polluted")
	}
	if len(updated.RobotTasks) != 2 {
		t.Fatalf("robot_tasks = %v", updated.RobotTasks)
	}
}

func TestRobotMissionBatchRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := RobotMissionBatch{Code: "B-1", Method: "water-ph", Capacity: 2, RobotTasks: []string{"s1"}}
	if _, err := b.AddRobotTasks([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddRobotTasks([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestRobotMissionBatchValidation(t *testing.T) {
	if err := (RobotMissionBatch{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (RobotMissionBatch{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
