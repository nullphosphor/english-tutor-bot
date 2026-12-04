package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

func TestLessonReminderMessages(t *testing.T) {
	location := time.FixedZone("test", 2*60*60)
	reminder := domain.LessonReminder{
		StudentName: "Alex",
		DateTime:    time.Date(2027, time.March, 4, 12, 30, 0, 0, time.UTC),
		Platform:    "Zoom",
		URL:         "https://zoom.us/j/123",
		Type:        domain.LessonReminder24Hours,
	}

	studentMessage, tutorMessage := lessonReminderMessages(reminder, location)
	for _, want := range []string{"about 24 hours", "04-03-2027 14:30", "Zoom", reminder.URL} {
		if !strings.Contains(studentMessage, want) {
			t.Errorf("student message = %q, want it to contain %q", studentMessage, want)
		}
	}
	for _, want := range []string{"Alex", "about 24 hours", "04-03-2027 14:30", reminder.URL} {
		if !strings.Contains(tutorMessage, want) {
			t.Errorf("tutor message = %q, want it to contain %q", tutorMessage, want)
		}
	}

	reminder.Type = domain.LessonReminder1Hour
	studentMessage, _ = lessonReminderMessages(reminder, location)
	if !strings.Contains(studentMessage, "about 1 hour") {
		t.Fatalf("one-hour reminder = %q", studentMessage)
	}
}
