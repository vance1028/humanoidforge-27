package domain

type Permission string

const (
	PermissionMissionWrite      Permission = "mission:write"
	PermissionRobotTaskComplete Permission = "robot_task:complete"
	PermissionObservationRecord Permission = "telemetry:record"
	PermissionObservationReview Permission = "telemetry:review"
	PermissionInterventionClose Permission = "safety_alert:close"
)

func (o StaffMember) Permissions() []Permission {
	switch o.Role {
	case RoleRobotOperator:
		return []Permission{PermissionRobotTaskComplete}
	case RoleTelemetryOperator:
		return []Permission{PermissionObservationRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionObservationReview}
	case RoleSafetySupervisor:
		return []Permission{PermissionMissionWrite, PermissionRobotTaskComplete, PermissionObservationRecord, PermissionObservationReview, PermissionInterventionClose}
	default:
		return nil
	}
}

func (o StaffMember) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
