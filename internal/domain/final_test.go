package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []RobotTask{{ID: "a", TaskCode: "A", Status: RobotTaskAccepted}, {ID: "c", TaskCode: "C", Status: RobotTaskAccepted}, {ID: "b", TaskCode: "B", Status: RobotTaskAccepted}}
	got := SearchRobotTasks(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSameMissionRequiresAllRobotTasksToMatch(t *testing.T) {
	if !SameMission([]RobotTask{{MissionID: "p"}, {MissionID: "p"}}) {
		t.Fatal("same missions rejected")
	}
	if SameMission([]RobotTask{{MissionID: "p"}, {MissionID: "q"}}) {
		t.Fatal("different missions accepted")
	}
}

func TestInterventionRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := Intervention{RobotTaskID: "s", Kind: "reassess", Status: InterventionOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestRobotMissionBatchRejectsBlankRobotTaskID(t *testing.T) {
	b := RobotMissionBatch{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddRobotTasks([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestMissionSummaryContainsStableFields(t *testing.T) {
	p := Mission{ID: "p", Code: "P-1", Status: MissionDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
