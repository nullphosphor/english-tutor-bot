package domain

import "time"

type HomeworkReminder struct {
	HomeworkID        int64
	StudentID         int64
	StudentTelegramID int64
	StudentName       string
	Title             string
	DueAt             time.Time
	Type              LessonReminderType
	StudentSent       bool
}
