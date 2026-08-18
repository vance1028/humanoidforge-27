package domain

import (
	"fmt"
	"strings"
)

type StaffMemberRole string

const (
	RoleRobotOperator     StaffMemberRole = "robot_operator"
	RoleTelemetryOperator StaffMemberRole = "telemetry_operator"
	RoleQualityReviewer   StaffMemberRole = "quality_reviewer"
	RoleSafetySupervisor  StaffMemberRole = "safety_supervisor"
)

type StaffMember struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Role StaffMemberRole `json:"role"`
}

func (o StaffMember) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("operator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleRobotOperator, RoleTelemetryOperator, RoleQualityReviewer, RoleSafetySupervisor:
		return nil
	default:
		return fmt.Errorf("unknown operator role: %w", ErrConflict)
	}
}

func (o StaffMember) CanRecordObservation() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleTelemetryOperator, RoleSafetySupervisor:
		return true
	default:
		return false
	}
}

func (o StaffMember) Can(action string) bool {
	switch action {
	case "complete", "device_transfer":
		return o.Role == RoleRobotOperator || o.Role == RoleSafetySupervisor
	case "record_telemetry":
		return o.Role == RoleTelemetryOperator || o.Role == RoleSafetySupervisor
	case "review_telemetry":
		return o.Role == RoleQualityReviewer || o.Role == RoleSafetySupervisor
	case "close_mission", "archive":
		return o.Role == RoleSafetySupervisor
	default:
		return false
	}
}
