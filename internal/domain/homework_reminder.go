package domain

import "time"

type HomeworkReminderRecipient string

const (
	HomeworkReminderStudent HomeworkReminderRecipient = "student"
	HomeworkReminderTutor   HomeworkReminderRecipient = "tutor"
)

type HomeworkReminderType string

const (
	HomeworkReminder24Hours HomeworkReminderType = "24h"
	HomeworkReminder1Hour   HomeworkReminderType = "1h"
)

type HomeworkReminder struct {
	HomeworkID        int64
	StudentID         int64
	StudentTelegramID int64
	StudentName       string
	Title             string
	DueAt             time.Time
	Type              HomeworkReminderType
	StudentSent       bool
	TutorSent         bool
}
