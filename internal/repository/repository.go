package repository

import (
	"context"
	"time"

	"personal-robot-control/internal/domain"
)

type Page struct {
	Items  []domain.RobotTask `json:"items"`
	Total  int                `json:"total"`
	Offset int                `json:"offset"`
	Limit  int                `json:"limit"`
}

type RobotUnitInput struct {
	MissionID     string `json:"mission_id"`
	Code          string `json:"code"`
	RoomLabel     string `json:"room_label"`
	RequiredTasks int    `json:"required_tasks"`
}

type RobotTaskInput struct {
	MissionID   string    `json:"mission_id"`
	RobotUnitID string    `json:"robot_id"`
	TaskCode    string    `json:"task_code"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type HandoffInput struct {
	RobotTaskID string
	From        *string
	To          string
	Location    string
	RecordedAt  time.Time
	Note        string
}

type RobotMissionBatchInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type ObservationInput struct {
	RobotTaskID         string    `json:"robot_task_id"`
	RobotMissionBatchID string    `json:"mission_batch_id"`
	RecorderID          string    `json:"recorded_by"`
	RiskScore           float64   `json:"risk_score"`
	Scale               string    `json:"scale"`
	AlertThreshold      float64   `json:"alert_threshold"`
	ObservedAt          time.Time `json:"observed_at"`
}

type InterventionInput struct {
	RobotTaskID string    `json:"robot_task_id"`
	Kind        string    `json:"kind"`
	Reason      string    `json:"reason"`
	DueAt       time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID     string
	StaffMemberID *string
	ObjectType    string
	ObjectID      string
	Action        string
	Outcome       string
	Detail        []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreateMission(context.Context, *domain.Mission) error
	GetMission(context.Context, string) (domain.Mission, error)
	AdvanceMission(context.Context, string, domain.MissionStatus, int64) error
	CreateRobotUnit(context.Context, RobotUnitInput) (string, error)
	CreateRobotTask(context.Context, RobotTaskInput) (domain.RobotTask, error)
	GetRobotTask(context.Context, string) (domain.RobotTask, error)
	MoveRobotTask(context.Context, string, domain.RobotTaskStatus, int64, time.Time) error
	RecordHandoff(context.Context, HandoffInput) error
	CreateRobotMissionBatch(context.Context, RobotMissionBatchInput) (string, error)
	AttachRobotTasks(context.Context, string, []string) error
	CreateObservation(context.Context, ObservationInput) (string, error)
	ReviewObservationRecord(context.Context, string, bool, int64, time.Time) error
	CreateIntervention(context.Context, InterventionInput) (string, error)
	ListRobotTasks(context.Context, int, int, string, domain.RobotTaskStatus) (Page, error)
	DueInterventions(context.Context, time.Time, int) ([]InterventionInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
