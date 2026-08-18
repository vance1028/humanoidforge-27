package domain

func StatusCounts(robot_tasks []RobotTask) map[RobotTaskStatus]int {
	counts := make(map[RobotTaskStatus]int)
	for _, task := range robot_tasks {
		counts[task.Status]++
	}
	return counts
}
