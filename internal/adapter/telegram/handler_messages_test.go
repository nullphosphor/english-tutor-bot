package telegram

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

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

func TestHomeworkMessagesArePaginatedBeforeTelegramLimit(t *testing.T) {
	cfg := testTelegramConfig()
	homeworks := make([]domain.Homework, 10)
	for i := range homeworks {
		homeworks[i] = domain.Homework{
			ID:          int64(i + 1),
			StudentID:   42,
			Version:     1,
			Title:       "Assignment " + string(rune('A'+i)),
			Description: strings.Repeat("x", 3500),
			Status:      domain.HomeworkStatusPending,
		}
	}

	pages := splitHomeworkPages(cfg, homeworks)
	if len(pages) != len(homeworks) {
		t.Fatalf("splitHomeworkPages() returned %d pages, want %d", len(pages), len(homeworks))
	}

	for page, homework := range homeworks {
		studentMessage, studentMenu := buildStudentHomeworkMessageAtPage(
			cfg, homeworks, page, "Back", "main_menu",
		)
		if got := utf8.RuneCountInString(studentMessage); got > 4096 {
			t.Errorf("student page %d has %d runes, Telegram limit is 4096", page, got)
		}
		if !strings.Contains(studentMessage, homework.Title) {
			t.Errorf("student page %d does not contain %q", page, homework.Title)
		}
		if studentMenu == nil {
			t.Errorf("student page %d returned a nil menu", page)
		}

		adminMessage, adminMenu := buildAdminStudentHomeworkMessageAtPage(cfg, homeworks, page)
		if got := utf8.RuneCountInString(adminMessage); got > 4096 {
			t.Errorf("admin page %d has %d runes, Telegram limit is 4096", page, got)
		}
		if !strings.Contains(adminMessage, homework.Title) {
			t.Errorf("admin page %d does not contain %q", page, homework.Title)
		}
		if adminMenu == nil {
			t.Errorf("admin page %d returned a nil menu", page)
		}
	}
}

func TestHomeworkPageOutOfRangeFallsBackToFirstPage(t *testing.T) {
	cfg := testTelegramConfig()
	homeworks := []domain.Homework{
		{ID: 1, StudentID: 42, Title: "First", Description: "First assignment"},
		{ID: 2, StudentID: 42, Title: "Second", Description: "Second assignment"},
	}

	first, _ := buildStudentHomeworkMessageAtPage(cfg, homeworks, 0, "Back", "main_menu")
	outOfRange, _ := buildStudentHomeworkMessageAtPage(cfg, homeworks, 99, "Back", "main_menu")
	if outOfRange != first {
		t.Fatalf("out-of-range page should fall back to first page")
	}
}

func TestStudentListsArePaginated(t *testing.T) {
	students := make([]domain.Student, 10)
	for i := range students {
		students[i] = domain.Student{
			ID:         int64(i + 1),
			TelegramID: int64(2000 + i),
			Name:       "Student " + string(rune('A'+i)),
			IsActive:   i < 8,
		}
	}

	activeMessage, activeMenu := buildStudentListMessageAtPage(
		students[:8], 0, "Active students", "Deactivate",
		"student_deactivate", "students_active_page",
	)
	if !strings.Contains(activeMessage, "Student name: Student H") || strings.Contains(activeMessage, "Student name: Student I") {
		t.Fatalf("active list page has unexpected content: %q", activeMessage)
	}
	if activeMenu == nil {
		t.Fatal("active list returned a nil menu")
	}

	inactiveMessage, inactiveMenu := buildStudentListMessageAtPage(
		students[8:], 0, "Inactive students", "Activate",
		"student_activate", "students_inactive_page",
	)
	if !strings.Contains(inactiveMessage, "Student name: Student I") || !strings.Contains(inactiveMessage, "Student name: Student J") {
		t.Fatalf("inactive list page has unexpected content: %q", inactiveMessage)
	}
	if inactiveMenu == nil {
		t.Fatal("inactive list returned a nil menu")
	}

	homeworkMessage, homeworkMenu := buildStudentsHomeworkMessageAtPage(students, 1)
	if !strings.Contains(homeworkMessage, "Student name: Student I") || !strings.Contains(homeworkMessage, "Student name: Student J") {
		t.Fatalf("student homework selection page has unexpected content: %q", homeworkMessage)
	}
	if strings.Contains(homeworkMessage, "Student name: Student A") || homeworkMenu == nil {
		t.Fatalf("student homework page should only contain second page: %q", homeworkMessage)
	}
}

func TestStudentNameButtonLabelIsBounded(t *testing.T) {
	got := studentButtonLabel(strings.Repeat("я", 100))
	if utf8.RuneCountInString(got) > 32 {
		t.Fatalf("student button label has %d runes, want at most 32", utf8.RuneCountInString(got))
	}
}

func TestLessonSchedulePagesStayWithinTelegramLimit(t *testing.T) {
	lessons := make([]domain.Lesson, 8)
	for i := range lessons {
		lessons[i] = domain.Lesson{
			ID:        int64(i + 1),
			StudentID: int64(100 + i),
			DateTime:  time.Date(2027, time.June, 1, 10+i, 0, 0, 0, time.UTC),
			Platform:  "Zoom",
			URL:       "https://zoom.us/" + strings.Repeat("x", 1800),
			Status:    domain.LessonStatusScheduled,
		}
	}

	pages := splitLessonPages(lessons, testTelegramConfig())
	if len(pages) < 2 {
		t.Fatalf("splitLessonPages() returned %d pages, want multiple", len(pages))
	}
	for page := range pages {
		message, menu := buildLessonsMessageAtPage(
			lessons, testTelegramConfig(), page,
			"Upcoming lessons:", "No lessons", "week_lessons_page",
		)
		if got := utf8.RuneCountInString(message); got > 4096 {
			t.Errorf("lesson page %d has %d runes, Telegram limit is 4096", page, got)
		}
		if menu == nil {
			t.Errorf("lesson page %d returned a nil menu", page)
		}
	}
}

func TestStudentUpcomingLessonPagesStayWithinTelegramLimit(t *testing.T) {
	lessons := make([]domain.Lesson, 8)
	for i := range lessons {
		lessons[i] = domain.Lesson{
			ID:        int64(i + 1),
			StudentID: 42,
			DateTime:  time.Date(2027, time.June, 1, 10+i, 0, 0, 0, time.UTC),
			Platform:  "Zoom",
			URL:       "https://zoom.us/" + strings.Repeat("x", 1800),
			Status:    domain.LessonStatusScheduled,
		}
	}

	message, menu := buildStudentLessonsMessageAtPage(12, lessons, testTelegramConfig(), 1)
	if got := utf8.RuneCountInString(message); got > 4096 {
		t.Fatalf("student lesson page has %d runes, Telegram limit is 4096", got)
	}
	if !strings.Contains(message, "page 2/") || !strings.Contains(message, "https://zoom.us/") {
		t.Fatalf("unexpected student lesson page: %q", message)
	}
	if menu == nil {
		t.Fatal("student lesson page returned a nil menu")
	}
}

func TestBuildStudentProgressMessage(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	due := now.Add(-time.Hour)
	homeworks := []domain.Homework{
		{Status: domain.HomeworkStatusPending, DueAt: &due},
		{Status: domain.HomeworkStatusPending},
		{Status: domain.HomeworkStatusSubmitted},
		{Status: domain.HomeworkStatusReviewed},
	}
	message := buildStudentProgressMessage(12, homeworks, now)
	for _, want := range []string{
		"Lessons in your record: 12",
		"Homework assignments: 4",
		"Waiting to be completed: 2",
		"Submitted for review: 1",
		"Reviewed by tutor: 1",
		"Overdue: 1",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("progress message = %q, want it to contain %q", message, want)
		}
	}
}

func TestBuildTutorStatsMessage(t *testing.T) {
	message := buildTutorStatsMessage(tutorStats{
		ActiveStudents: 4, InactiveStudents: 2, PendingInvites: 1,
		UpcomingLessons: 3, PendingHomework: 5, SubmittedHomework: 2,
		ReviewedHomework: 7, OverdueHomework: 1,
	})
	for _, want := range []string{
		"Active: 4", "Inactive: 2", "Pending registrations: 1",
		"Scheduled in the next 7 days: 3", "Pending: 5",
		"Submitted for review: 2", "Reviewed: 7", "Overdue: 1",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("tutor stats message = %q, want it to contain %q", message, want)
		}
	}
}

func TestBuildHomeworkSubmissionMessage(t *testing.T) {
	homework := domain.Homework{
		ID: 77, StudentID: 42, Title: "Unit 5",
		SubmissionText: "I went to school yesterday.",
	}
	message, menu := buildHomeworkSubmissionMessage(homework)
	for _, want := range []string{"Student's answer", "Unit 5", homework.SubmissionText} {
		if !strings.Contains(message, want) {
			t.Errorf("answer message = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("answer message menu is nil")
	}

	homework.SubmissionText = ""
	message, _ = buildHomeworkSubmissionMessage(homework)
	if !strings.Contains(message, "No written answer was provided") {
		t.Errorf("empty answer message = %q", message)
	}
}


func TestBuildHomeworkFeedbackMessage(t *testing.T) {
	homework := domain.Homework{
		ID: 19,
		Title: "Unit 7",
		ReviewFeedback: "Good answer. Pay attention to irregular verbs.",
	}
	message, menu := buildHomeworkFeedbackMessage(homework)
	for _, want := range []string{"Tutor feedback for: Unit 7", homework.ReviewFeedback} {
		if !strings.Contains(message, want) {
			t.Errorf("feedback message = %q, want it to contain %q", message, want)
		}
	}
	if menu == nil {
		t.Fatal("feedback message menu is nil")
	}
}


func TestStudentHomeworkListAddsFeedbackButtonForReviewedHomework(t *testing.T) {
	homework := []domain.Homework{{
		ID: 88,
		Version: 4,
		Title: "Unit 8",
		Description: "Complete the exercises",
		Status: domain.HomeworkStatusReviewed,
		ReviewFeedback: "Good work.",
	}}
	_, menu := buildStudentHomeworkMessage(testTelegramConfig(), homework, "Back", "main_menu")
	encoded, err := json.Marshal(menu)
	if err != nil {
		t.Fatalf("marshal homework menu: %v", err)
	}
	if !strings.Contains(string(encoded), "homework_view_feedback") {
		t.Fatalf("reviewed homework menu does not include feedback button: %s", encoded)
	}
}
