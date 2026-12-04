package domain

// HomeworkStats contains aggregate homework counters for the tutor dashboard.
type HomeworkStats struct {
	Pending   int64
	Submitted int64
	Reviewed  int64
	Overdue   int64
}
