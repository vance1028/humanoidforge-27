package domain

import "strings"

type RobotTaskFilter struct {
	MissionID string
	Status    RobotTaskStatus
	Search    string
}

func (f RobotTaskFilter) Normalize() RobotTaskFilter {
	f.MissionID = strings.TrimSpace(f.MissionID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f RobotTaskFilter) Matches(s RobotTask) bool {
	f = f.Normalize()
	if f.MissionID != "" && s.MissionID != f.MissionID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}
