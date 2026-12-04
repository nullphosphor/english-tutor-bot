package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func newCallbackUpdate(
	telegramID int64,
	firstName string,
	data string,
) tele.Update {
	return tele.Update{
		Callback: &tele.Callback{
			ID: "test-callback-id",
			Sender: &tele.User{
				ID:        telegramID,
				FirstName: firstName,
			},
			Message: &tele.Message{
				ID: 1,
				Chat: &tele.Chat{
					ID: telegramID,
				},
			},
			Data: "\f" + data,
		},
	}
}

func registerCallbackHandlerForTest(
	bot *Bot,
	studentService *service.StudentService,
	adminID int64,
) {
	bot.CallbackHandler(
		context.Background(),
		nil, // lessonCreationManager
		nil, // lessonService
		studentService,
		nil, // studentInviteService
		nil, // inviteManager
		nil, // homeworkCreationManager
		nil, // homeworkService
		config.Config{},
		adminID,
	)
}

func registerCallbackHandlerWithHomeworkForTest(
	bot *Bot,
	studentService *service.StudentService,
	homeworkService *service.HomeworkService,
	adminID int64,
) {
	bot.CallbackHandler(
		context.Background(),
		nil, // lessonCreationManager
		nil, // lessonService
		studentService,
		nil, // studentInviteService
		nil, // inviteManager
		nil, // homeworkCreationManager
		homeworkService,
		config.Config{},
		adminID,
	)
}

func TestCallbackHandlerAdminMainMenu(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	registerCallbackHandlerForTest(bot, nil, adminID)

	update := newCallbackUpdate(
		adminID,
		"Teacher",
		"main_menu",
	)

	err := bot.Trigger(
		tele.OnCallback,
		tele.NewContext(bot.Bot, update),
	)
	if err != nil {
		t.Fatalf("trigger admin callback: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	if got[0].method != "answerCallbackQuery" {
		t.Errorf(
			"first API method = %q, want answerCallbackQuery",
			got[0].method,
		)
	}

	if got[1].method != "editMessageText" {
		t.Errorf(
			"second API method = %q, want editMessageText",
			got[1].method,
		)
	}

	want := "Welcome, Teacher! Choose an action."

	if message := sentText(t, got[1]); message != want {
		t.Errorf("message = %q, want %q", message, want)
	}

	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("admin menu does not contain inline keyboard")
	}
}

func TestCallbackHandlerActiveStudentMainMenu(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 200

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			student: domain.Student{
				ID:         5,
				TelegramID: studentTelegramID,
				Name:       "Alice",
				IsActive:   true,
			},
		},
	)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(studentTelegramID, "Alice", "main_menu")

	err := bot.Trigger(
		tele.OnCallback,
		tele.NewContext(bot.Bot, update),
	)
	if err != nil {
		t.Fatalf("trigger student callback: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	if got[0].method != "answerCallbackQuery" {
		t.Errorf("first method = %q", got[0].method)
	}

	if got[1].method != "editMessageText" {
		t.Errorf("second method = %q", got[1].method)
	}

	const want = "Hello, Alice. Choose an action"

	if message := sentText(t, got[1]); message != want {
		t.Errorf("message = %q, want %q", message, want)
	}

	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("student menu does not contain inline keyboard")
	}
}

func TestCallbackHandlerUnknownStudentDenied(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 202

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			err: domain.ErrNotFound,
		},
	)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(studentTelegramID, "Unknown", "main_menu")

	err := bot.Trigger(
		tele.OnCallback,
		tele.NewContext(bot.Bot, update),
	)
	if err != nil {
		t.Fatalf("trigger unknown student callback: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	if message := sentText(t, got[1]); !strings.Contains(message, "you are not registered") {
		t.Errorf("message = %q, want registration instructions", message)
	}
}

func TestCallbackHandlerStudentCannotAccessAdminActions(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 203

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			student: domain.Student{
				ID:         7,
				TelegramID: studentTelegramID,
				Name:       "Alice",
				IsActive:   true,
			},
		},
	)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(studentTelegramID, "Alice", "students_list")

	err := bot.Trigger(
		tele.OnCallback,
		tele.NewContext(bot.Bot, update),
	)
	if err != nil {
		t.Fatalf("trigger unauthorized callback: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	const want = "Unknown operation"

	if message := sentText(t, got[1]); message != want {
		t.Errorf("message = %q, want %q", message, want)
	}
}

func TestCallbackHandlerReturnsStudentServiceError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 204

	repositoryErr := errors.New("database connection failed")

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			err: repositoryErr,
		},
	)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(studentTelegramID, "Alice", "main_menu")

	err := bot.Trigger(
		tele.OnCallback,
		tele.NewContext(bot.Bot, update),
	)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	got := calls()

	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}

	if got[0].method != "answerCallbackQuery" {
		t.Errorf("method = %q, want answerCallbackQuery", got[0].method)
	}
}

func TestCallbackHandlerInvalidStudentID(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	registerCallbackHandlerForTest(bot, nil, adminID)

	update := newCallbackUpdate(
		adminID,
		"Teacher",
		"student_deactivate|invalid-id",
	)

	err := bot.Trigger(
		tele.OnCallback,
		tele.NewContext(bot.Bot, update),
	)
	if err != nil {
		t.Fatalf("trigger callback: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	const want = "Invalid student ID. Please enter a valid numeric ID."

	if message := sentText(t, got[1]); message != want {
		t.Errorf("message = %q, want %q", message, want)
	}
}

func TestCallbackHandlerInactiveStudentDenied(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const studentTelegramID int64 = 201

	student := domain.Student{
		ID:         6,
		TelegramID: studentTelegramID,
		Name:       "Bob",
		IsActive:   false,
	}

	studentService := service.NewStudentService(
		startStudentRepositoryStub{student: student},
	)

	registerCallbackHandlerForTest(bot, studentService, 100)

	update := newCallbackUpdate(studentTelegramID, "Bob", "main_menu")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}

	const want = "Your account is inactive. Please contact the admin for assistance."

	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message:\n got: %q\nwant: %q", message, want)
	}
}

func TestCallbackHandlerAdminEmptyStudentsList(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	studentService := service.NewStudentService(
		startStudentRepositoryStub{},
	)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "students_list")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	got := calls()

	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}

	if got[0].method != "answerCallbackQuery" {
		t.Errorf("first API method = %q, want answerCallbackQuery", got[0].method)
	}

	if got[1].method != "editMessageText" {
		t.Errorf("second API method = %q, want editMessageText", got[1].method)
	}

	const want = "You don't have any active students yet"

	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message:\n got: %q\nwant: %q", message, want)
	}
}

type callbackStudentRepositoryStub struct {
	startStudentRepositoryStub

	setStudentActiveCalls int
	gotActive             bool
	gotStudentID          int64
	setStudentActiveErr   error

	getStudentsCalls  int
	gotStudentsActive bool
	students          []domain.Student
	getStudentsErr    error
}

func (s *callbackStudentRepositoryStub) SetStudentActive(
	_ context.Context,
	active bool,
	studentID int64,
) (domain.Student, error) {
	s.setStudentActiveCalls++
	s.gotActive = active
	s.gotStudentID = studentID

	return domain.Student{
		ID:       studentID,
		IsActive: active,
	}, s.setStudentActiveErr
}

func (s *callbackStudentRepositoryStub) GetStudents(
	_ context.Context,
	active bool,
) ([]domain.Student, error) {
	s.getStudentsCalls++
	s.gotStudentsActive = active

	return s.students, s.getStudentsErr
}

func TestCallbackHandlerAdminDeactivatesStudent(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentID int64 = 42

	repo := &callbackStudentRepositoryStub{}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(
		adminID,
		"Teacher",
		"student_deactivate|42",
	)

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.setStudentActiveCalls != 1 {
		t.Fatalf(
			"SetStudentActive calls = %d, want 1",
			repo.setStudentActiveCalls,
		)
	}

	if repo.gotActive {
		t.Error("student active = true, want false")
	}

	if repo.gotStudentID != studentID {
		t.Errorf(
			"student ID = %d, want %d",
			repo.gotStudentID,
			studentID,
		)
	}

	if repo.getStudentsCalls != 1 {
		t.Fatalf(
			"GetStudents calls = %d, want 1",
			repo.getStudentsCalls,
		)
	}

	if !repo.gotStudentsActive {
		t.Error("GetStudents active = false, want true")
	}

	got := calls()

	if len(got) != 3 {
		t.Fatalf("expected 3 API calls (callback answer, student notification, refreshed list), got %d", len(got))
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "deactivated") {
		t.Errorf("student notification = %q", message)
	}

	const want = "You don't have any active students yet"

	if message := sentText(t, got[2]); message != want {
		t.Errorf("unexpected message:\n got: %q\nwant: %q", message, want)
	}
}

func TestCallbackHandlerAdminActivatesStudent(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentID int64 = 42

	repo := &callbackStudentRepositoryStub{}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "student_activate|42")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.setStudentActiveCalls != 1 {
		t.Fatalf("SetStudentActive calls = %d, want 1", repo.setStudentActiveCalls)
	}
	if !repo.gotActive {
		t.Error("student active = false, want true")
	}
	if repo.gotStudentID != studentID {
		t.Errorf("student ID = %d, want %d", repo.gotStudentID, studentID)
	}
	if repo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", repo.getStudentsCalls)
	}
	if repo.gotStudentsActive {
		t.Error("GetStudents active = true, want false")
	}

	got := calls()
	if len(got) != 3 {
		t.Fatalf("expected 3 API calls (callback answer, student notification, refreshed list), got %d", len(got))
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "reactivated") {
		t.Errorf("student notification = %q", message)
	}

	const want = "You don't have any inactive students yet"
	if message := sentText(t, got[2]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

func TestCallbackHandlerAdminDeactivateMissingStudent(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repo := &callbackStudentRepositoryStub{
		setStudentActiveErr: domain.ErrNotFound,
	}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "student_deactivate|42")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.setStudentActiveCalls != 1 {
		t.Fatalf("SetStudentActive calls = %d, want 1", repo.setStudentActiveCalls)
	}
	if repo.getStudentsCalls != 0 {
		t.Errorf("GetStudents calls = %d, want 0 after update failure", repo.getStudentsCalls)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}

	const want = "Student not found"
	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

func TestCallbackHandlerAdminDeactivateRejectsNonPositiveStudentID(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repo := &callbackStudentRepositoryStub{}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "student_deactivate|0")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.setStudentActiveCalls != 0 {
		t.Errorf("SetStudentActive calls = %d, want 0 for invalid ID", repo.setStudentActiveCalls)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}

	const want = "student ID must be positive."
	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

func TestCallbackHandlerAdminEmptyInactiveStudentsList(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repo := &callbackStudentRepositoryStub{}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "inactive_students_list")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", repo.getStudentsCalls)
	}
	if repo.gotStudentsActive {
		t.Error("GetStudents active = true, want false")
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}

	const want = "You don't have any inactive students yet"
	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

func TestCallbackHandlerAdminStudentsListShowsStudents(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repo := &callbackStudentRepositoryStub{
		students: []domain.Student{
			{
				ID:         1,
				TelegramID: 10001,
				Name:       "Alice",
				IsActive:   true,
			},
			{
				ID:         2,
				TelegramID: 10002,
				Name:       "Bob",
				IsActive:   true,
			},
		},
	}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "students_list")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", repo.getStudentsCalls)
	}
	if !repo.gotStudentsActive {
		t.Error("GetStudents active = false, want true")
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}
	if got[1].method != "editMessageText" {
		t.Errorf("second API method = %q, want editMessageText", got[1].method)
	}

	message := sentText(t, got[1])
	for _, want := range []string{
		"Here are your active students",
		"Student ID: 1",
		"Telegram ID: 10001",
		"Student name: Alice",
		"Active: true",
		"Student ID: 2",
		"Telegram ID: 10002",
		"Student name: Bob",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("message = %q, want it to contain %q", message, want)
		}
	}

	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("active students response does not contain inline keyboard")
	}
}

func TestCallbackHandlerAdminStudentsListReturnsRepositoryError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repositoryErr := errors.New("database connection failed")
	repo := &callbackStudentRepositoryStub{
		getStudentsErr: repositoryErr,
	}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "students_list")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	if repo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", repo.getStudentsCalls)
	}
	if !repo.gotStudentsActive {
		t.Error("GetStudents active = false, want true")
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want only the callback answer", len(got))
	}
	if got[0].method != "answerCallbackQuery" {
		t.Errorf("API method = %q, want answerCallbackQuery", got[0].method)
	}
}

func TestCallbackHandlerAdminActivateMissingStudent(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repo := &callbackStudentRepositoryStub{
		setStudentActiveErr: domain.ErrNotFound,
	}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "student_activate|42")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if repo.setStudentActiveCalls != 1 {
		t.Fatalf("SetStudentActive calls = %d, want 1", repo.setStudentActiveCalls)
	}
	if !repo.gotActive {
		t.Error("SetStudentActive active = false, want true")
	}
	if repo.getStudentsCalls != 0 {
		t.Errorf("GetStudents calls = %d, want 0 after update failure", repo.getStudentsCalls)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("expected 2 API calls, got %d", len(got))
	}

	const want = "Student not found"
	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

func TestCallbackHandlerAdminDeactivateReturnsStudentsListError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repositoryErr := errors.New("database connection failed")
	repo := &callbackStudentRepositoryStub{
		getStudentsErr: repositoryErr,
	}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "student_deactivate|42")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	if repo.setStudentActiveCalls != 1 {
		t.Fatalf("SetStudentActive calls = %d, want 1", repo.setStudentActiveCalls)
	}
	if repo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", repo.getStudentsCalls)
	}
	if !repo.gotStudentsActive {
		t.Error("GetStudents active = false, want true")
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want callback answer and student notification", len(got))
	}
	if got[0].method != "answerCallbackQuery" {
		t.Errorf("API method = %q, want answerCallbackQuery", got[0].method)
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "deactivated by your tutor") {
		t.Errorf("student notification = %q", message)
	}
}

func TestCallbackHandlerAdminActivateRejectsInvalidStudentID(t *testing.T) {
	tests := []struct {
		name        string
		payload     string
		wantMessage string
	}{
		{
			name:        "non-numeric ID",
			payload:     "not-a-number",
			wantMessage: "Invalid student ID. Please enter a valid numeric ID.",
		},
		{
			name:        "zero ID",
			payload:     "0",
			wantMessage: "student ID must be positive.",
		},
		{
			name:        "negative ID",
			payload:     "-5",
			wantMessage: "student ID must be positive.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)

			const adminID int64 = 100

			repo := &callbackStudentRepositoryStub{}
			studentService := service.NewStudentService(repo)

			registerCallbackHandlerForTest(bot, studentService, adminID)

			update := newCallbackUpdate(
				adminID,
				"Teacher",
				"student_activate|"+tt.payload,
			)

			err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
			if err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}

			if repo.setStudentActiveCalls != 0 {
				t.Errorf(
					"SetStudentActive calls = %d, want 0 for invalid ID",
					repo.setStudentActiveCalls,
				)
			}

			got := calls()
			if len(got) != 2 {
				t.Fatalf("expected 2 API calls, got %d", len(got))
			}

			if message := sentText(t, got[1]); message != tt.wantMessage {
				t.Errorf(
					"unexpected message: got %q, want %q",
					message,
					tt.wantMessage,
				)
			}
		})
	}
}

func TestCallbackHandlerAdminInactiveStudentsListReturnsRepositoryError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repositoryErr := errors.New("database connection failed")
	repo := &callbackStudentRepositoryStub{
		getStudentsErr: repositoryErr,
	}
	studentService := service.NewStudentService(repo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "inactive_students_list")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	if repo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", repo.getStudentsCalls)
	}
	if repo.gotStudentsActive {
		t.Error("GetStudents active = true, want false")
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if got[0].method != "answerCallbackQuery" {
		t.Errorf("API method = %q, want answerCallbackQuery", got[0].method)
	}
}

func TestCallbackHandlerActiveStudentUnknownOperation(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 205

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			student: domain.Student{
				ID:         8,
				TelegramID: studentTelegramID,
				Name:       "Alice",
				IsActive:   true,
			},
		},
	)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(
		studentTelegramID,
		"Alice",
		"unknown_student_operation",
	)

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	const want = "Unknown operation"
	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

type callbackHomeworkRepositoryStub struct {
	homeworks              []domain.Homework
	getHomeworksCalls      int
	gotStudentID           int64
	getHomeworksErr        error
}

func (s *callbackHomeworkRepositoryStub) CreateHomework(
	_ context.Context,
	homework domain.Homework,
) (domain.Homework, error) {
	return homework, nil
}

func (s *callbackHomeworkRepositoryStub) GetHomeworkByID(
	_ context.Context,
	_ int64,
) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrNotFound
}

func (s *callbackHomeworkRepositoryStub) GetHomeworksByStudentID(
	_ context.Context,
	studentID int64,
) ([]domain.Homework, error) {
	s.getHomeworksCalls++
	s.gotStudentID = studentID
	return s.homeworks, s.getHomeworksErr
}

func (s *callbackHomeworkRepositoryStub) SubmitHomework(
	_ context.Context,
	_, _, _ int64,
) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *callbackHomeworkRepositoryStub) SubmitHomeworkWithText(
	_ context.Context,
	_, _, _ int64,
	_ string,
) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *callbackHomeworkRepositoryStub) ReviewHomework(
	_ context.Context,
	_, _ int64,
) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *callbackHomeworkRepositoryStub) UpdateHomework(
	_ context.Context,
	homework domain.Homework,
) (domain.Homework, error) {
	return homework, nil
}

func (s *callbackHomeworkRepositoryStub) DeleteHomework(
	_ context.Context,
	_ int64,
	_ int64,
) error {
	return nil
}

func TestCallbackHandlerAdminManageHomeworkShowsStudents(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	studentRepo := &callbackStudentRepositoryStub{
		students: []domain.Student{
			{
				ID:         11,
				TelegramID: 10011,
				Name:       "Alice",
				IsActive:   true,
			},
			{
				ID:         12,
				TelegramID: 10012,
				Name:       "Bob",
				IsActive:   true,
			},
		},
	}
	studentService := service.NewStudentService(studentRepo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "manage_homework")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if studentRepo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", studentRepo.getStudentsCalls)
	}
	if !studentRepo.gotStudentsActive {
		t.Error("GetStudents active = false, want true")
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	if got[1].method != "editMessageText" {
		t.Errorf("second API method = %q, want editMessageText", got[1].method)
	}

	message := sentText(t, got[1])
	for _, want := range []string{
		"Here are your students",
		"Student ID: 11",
		"Student name: Alice",
		"Student ID: 12",
		"Student name: Bob",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("message = %q, want it to contain %q", message, want)
		}
	}
	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("manage homework response does not contain inline keyboard")
	}
}

func TestCallbackHandlerAdminManageHomeworkReturnsRepositoryError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100

	repositoryErr := errors.New("database connection failed")
	studentRepo := &callbackStudentRepositoryStub{
		getStudentsErr: repositoryErr,
	}
	studentService := service.NewStudentService(studentRepo)

	registerCallbackHandlerForTest(bot, studentService, adminID)

	update := newCallbackUpdate(adminID, "Teacher", "manage_homework")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	if studentRepo.getStudentsCalls != 1 {
		t.Fatalf("GetStudents calls = %d, want 1", studentRepo.getStudentsCalls)
	}
	if !studentRepo.gotStudentsActive {
		t.Error("GetStudents active = false, want true")
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if got[0].method != "answerCallbackQuery" {
		t.Errorf("API method = %q, want answerCallbackQuery", got[0].method)
	}
}

func TestCallbackHandlerActiveStudentMyHomework(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 206
	const studentID int64 = 55

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			student: domain.Student{
				ID:         studentID,
				TelegramID: studentTelegramID,
				Name:       "Alice",
				IsActive:   true,
			},
		},
	)
	homeworkRepo := &callbackHomeworkRepositoryStub{
		homeworks: []domain.Homework{
			{
				ID:          91,
				StudentID:   studentID,
				Title:       "Fractions",
				Description: "Solve the exercises",
			},
		},
	}
	homeworkService := service.NewHomeworkService(homeworkRepo)

	registerCallbackHandlerWithHomeworkForTest(
		bot,
		studentService,
		homeworkService,
		adminID,
	)

	update := newCallbackUpdate(studentTelegramID, "Alice", "my_homework")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if homeworkRepo.getHomeworksCalls != 1 {
		t.Fatalf("GetHomeworksByStudentID calls = %d, want 1", homeworkRepo.getHomeworksCalls)
	}
	if homeworkRepo.gotStudentID != studentID {
		t.Errorf("student ID = %d, want %d", homeworkRepo.gotStudentID, studentID)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	if got[1].method != "editMessageText" {
		t.Errorf("second API method = %q, want editMessageText", got[1].method)
	}

	message := sentText(t, got[1])
	for _, want := range []string{
		"Here are your homework assignments",
		"Title: Fractions",
		"Description: Solve the exercises",
		"Deadline: Not specified",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("message = %q, want it to contain %q", message, want)
		}
	}
	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("student homework response does not contain inline keyboard")
	}
}

func TestCallbackHandlerActiveStudentMyHomeworkReturnsRepositoryError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentTelegramID int64 = 207
	const studentID int64 = 56

	studentService := service.NewStudentService(
		startStudentRepositoryStub{
			student: domain.Student{
				ID:         studentID,
				TelegramID: studentTelegramID,
				Name:       "Bob",
				IsActive:   true,
			},
		},
	)
	repositoryErr := errors.New("database connection failed")
	homeworkRepo := &callbackHomeworkRepositoryStub{
		getHomeworksErr: repositoryErr,
	}
	homeworkService := service.NewHomeworkService(homeworkRepo)

	registerCallbackHandlerWithHomeworkForTest(
		bot,
		studentService,
		homeworkService,
		adminID,
	)

	update := newCallbackUpdate(studentTelegramID, "Bob", "my_homework")

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	if homeworkRepo.getHomeworksCalls != 1 {
		t.Fatalf("GetHomeworksByStudentID calls = %d, want 1", homeworkRepo.getHomeworksCalls)
	}
	if homeworkRepo.gotStudentID != studentID {
		t.Errorf("student ID = %d, want %d", homeworkRepo.gotStudentID, studentID)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if got[0].method != "answerCallbackQuery" {
		t.Errorf("API method = %q, want answerCallbackQuery", got[0].method)
	}
}

func TestCallbackHandlerAdminStudentHomeworkShowsAssignments(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentID int64 = 42

	homeworkRepo := &callbackHomeworkRepositoryStub{
		homeworks: []domain.Homework{
			{
				ID:          91,
				StudentID:   studentID,
				Title:       "Fractions",
				Description: "Solve the exercises",
				Version:     2,
			},
		},
	}
	homeworkService := service.NewHomeworkService(homeworkRepo)

	registerCallbackHandlerWithHomeworkForTest(
		bot,
		nil,
		homeworkService,
		adminID,
	)

	update := newCallbackUpdate(
		adminID,
		"Teacher",
		"student_homework|42",
	)

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if homeworkRepo.getHomeworksCalls != 1 {
		t.Fatalf(
			"GetHomeworksByStudentID calls = %d, want 1",
			homeworkRepo.getHomeworksCalls,
		)
	}
	if homeworkRepo.gotStudentID != studentID {
		t.Errorf(
			"student ID = %d, want %d",
			homeworkRepo.gotStudentID,
			studentID,
		)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	if got[1].method != "editMessageText" {
		t.Errorf("second API method = %q, want editMessageText", got[1].method)
	}

	message := sentText(t, got[1])
	for _, want := range []string{
		"Here are your homework assignments",
		"Title: Fractions",
		"Description: Solve the exercises",
		"Deadline: Not specified",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("message = %q, want it to contain %q", message, want)
		}
	}
	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("admin student homework response does not contain inline keyboard")
	}
}

func TestCallbackHandlerAdminStudentHomeworkEmpty(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentID int64 = 42

	homeworkRepo := &callbackHomeworkRepositoryStub{}
	homeworkService := service.NewHomeworkService(homeworkRepo)

	registerCallbackHandlerWithHomeworkForTest(
		bot,
		nil,
		homeworkService,
		adminID,
	)

	update := newCallbackUpdate(
		adminID,
		"Teacher",
		"student_homework|42",
	)

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}

	if homeworkRepo.getHomeworksCalls != 1 {
		t.Fatalf(
			"GetHomeworksByStudentID calls = %d, want 1",
			homeworkRepo.getHomeworksCalls,
		)
	}
	if homeworkRepo.gotStudentID != studentID {
		t.Errorf(
			"student ID = %d, want %d",
			homeworkRepo.gotStudentID,
			studentID,
		)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}

	const want = "This student doesn't have any homework yet."
	if message := sentText(t, got[1]); message != want {
		t.Errorf("unexpected message: got %q, want %q", message, want)
	}
}

func TestCallbackHandlerAdminStudentHomeworkReturnsRepositoryError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)

	const adminID int64 = 100
	const studentID int64 = 42

	repositoryErr := errors.New("database connection failed")
	homeworkRepo := &callbackHomeworkRepositoryStub{
		getHomeworksErr: repositoryErr,
	}
	homeworkService := service.NewHomeworkService(homeworkRepo)

	registerCallbackHandlerWithHomeworkForTest(
		bot,
		nil,
		homeworkService,
		adminID,
	)

	update := newCallbackUpdate(
		adminID,
		"Teacher",
		"student_homework|42",
	)

	err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, repositoryErr) {
		t.Errorf("error = %v, want wrapped repository error", err)
	}

	if homeworkRepo.getHomeworksCalls != 1 {
		t.Fatalf(
			"GetHomeworksByStudentID calls = %d, want 1",
			homeworkRepo.getHomeworksCalls,
		)
	}
	if homeworkRepo.gotStudentID != studentID {
		t.Errorf(
			"student ID = %d, want %d",
			homeworkRepo.gotStudentID,
			studentID,
		)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if got[0].method != "answerCallbackQuery" {
		t.Errorf("API method = %q, want answerCallbackQuery", got[0].method)
	}
}

func TestCallbackHandlerAdminStudentHomeworkRejectsInvalidStudentID(t *testing.T) {
	tests := []struct {
		name        string
		payload     string
		wantMessage string
	}{
		{
			name:        "non-numeric ID",
			payload:     "not-a-number",
			wantMessage: "Invalid student ID. Please enter a valid numeric ID.",
		},
		{
			name:        "zero ID",
			payload:     "0",
			wantMessage: "Student ID must be a positive number.",
		},
		{
			name:        "negative ID",
			payload:     "-5",
			wantMessage: "Student ID must be a positive number.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)

			const adminID int64 = 100

			homeworkRepo := &callbackHomeworkRepositoryStub{}
			homeworkService := service.NewHomeworkService(homeworkRepo)

			registerCallbackHandlerWithHomeworkForTest(
				bot,
				nil,
				homeworkService,
				adminID,
			)

			update := newCallbackUpdate(
				adminID,
				"Teacher",
				"student_homework|"+tt.payload,
			)

			err := bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
			if err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}

			if homeworkRepo.getHomeworksCalls != 0 {
				t.Errorf(
					"GetHomeworksByStudentID calls = %d, want 0 for invalid ID",
					homeworkRepo.getHomeworksCalls,
				)
			}

			got := calls()
			if len(got) != 2 {
				t.Fatalf("Telegram API calls = %d, want 2", len(got))
			}

			if message := sentText(t, got[1]); message != tt.wantMessage {
				t.Errorf(
					"unexpected message: got %q, want %q",
					message,
					tt.wantMessage,
				)
			}
		})
	}
}
