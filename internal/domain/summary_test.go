package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]RobotTask{{Status: RobotTaskAccepted}, {Status: RobotTaskAccepted}, {Status: RobotTaskRejected}})
	if counts[RobotTaskAccepted] != 2 || counts[RobotTaskRejected] != 1 || counts[RobotTaskVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestMissionProgressCompleteRequiresNoRejectedRobotTasks(t *testing.T) {
	progress := MissionProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestStaffMemberCanAction(t *testing.T) {
	operator := StaffMember{ID: "o", Name: "Supervisor", Role: RoleSafetySupervisor}
	if !operator.Can("archive") || !operator.Can("review_telemetry") {
		t.Fatal("safety_supervisor permissions missing")
	}
	field := StaffMember{ID: "f", Name: "Field", Role: RoleRobotOperator}
	if field.Can("archive") {
		t.Fatal("robot_operator can archive")
	}
}
