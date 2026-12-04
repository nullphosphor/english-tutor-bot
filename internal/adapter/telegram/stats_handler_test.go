package telegram

import (
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

func TestBuildTutorStatsMessageIncludesEveryMetric(t *testing.T) {
	message := buildTutorStatsMessage(tutorStats{
		ActiveStudents: 4,
		InactiveStudents: 2,
		PendingInvites: 1,
		UpcomingLessons: 7,
		PendingHomework: 5,
		SubmittedHomework: 3,
		ReviewedHomework: 12,
		OverdueHomework: 2,
	})
	for _, want := range []string{
		"Active: 4",
		"Inactive: 2",
		"Pending registrations: 1",
		"Scheduled in the next 7 days: 7",
		"Pending: 5",
		"Submitted for review: 3",
		"Reviewed: 12",
		"Overdue: 2",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("tutor stats = %q, want it to contain %q", message, want)
		}
	}
}

func TestBuildStudentProgressMessageCountsOverdueAndHomeworkStates(t *testing.T) {
	now := time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	homeworks := []domain.Homework{
		{Title: "Overdue", Status: domain.HomeworkStatusPending, DueAt: &past},
		{Title: "Upcoming", Status: domain.HomeworkStatusPending, DueAt: &future},
		{Title: "No deadline", Status: domain.HomeworkStatusPending},
		{Title: "Submitted", Status: domain.HomeworkStatusSubmitted, DueAt: &past},
		{Title: "Reviewed", Status: domain.HomeworkStatusReviewed, DueAt: &past},
	}

	message := buildStudentProgressMessage(9, homeworks, now)
	for _, want := range []string{
		"Lessons in your record: 9",
		"Homework assignments: 5",
		"Waiting to be completed: 3",
		"Submitted for review: 1",
		"Reviewed by tutor: 1",
		"Overdue: 1",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("student progress = %q, want it to contain %q", message, want)
		}
	}
}
