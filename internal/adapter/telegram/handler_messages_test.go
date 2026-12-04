package telegram

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

func testTelegramConfig() config.Config {
	return config.Config{TimeZone: time.UTC}
}

func TestBuildLessonsMessageEmpty(t *testing.T) {
	message, menu := buildLessonsMessage(nil, testTelegramConfig())

	const want = "Enjoy your day off! :) You don't have any lessons today"
	if message != want {
		t.Fatalf("buildLessonsMessage() = %q, want %q", message, want)
	}
	if menu == nil {
		t.Fatal("buildLessonsMessage() returned a nil menu")
	}
}

func TestBuildLessonsMessageIncludesLessonDetailsAndDuration(t *testing.T) {
	startedAt := time.Date(2027, time.January, 10, 10, 0, 0, 0, time.UTC)
	finishedAt := startedAt.Add(45 * time.Minute)
	lesson := domain.Lesson{
		ID:         17,
		StudentID:  42,
		DateTime:   time.Date(2027, time.January, 10, 10, 0, 0, 0, time.UTC),
		StartedAt:  &startedAt,
		FinishedAt: &finishedAt,
		Platform:   "Zoom",
		URL:        "https://zoom.us/j/test",
		Status:     domain.LessonStatusCompleted,
	}

	message, menu := buildLessonsMessage([]domain.Lesson{lesson}, testTelegramConfig())

	for _, want := range []string{
		"Student ID: 42",
		"Date: 10-01-2027 10:00",
		"Duration: 45m0s",
		"Platform: Zoom",
		"URL: https://zoom.us/j/test",
		"Status: completed",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("buildLessonsMessage() = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildLessonsMessage() returned a nil menu")
	}
}

func TestBuildStudentsMessages(t *testing.T) {
	active := []domain.Student{
		{ID: 1, TelegramID: 10001, Name: "Alice", IsActive: true},
	}
	message, menu := buildStudentsMessage(active)
	for _, want := range []string{"Here are your active students", "Student ID: 1", "Telegram ID: 10001", "Student name: Alice", "Active: true"} {
		if !strings.Contains(message, want) {
			t.Errorf("buildStudentsMessage() = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildStudentsMessage() returned a nil menu")
	}

	inactive := []domain.Student{
		{ID: 2, TelegramID: 10002, Name: "Bob", IsActive: false},
	}
	message, menu = buildStudentsActivateMessage(inactive)
	for _, want := range []string{"Here are your inactive students", "Student ID: 2", "Telegram ID: 10002", "Student name: Bob", "Active: false"} {
		if !strings.Contains(message, want) {
			t.Errorf("buildStudentsActivateMessage() = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildStudentsActivateMessage() returned a nil menu")
	}
}

func TestBuildStudentLessonsMessageEmptyAndPopulated(t *testing.T) {
	cfg := testTelegramConfig()

	message, menu := buildStudentLessonsMessage(0, nil, cfg)
	for _, want := range []string{"My lessons", "Total lessons: 0", "Upcoming lessons", "You don't have any upcoming lessons"} {
		if !strings.Contains(message, want) {
			t.Errorf("buildStudentLessonsMessage(empty) = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildStudentLessonsMessage() returned a nil menu")
	}

	lesson := domain.Lesson{
		DateTime: time.Date(2027, time.February, 5, 14, 30, 0, 0, time.UTC),
		Platform: "Google Meet",
		URL:      "https://meet.google.com/test-room",
	}
	message, _ = buildStudentLessonsMessage(3, []domain.Lesson{lesson}, cfg)
	for _, want := range []string{"Total lessons: 3", "Date: 05-02-2027 14:30", "Platform: Google Meet", "URL: https://meet.google.com/test-room"} {
		if !strings.Contains(message, want) {
			t.Errorf("buildStudentLessonsMessage(populated) = %q, want it to contain %q", message, want)
		}
	}
}

func TestBuildStudentHomeworkMessage(t *testing.T) {
	cfg := testTelegramConfig()

	message, menu := buildStudentHomeworkMessage(cfg, nil, "Back", "main_menu")
	if message != "You don't have any homework yet." {
		t.Fatalf("buildStudentHomeworkMessage(empty) = %q, unexpected message", message)
	}
	if menu == nil {
		t.Fatal("buildStudentHomeworkMessage() returned a nil menu")
	}

	dueAt := time.Date(2027, time.March, 1, 16, 0, 0, 0, time.UTC)
	submittedAt := time.Date(2027, time.March, 2, 10, 0, 0, 0, time.UTC)
	reviewedAt := time.Date(2027, time.March, 3, 11, 0, 0, 0, time.UTC)
	homeworks := []domain.Homework{
		{ID: 1, Version: 1, Status: domain.HomeworkStatusPending, Title: "Unit 1", Description: "Complete the first unit", DueAt: &dueAt},
		{ID: 2, Version: 2, Status: domain.HomeworkStatusSubmitted, SubmittedAt: &submittedAt, Title: "Unit 2", Description: "Complete the second unit"},
		{ID: 3, Version: 3, Status: domain.HomeworkStatusReviewed, SubmittedAt: &submittedAt, ReviewedAt: &reviewedAt, Title: "Unit 3", Description: "Complete the third unit"},
	}
	message, menu = buildStudentHomeworkMessage(cfg, homeworks, "Back", "main_menu")
	for _, want := range []string{
		"Here are your homework assignments",
		"Title: Unit 1",
		"Description: Complete the first unit",
		"Deadline: 01-03-2027 16:00",
		"Title: Unit 2",
		"Deadline: Not specified",
		"Status: Submitted — awaiting tutor review",
		"Submitted: 02-03-2027 10:00",
		"Title: Unit 3",
		"Status: Reviewed by tutor",
		"Reviewed: 03-03-2027 11:00",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("buildStudentHomeworkMessage() = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildStudentHomeworkMessage() returned a nil menu")
	}
}

func TestBuildAdminStudentHomeworkMessage(t *testing.T) {
	cfg := testTelegramConfig()

	message, menu := buildAdminStudentHomeworkMessage(cfg, nil)
	if message != "This student doesn't have any homework yet." {
		t.Fatalf("buildAdminStudentHomeworkMessage(empty) = %q, unexpected message", message)
	}
	if menu == nil {
		t.Fatal("buildAdminStudentHomeworkMessage(empty) returned a nil menu")
	}

	submittedAt := time.Date(2027, time.March, 1, 16, 0, 0, 0, time.UTC)
	message, menu = buildAdminStudentHomeworkMessage(cfg, []domain.Homework{
		{
			ID:          7,
			StudentID:   42,
			Version:     3,
			Status:      domain.HomeworkStatusSubmitted,
			SubmittedAt: &submittedAt,
			Title:       "Unit 3",
			Description: "Complete the third unit",
		},
	})
	for _, want := range []string{
		"Here are your homework assignments",
		"Title: Unit 3",
		"Status: Submitted — awaiting tutor review",
		"Submitted: 01-03-2027 16:00",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("buildAdminStudentHomeworkMessage() = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildAdminStudentHomeworkMessage() returned a nil menu")
	}
}

func TestBuildAdminHomeworkEditMenu(t *testing.T) {
	dueAt := time.Date(2027, time.April, 2, 9, 15, 0, 0, time.UTC)
	state := HomeworkCreationState{
		StudentID:   42,
		Title:       "Unit 4",
		Description: "Complete the fourth unit",
		DueAt:       &dueAt,
		IsEditing:   true,
	}

	message, menu := buildAdminHomeworkEditMenu(testTelegramConfig(), state)
	for _, want := range []string{
		"Edit homework",
		"Title: Unit 4",
		"Description: Complete the fourth unit",
		"Deadline: 02-04-2027 09:15",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("buildAdminHomeworkEditMenu() = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("buildAdminHomeworkEditMenu() returned a nil menu")
	}
}


func TestHomeworkViewsPaginateLongListsWithinTelegramLimit(t *testing.T) {
	cfg := testTelegramConfig()
	description := strings.Repeat("A", 3500)
	homeworks := []domain.Homework{
		{ID: 1, StudentID: 42, Version: 1, Title: "Unit 1", Description: description, Status: domain.HomeworkStatusPending},
		{ID: 2, StudentID: 42, Version: 1, Title: "Unit 2", Description: description, Status: domain.HomeworkStatusPending},
		{ID: 3, StudentID: 42, Version: 1, Title: "Unit 3", Description: description, Status: domain.HomeworkStatusPending},
	}

	studentMessage, studentMenu := buildStudentHomeworkPage(cfg, homeworks, 1, "Back", "main_menu")
	if !strings.Contains(studentMessage, "page 1 of 3") || !strings.Contains(studentMessage, "Title: Unit 1") {
		t.Fatalf("student page 1 = %q, want first assignment and page 1 of 3", studentMessage[:min(len(studentMessage), 120)])
	}
	if strings.Contains(studentMessage, "Title: Unit 2") {
		t.Error("student page 1 unexpectedly contains the second assignment")
	}
	if got := telegramTextLength(studentMessage); got > 4096 {
		t.Errorf("student page length = %d, want <= 4096 UTF-16 units", got)
	}
	studentMarkup, err := json.Marshal(studentMenu)
	if err != nil {
		t.Fatalf("marshal student keyboard: %v", err)
	}
	if !strings.Contains(string(studentMarkup), "homework_page|2") {
		t.Errorf("student keyboard = %s, want next-page callback", studentMarkup)
	}
	if !strings.Contains(string(studentMarkup), "homework_submit|1|1") {
		t.Errorf("student keyboard = %s, want assignment submission callback", studentMarkup)
	}

	adminMessage, adminMenu := buildAdminStudentHomeworkPage(cfg, homeworks, 2)
	if !strings.Contains(adminMessage, "page 2 of 3") || !strings.Contains(adminMessage, "Title: Unit 2") {
		t.Fatalf("admin page 2 = %q, want second assignment and page 2 of 3", adminMessage[:min(len(adminMessage), 120)])
	}
	if got := telegramTextLength(adminMessage); got > 4096 {
		t.Errorf("admin page length = %d, want <= 4096 UTF-16 units", got)
	}
	adminMarkup, err := json.Marshal(adminMenu)
	if err != nil {
		t.Fatalf("marshal admin keyboard: %v", err)
	}
	if !strings.Contains(string(adminMarkup), "admin_homework_page|42|1") ||
		!strings.Contains(string(adminMarkup), "admin_homework_page|42|3") {
		t.Errorf("admin keyboard = %s, want previous and next page callbacks", adminMarkup)
	}
	if !strings.Contains(string(adminMarkup), "homework_edit|2|42|1") {
		t.Errorf("admin keyboard = %s, want homework edit callback", adminMarkup)
	}
}

func TestHomeworkViewClampsOutOfRangePage(t *testing.T) {
	homeworks := []domain.Homework{{
		ID: 7, StudentID: 42, Version: 1, Title: "Unit 7",
		Description: "Complete the seventh unit", Status: domain.HomeworkStatusPending,
	}}
	message, _ := buildStudentHomeworkPage(testTelegramConfig(), homeworks, 999, "Back", "main_menu")
	if strings.Contains(message, "page ") || !strings.Contains(message, "Title: Unit 7") {
		t.Errorf("out-of-range page should safely fall back to the available page: %q", message)
	}
}
