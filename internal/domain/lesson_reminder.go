package domain

import "time"

type LessonReminderType string

const (
	LessonReminder24Hours LessonReminderType = "24h"
	LessonReminder1Hour  LessonReminderType = "1h"
)

type LessonReminder struct {
	LessonID           int64
	StudentID          int64
	StudentTelegramID  int64
	StudentName        string
	DateTime           time.Time
	Platform           string
	URL                string
	Type               LessonReminderType
}
