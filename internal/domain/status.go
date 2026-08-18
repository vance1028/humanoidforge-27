package domain

import (
	"fmt"
	"time"
)

type MissionStatus string

const (
	MissionDraft     MissionStatus = "draft"
	MissionScheduled MissionStatus = "scheduled"
	MissionActive    MissionStatus = "active"
	MissionClosed    MissionStatus = "closed"
)

func (s MissionStatus) CanMoveTo(next MissionStatus) bool {
	switch s {
	case MissionDraft:
		return next == MissionScheduled
	case MissionScheduled:
		return next == MissionActive || next == MissionClosed
	case MissionActive:
		return next == MissionClosed
	default:
		return false
	}
}

type RobotTaskStatus string

const (
	RobotTaskQueued         RobotTaskStatus = "queued"
	RobotTaskCompleted      RobotTaskStatus = "completed"
	RobotTaskHandoffPending RobotTaskStatus = "device_transfer_pending"
	RobotTaskAccepted       RobotTaskStatus = "accepted"
	RobotTaskInProgress     RobotTaskStatus = "in_progress"
	RobotTaskVerified       RobotTaskStatus = "verified"
	RobotTaskRejected       RobotTaskStatus = "rejected"
	RobotTaskArchived       RobotTaskStatus = "archived"
)

func (s RobotTaskStatus) CanMoveTo(next RobotTaskStatus) bool {
	switch s {
	case RobotTaskQueued:
		return next == RobotTaskCompleted
	case RobotTaskCompleted:
		return next == RobotTaskHandoffPending
	case RobotTaskHandoffPending:
		return next == RobotTaskAccepted
	case RobotTaskAccepted:
		return next == RobotTaskInProgress
	case RobotTaskInProgress:
		return next == RobotTaskVerified || next == RobotTaskRejected
	case RobotTaskRejected:
		return next == RobotTaskArchived
	case RobotTaskVerified:
		return next == RobotTaskArchived
	default:
		return false
	}
}

type Mission struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	Status    MissionStatus `json:"status"`
	Timezone  string        `json:"timezone"`
	StartsAt  time.Time     `json:"starts_at"`
	EndsAt    time.Time     `json:"ends_at"`
	Version   int64         `json:"version"`
	CreatedBy string        `json:"created_by"`
}

func (p Mission) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("mission end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != MissionClosed {
		return fmt.Errorf("mission window has elapsed: %w", ErrExpired)
	}
	return nil
}

type RobotTask struct {
	ID          string          `json:"id"`
	MissionID   string          `json:"mission_id"`
	RobotUnitID string          `json:"robot_id"`
	TaskCode    string          `json:"task_code"`
	Status      RobotTaskStatus `json:"status"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	AcceptedAt  *time.Time      `json:"accepted_at,omitempty"`
	ExpiresAt   time.Time       `json:"expires_at"`
	Version     int64           `json:"version"`
}

func EligibleForExecution(status RobotTaskStatus, expiresAt, now time.Time) bool {
	if status != RobotTaskAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s RobotTask) Move(next RobotTaskStatus, now time.Time) (RobotTask, error) {
	if !s.Status.CanMoveTo(next) {
		return RobotTask{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != RobotTaskArchived {
		return RobotTask{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == RobotTaskCompleted {
		s.CompletedAt = &now
	}
	if next == RobotTaskAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type RobotMissionBatchStatus string

const (
	RobotMissionBatchQueued    RobotMissionBatchStatus = "queued"
	RobotMissionBatchRunning   RobotMissionBatchStatus = "running"
	RobotMissionBatchCompleted RobotMissionBatchStatus = "completed"
	RobotMissionBatchCancelled RobotMissionBatchStatus = "cancelled"
)

func (s RobotMissionBatchStatus) CanMoveTo(next RobotMissionBatchStatus) bool {
	switch s {
	case RobotMissionBatchQueued:
		return next == RobotMissionBatchRunning || next == RobotMissionBatchCancelled
	case RobotMissionBatchRunning:
		return next == RobotMissionBatchCompleted || next == RobotMissionBatchCancelled
	default:
		return false
	}
}

type ObservationStatus string

const (
	ObservationPending  ObservationStatus = "pending"
	ObservationVerified ObservationStatus = "verified"
	ObservationRejected ObservationStatus = "rejected"
)

func (r ObservationStatus) Outcome(riskScore, alertThreshold float64) ObservationStatus {
	if riskScore > alertThreshold {
		return ObservationRejected
	}
	return ObservationVerified
}
