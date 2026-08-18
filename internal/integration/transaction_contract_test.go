package integration

import (
	"testing"

	"github.com/google/uuid"
	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
	"personal-robot-control/internal/service"
)

func TestStaffMemberCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingStaffMember := uuid.NewString()
	_, err := svc.RegisterStaffMember(ctx, service.RequestMeta{RequestID: "rollback", StaffMemberID: &missingStaffMember}, "Rollback StaffMember", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("operator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM operators WHERE name='Rollback StaffMember'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("operator survived audit rollback: %d", count)
	}
}

func TestRobotMissionBatchTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	missionBatchID, err := repo.CreateRobotMissionBatch(ctx, repository.RobotMissionBatchInput{Code: "ROLLBACK-ROUND", Method: "daily-robot", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingStaffMember := uuid.NewString()
	err = service.New(repo).StartRobotMissionBatch(ctx, service.RequestMeta{RequestID: "rollback", StaffMemberID: &missingStaffMember}, missionBatchID, 1)
	if err == nil {
		t.Fatal("missionBatch transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM mission_batches WHERE id=$1`, missionBatchID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.RobotMissionBatchQueued) || version != 1 {
		t.Fatalf("missionBatch survived audit rollback: status=%s version=%d", status, version)
	}
}
