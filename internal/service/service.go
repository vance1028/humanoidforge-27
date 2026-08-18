package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	platformclock "personal-robot-control/internal/clock"
	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: platformclock.Now}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		platformclock.Override(clock)
		s.now = platformclock.Now
	}
	return s
}

type RequestMeta struct {
	RequestID     string
	StaffMemberID *string
}

type CreateMissionRequest struct {
	Code       string
	Name       string
	Timezone   string
	StartsAt   time.Time
	EndsAt     time.Time
	CreatedBy  string
	RobotUnits []repository.RobotUnitInput
}

type CreateMissionResponse struct {
	Mission      domain.Mission `json:"mission"`
	RobotUnitIDs []string       `json:"robot_ids"`
}

func (s *Service) CreateMission(ctx context.Context, meta RequestMeta, in CreateMissionRequest) (CreateMissionResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.RobotUnits) == 0 {
		return CreateMissionResponse{}, fmt.Errorf("code, name, creator and robots are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreateMissionResponse{}, err
	}
	if err := validateCode(in.Name, "mission name"); err != nil {
		return CreateMissionResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreateMissionResponse{}, fmt.Errorf("invalid mission timezone: %w", domain.ErrConflict)
	}
	seenRobotUnits := make(map[string]struct{}, len(in.RobotUnits))
	for _, robot := range in.RobotUnits {
		if err := (domain.RobotUnit{Code: robot.Code, RoomLabel: robot.RoomLabel, RequiredTasks: robot.RequiredTasks}).Validate(); err != nil {
			return CreateMissionResponse{}, err
		}
		if err := domain.ValidateBusinessCode(robot.Code); err != nil {
			return CreateMissionResponse{}, err
		}
		if _, exists := seenRobotUnits[robot.Code]; exists {
			return CreateMissionResponse{}, fmt.Errorf("duplicate robot code %s: %w", robot.Code, domain.ErrConflict)
		}
		seenRobotUnits[robot.Code] = struct{}{}
	}
	mission := domain.Mission{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.MissionDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := mission.ValidateWindow(s.now()); err != nil {
		return CreateMissionResponse{}, err
	}
	response := CreateMissionResponse{Mission: mission, RobotUnitIDs: make([]string, 0, len(in.RobotUnits))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreateMission(ctx, &mission); err != nil {
			return err
		}
		for _, robot := range in.RobotUnits {
			robot.MissionID = mission.ID
			id, err := tx.CreateRobotUnit(ctx, robot)
			if err != nil {
				return err
			}
			response.RobotUnitIDs = append(response.RobotUnitIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "robot_mission", mission.ID, "create", "success", nil))
	})
	if err != nil {
		return CreateMissionResponse{}, err
	}
	return response, nil
}

func (s *Service) ScheduleMission(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceMission(ctx, meta, id, domain.MissionScheduled, version, "schedule")
}

func (s *Service) ActivateMission(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceMission(ctx, meta, id, domain.MissionActive, version, "activate")
}

func (s *Service) CloseMission(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceMission(ctx, meta, id, domain.MissionClosed, version, "close")
}

func (s *Service) advanceMission(ctx context.Context, meta RequestMeta, id string, next domain.MissionStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		mission, err := tx.GetMission(ctx, id)
		if err != nil {
			return err
		}
		if !mission.Status.CanMoveTo(next) {
			return fmt.Errorf("mission %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvanceMission(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "robot_mission", id, action, "success", nil))
	})
}

func (s *Service) CreateRobotTask(ctx context.Context, meta RequestMeta, in repository.RobotTaskInput) (domain.RobotTask, error) {
	request := domain.RobotTaskRequest{MissionID: in.MissionID, RobotUnitID: in.RobotUnitID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.RobotTask{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.RobotTask{}, err
	}
	var task domain.RobotTask
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidateMissionRobotUnit(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidateMissionRobotUnit(ctx, in.MissionID, in.RobotUnitID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateRobotTask(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "robot_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteRobotTask(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveRobotTask(ctx, meta, id, version, domain.RobotTaskCompleted, "complete")
}

func (s *Service) HandoffRobotTask(ctx context.Context, meta RequestMeta, in repository.HandoffInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveRobotTask(ctx, in.RobotTaskID, domain.RobotTaskHandoffPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordHandoff(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "robot_task", in.RobotTaskID, "device_transfer", "success", nil))
	})
}

func (s *Service) AcceptRobotTask(ctx context.Context, meta RequestMeta, in repository.HandoffInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveRobotTask(ctx, in.RobotTaskID, domain.RobotTaskAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordHandoff(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "robot_task", in.RobotTaskID, "accept", "success", nil))
	})
}

func (s *Service) CreateRobotMissionBatch(ctx context.Context, meta RequestMeta, in repository.RobotMissionBatchInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.RobotMissionBatch{Code: in.Code, Method: in.Method, Capacity: in.Capacity, RobotTasks: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateRobotMissionBatch(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachRobotTasks(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "mission_batch", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitObservation(ctx context.Context, meta RequestMeta, in repository.ObservationInput) (string, error) {
	if in.RobotTaskID == "" || in.RobotMissionBatchID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("telemetry identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateObservation(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateObservationTarget(context.Context, string, string) error
			GetStaffMember(context.Context, string) (domain.StaffMember, error)
		})
		if !ok {
			return fmt.Errorf("telemetry target repository unavailable")
		}
		if err := target.ValidateObservationTarget(ctx, in.RobotTaskID, in.RobotMissionBatchID); err != nil {
			return err
		}
		recorder, err := target.GetStaffMember(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordObservation() {
			return fmt.Errorf("operator role %s cannot record telemetry_events: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreateObservation(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "telemetry", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewObservation(ctx context.Context, meta RequestMeta, telemetryID, taskID string, accepted bool, telemetryVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		telemetry, ok := tx.(interface {
			ObservationTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("telemetry query repository unavailable")
		}
		actualRobotTaskID, err := telemetry.ObservationTaskID(ctx, telemetryID)
		if err != nil {
			return err
		}
		if actualRobotTaskID != taskID {
			return fmt.Errorf("telemetry and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewObservationRecord(ctx, telemetryID, accepted, telemetryVersion, s.now()); err != nil {
			return err
		}
		next := domain.RobotTaskVerified
		if !accepted {
			next = domain.RobotTaskRejected
		}
		if err := tx.MoveRobotTask(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			safety_alertID, err := tx.CreateIntervention(ctx, repository.InterventionInput{RobotTaskID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "safety_alert", safety_alertID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "telemetry", telemetryID, "review", "success", nil))
	})
}

func (s *Service) ArchiveRobotTask(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveRobotTask(ctx, meta, taskID, version, domain.RobotTaskArchived, "archive")
}

func (s *Service) ListRobotTasks(ctx context.Context, offset, limit int, missionID string, status domain.RobotTaskStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListRobotTasks(ctx, offset, limit, missionID, status)
}

func (s *Service) DueInterventions(ctx context.Context, before time.Time, limit int) ([]repository.InterventionInput, error) {
	return s.repo.DueInterventions(ctx, before, limit)
}

func (s *Service) moveRobotTask(ctx context.Context, meta RequestMeta, id string, version int64, next domain.RobotTaskStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetRobotTask(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.RobotTaskCompleted {
			mission, err := tx.GetMission(ctx, task.MissionID)
			if err != nil {
				return err
			}
			if !mission.CanExecuteAt(s.now()) {
				return fmt.Errorf("mission is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveRobotTask(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "robot_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, StaffMemberID: meta.StaffMemberID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
