package integration

import (
	"errors"
	"testing"
	"time"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
	"personal-robot-control/internal/service"
)

func TestMissionProgressCountsEachRobotUnitRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "progress"}, service.CreateMissionRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		RobotUnits: []repository.RobotUnitInput{{Code: "P-1", RoomLabel: "A", RequiredTasks: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateRobotTask(ctx, repository.RobotTaskInput{MissionID: mission.Mission.ID, RobotUnitID: mission.RobotUnitIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.MissionProgress(ctx, mission.Mission.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.RobotUnits != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsMissionRobotTasks(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateMissionResponse {
		mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: code}, service.CreateMissionRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
			RobotUnits: []repository.RobotUnitInput{{Code: code + "-ROBOT", RoomLabel: "A", RequiredTasks: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return mission
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ mission, robot, code string }{{first.Mission.ID, first.RobotUnitIDs[0], "REPORT-S1"}, {second.Mission.ID, second.RobotUnitIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateRobotTask(ctx, repository.RobotTaskInput{MissionID: item.mission, RobotUnitID: item.robot, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.Mission.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].MissionID != first.Mission.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestRobotMissionBatchRejectsRobotTasksThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "missionBatch"}, service.CreateMissionRequest{
		Code: "ROUND-READY", Name: "RobotMissionBatch", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		RobotUnits: []repository.RobotUnitInput{{Code: "B-1", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateRobotTask(ctx, service.RequestMeta{RequestID: "task"}, repository.RobotTaskInput{MissionID: mission.Mission.ID, RobotUnitID: mission.RobotUnitIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateRobotMissionBatch(ctx, service.RequestMeta{RequestID: "missionBatch-create"}, repository.RobotMissionBatchInput{Code: "B-1", Method: "daily-robot", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var mission_batches int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM mission_batches WHERE code='B-1'`).Scan(&mission_batches); err != nil {
		t.Fatal(err)
	}
	if mission_batches != 0 {
		t.Fatalf("partial missionBatch count=%d", mission_batches)
	}
}

func TestRobotMissionBatchAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	missionBatchID, err := repo.CreateRobotMissionBatch(ctx, repository.RobotMissionBatchInput{Code: "STATE-B", Method: "daily-robot", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteRobotMissionBatch(ctx, missionBatchID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missionBatch err=%v", err)
	}
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	svc := service.New(repo)
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateMissionRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		RobotUnits: []repository.RobotUnitInput{{Code: "A-1", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(mission.Mission.ID, mission.RobotUnitIDs[0], operator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestRobotTaskRejectsRobotUnitFromAnotherMission(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateMissionResponse {
		mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: code}, service.CreateMissionRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
			RobotUnits: []repository.RobotUnitInput{{Code: code + "-ROBOT", RoomLabel: "A", RequiredTasks: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return mission
	}
	first := create("ROBOT-PLAN-A")
	second := create("ROBOT-PLAN-B")
	_, err := svc.CreateRobotTask(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.RobotTaskInput{
		MissionID: first.Mission.ID, RobotUnitID: second.RobotUnitIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM robot_tasks WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredRobotTaskReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "expiry-mission"}, service.CreateMissionRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: operator,
		RobotUnits: []repository.RobotUnitInput{{Code: "EXPIRY-ROBOT", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO robot_tasks(id,mission_id,robot_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','queued',$3,1) RETURNING id`, mission.Mission.ID, mission.RobotUnitIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredRobotTasks(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM robot_tasks WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.RobotTaskRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
