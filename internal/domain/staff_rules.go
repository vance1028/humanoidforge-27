package domain

import "fmt"

func CanAssign(operator StaffMember, assignment Assignment) error {
	if err := operator.Validate(); err != nil {
		return err
	}
	if assignment.StaffMemberID != operator.ID {
		return fmt.Errorf("assignment operator mismatch: %w", ErrConflict)
	}
	if operator.Role != RoleRobotOperator && operator.Role != RoleSafetySupervisor {
		return fmt.Errorf("operator cannot receive a robot robot assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(operator StaffMember, telemetry ObservationStatus) error {
	if !operator.Has(PermissionObservationReview) {
		return fmt.Errorf("operator cannot review telemetry_events: %w", ErrConflict)
	}
	if telemetry != ObservationPending {
		return fmt.Errorf("telemetry is already reviewed: %w", ErrConflict)
	}
	return nil
}
