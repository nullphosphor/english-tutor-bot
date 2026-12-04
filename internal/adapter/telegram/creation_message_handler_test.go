package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

const creationMessageAdminID int64 = 9100

type creationMessageStudentRepositoryStub struct {
	student          domain.Student
	getErr           error
	getCalls         int
	gotTelegramID    int64
}

func (s *creationMessageStudentRepositoryStub) CreateStudent(context.Context, domain.Student) (domain.Student, error) {
	return domain.Student{}, nil
}

func (s *creationMessageStudentRepositoryStub) GetStudentByID(context.Context, int64) (domain.Student, error) {
	return s.student, s.getErr
}

func (s *creationMessageStudentRepositoryStub) GetStudentByTelegramID(_ context.Context, telegramID int64) (domain.Student, error) {
	s.getCalls++
	s.gotTelegramID = telegramID
	return s.student, s.getErr
}

func (s *creationMessageStudentRepositoryStub) GetStudents(context.Context, bool) ([]domain.Student, error) {
	return nil, nil
}

func (s *creationMessageStudentRepositoryStub) UpdateStudentName(context.Context, string, int64) (domain.Student, error) {
	return domain.Student{}, nil
}

func (s *creationMessageStudentRepositoryStub) SetStudentActive(context.Context, bool, int64) (domain.Student, error) {
	return domain.Student{}, nil
}

type creationMessageInviteRepositoryStub struct {
	createdInvite domain.StudentInvite
	createErr     error
	createCalls   int
}

func (s *creationMessageInviteRepositoryStub) CreateInvite(_ context.Context, invite domain.StudentInvite) (domain.StudentInvite, error) {
	s.createCalls++
	s.createdInvite = invite
	if s.createErr != nil {
		return domain.StudentInvite{}, s.createErr
	}
	if s.createdInvite.ID == 0 {
		s.createdInvite.ID = 1
	}
	return s.createdInvite, nil
}

func (s *creationMessageInviteRepositoryStub) RequestRegistration(context.Context, string, int64) (domain.StudentInvite, error) {
	return domain.StudentInvite{}, nil
}

func (s *creationMessageInviteRepositoryStub) GetPendingInvites(context.Context) ([]domain.StudentInvite, error) {
	return nil, nil
}

func (s *creationMessageInviteRepositoryStub) ApproveInvite(context.Context, int64) (domain.Student, error) {
	return domain.Student{}, nil
}

func (s *creationMessageInviteRepositoryStub) RejectInvite(context.Context, int64) (domain.StudentInvite, error) {
	return domain.StudentInvite{}, nil
}

type creationMessageHarness struct {
	bot             *Bot
	calls           func() []telegramAPICall
	lessons         *LessonCreationManager
	homeworks       *HomeworkCreationManager
	invites         *StudentInviteCreationManager
	studentRepo     *creationMessageStudentRepositoryStub
	inviteRepo      *creationMessageInviteRepositoryStub
}

func newCreationMessageHarness(t *testing.T) *creationMessageHarness {
	t.Helper()

	bot, calls := newTelegramTestBot(t)
	bot.Me = &tele.User{ID: 999, Username: "english_tutor_test_bot"}

	h := &creationMessageHarness{
		bot:         bot,
		calls:       calls,
		lessons:     NewLessonCreationManager(),
		homeworks:   NewHomeworkCreationManager(),
		invites:     NewStudentInviteCreationManager(),
		studentRepo: &creationMessageStudentRepositoryStub{},
		inviteRepo:  &creationMessageInviteRepositoryStub{},
	}

	bot.CreationMessageHandler(
		context.Background(),
		h.lessons,
		h.homeworks,
		h.invites,
		service.NewStudentService(h.studentRepo),
		service.NewStudentInviteService(h.inviteRepo),
		config.Config{TimeZone: time.UTC},
		creationMessageAdminID,
	)

	return h
}

func (h *creationMessageHarness) trigger(text string, senderID int64) error {
	update := tele.Update{
		Message: &tele.Message{
			Sender: &tele.User{ID: senderID},
			Chat:   &tele.Chat{ID: senderID},
			Text:   text,
		},
	}
	return h.bot.Trigger(tele.OnText, tele.NewContext(h.bot.Bot, update))
}

func (h *creationMessageHarness) send(t *testing.T, text string) string {
	t.Helper()

	if err := h.trigger(text, creationMessageAdminID); err != nil {
		t.Fatalf("trigger creation message %q: %v", text, err)
	}

	calls := h.calls()
	if len(calls) == 0 {
		t.Fatal("creation message did not produce a Telegram API call")
	}
	return sentText(t, calls[len(calls)-1])
}

func (h *creationMessageHarness) startLessonAtURLStep(t *testing.T, platform string) {
	t.Helper()

	h.lessons.Start(creationMessageAdminID)
	if err := h.lessons.UpdateState(creationMessageAdminID, 42, LessonStepWaitingDate); err != nil {
		t.Fatalf("set lesson student: %v", err)
	}
	if err := h.lessons.UpdateDate(
		creationMessageAdminID,
		time.Now().UTC().Add(72*time.Hour),
		LessonStepWaitingPlatform,
	); err != nil {
		t.Fatalf("set lesson date: %v", err)
	}
	if err := h.lessons.UpdatePlatform(
		creationMessageAdminID,
		platform,
		LessonStepWaitingURL,
	); err != nil {
		t.Fatalf("set lesson platform: %v", err)
	}
}

func (h *creationMessageHarness) startHomeworkAtStep(t *testing.T, step HomeworkCreationStep) {
	t.Helper()

	h.homeworks.Start(creationMessageAdminID)
	if step == HomeworkStepWaitingStudentID {
		return
	}
	if err := h.homeworks.UpdateStudentID(creationMessageAdminID, 42); err != nil {
		t.Fatalf("set homework student: %v", err)
	}
	if step == HomeworkStepWaitingTitle {
		return
	}
	if err := h.homeworks.UpdateTitle(creationMessageAdminID, "Unit 1"); err != nil {
		t.Fatalf("set homework title: %v", err)
	}
	if step == HomeworkStepWaitingDescription {
		return
	}
	if err := h.homeworks.UpdateDescription(creationMessageAdminID, "Complete exercises"); err != nil {
		t.Fatalf("set homework description: %v", err)
	}
	if step == HomeworkStepWaitingDue {
		return
	}
	if err := h.homeworks.UpdateDueAt(creationMessageAdminID, nil); err != nil {
		t.Fatalf("set homework deadline: %v", err)
	}
}

func TestCreationMessageHandlerAuthorizationAndRouting(t *testing.T) {
	t.Run("rejects non-admin", func(t *testing.T) {
		h := newCreationMessageHarness(t)

		if err := h.trigger("some message", creationMessageAdminID+1); err != nil {
			t.Fatalf("trigger non-admin message: %v", err)
		}
		calls := h.calls()
		if len(calls) != 1 {
			t.Fatalf("Telegram API calls = %d, want 1", len(calls))
		}
		if got := sentText(t, calls[0]); got != "You aren't authorized to use this command." {
			t.Fatalf("response = %q", got)
		}
		if h.studentRepo.getCalls != 0 || h.inviteRepo.createCalls != 0 {
			t.Fatal("unauthorized message reached a service")
		}
	})

	t.Run("asks to start a flow when none is active", func(t *testing.T) {
		h := newCreationMessageHarness(t)

		got := h.send(t, "hello")
		const want = "Please enter /create_lesson or /create_homework or /start"
		if got != want {
			t.Fatalf("response = %q, want %q", got, want)
		}
	})

	t.Run("rejects two active creation dialogs", func(t *testing.T) {
		h := newCreationMessageHarness(t)
		h.lessons.Start(creationMessageAdminID)
		h.homeworks.Start(creationMessageAdminID)

		got := h.send(t, "42")
		if got != "Conflict, both dialogues are active." {
			t.Fatalf("response = %q", got)
		}
	})

	t.Run("rejects lesson and invite dialogs active together", func(t *testing.T) {
		h := newCreationMessageHarness(t)
		h.lessons.Start(creationMessageAdminID)
		h.invites.Start(creationMessageAdminID)

		got := h.send(t, "Alice")
		if got != "Conflict, both dialogues are active." {
			t.Fatalf("response = %q", got)
		}
		if h.inviteRepo.createCalls != 0 {
			t.Fatal("invite was created while another dialog was active")
		}
	})

	t.Run("rejects homework and invite dialogs active together", func(t *testing.T) {
		h := newCreationMessageHarness(t)
		h.homeworks.Start(creationMessageAdminID)
		h.invites.Start(creationMessageAdminID)

		got := h.send(t, "Alice")
		if got != "Conflict, both dialogues are active." {
			t.Fatalf("response = %q", got)
		}
		if h.inviteRepo.createCalls != 0 {
			t.Fatal("invite was created while another dialog was active")
		}
	})
}

func TestCreationMessageHandlerLessonStudentID(t *testing.T) {
	repositoryFailure := errors.New("student repository unavailable")
	tests := []struct {
		name          string
		text          string
		student       domain.Student
		repositoryErr error
		wantMessage   string
		wantErr       error
		wantStep      LessonCreationStep
		wantCalls     int
	}{
		{
			name:        "invalid numeric input",
			text:        "not-a-number",
			wantMessage: "Invalid Telegram ID. Please enter a valid numeric ID.",
			wantStep:    LessonStepWaitingStudentID,
		},
		{
			name:        "zero ID",
			text:        "0",
			wantMessage: "telegram ID must be more than 0",
			wantStep:    LessonStepWaitingStudentID,
		},
		{
			name:        "negative ID",
			text:        "-5",
			wantMessage: "telegram ID must be more than 0",
			wantStep:    LessonStepWaitingStudentID,
		},
		{
			name:          "student not found",
			text:          "12345",
			repositoryErr: domain.ErrNotFound,
			wantMessage: "Student not found. Please check the Telegram ID and try again.",
			wantStep:    LessonStepWaitingStudentID,
			wantCalls:   1,
		},
		{
			name:          "repository error is returned",
			text:          "12345",
			repositoryErr: repositoryFailure,
			wantErr:       repositoryFailure,
			wantStep:      LessonStepWaitingStudentID,
			wantCalls:     1,
		},
		{
			name: "inactive student",
			text: "12345",
			student: domain.Student{
				ID: 7, TelegramID: 12345, Name: "Inactive", IsActive: false,
			},
			wantMessage: "This student is inactive.",
			wantStep:    LessonStepWaitingStudentID,
			wantCalls:   1,
		},
		{
			name: "active student advances to date",
			text: " 12345 ",
			student: domain.Student{
				ID: 8, TelegramID: 12345, Name: "Alice", IsActive: true,
			},
			wantMessage: "Please enter the lesson date and time (DD-MM-YYYY HH:MM).",
			wantStep:    LessonStepWaitingDate,
			wantCalls:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.lessons.Start(creationMessageAdminID)
			h.studentRepo.student = tt.student
			h.studentRepo.getErr = tt.repositoryErr

			before := len(h.calls())
			err := h.trigger(tt.text, creationMessageAdminID)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("trigger message: %v", err)
			}

			if h.studentRepo.getCalls != tt.wantCalls {
				t.Fatalf("GetStudentByTelegramID calls = %d, want %d", h.studentRepo.getCalls, tt.wantCalls)
			}
			if tt.wantCalls > 0 && h.studentRepo.gotTelegramID != 12345 {
				t.Fatalf("looked up Telegram ID = %d, want 12345", h.studentRepo.gotTelegramID)
			}

			state, stateErr := h.lessons.GetState(creationMessageAdminID)
			if stateErr != nil {
				t.Fatalf("get lesson state: %v", stateErr)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("lesson step = %q, want %q", state.Step, tt.wantStep)
			}

			calls := h.calls()
			if tt.wantErr != nil {
				if len(calls) != before {
					t.Fatalf("Telegram API calls = %d, want no response on service error", len(calls)-before)
				}
				return
			}
			if len(calls) != before+1 {
				t.Fatalf("Telegram API calls = %d, want 1 new call", len(calls)-before)
			}
			if got := sentText(t, calls[len(calls)-1]); got != tt.wantMessage {
				t.Fatalf("response = %q, want %q", got, tt.wantMessage)
			}
		})
	}
}

func TestCreationMessageHandlerLessonDateValidation(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		wantMessage string
		wantStep    LessonCreationStep
	}{
		{
			name:        "invalid format",
			text:        "tomorrow",
			wantMessage: "Please enter a valid date and time (DD-MM-YYYY HH:MM)",
			wantStep:    LessonStepWaitingDate,
		},
		{
			name:        "past date",
			text:        time.Now().UTC().Add(-time.Hour).Format("02-01-2006 15:04"),
			wantMessage: "The lesson date must be in the future",
			wantStep:    LessonStepWaitingDate,
		},
		{
			name:        "valid future date",
			text:        time.Now().UTC().Add(72 * time.Hour).Format("02-01-2006 15:04"),
			wantMessage: "Please choose a meeting platform.",
			wantStep:    LessonStepWaitingPlatform,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.lessons.Start(creationMessageAdminID)
			if err := h.lessons.UpdateState(creationMessageAdminID, 42, LessonStepWaitingDate); err != nil {
				t.Fatalf("set lesson state: %v", err)
			}

			got := h.send(t, tt.text)
			if got != tt.wantMessage {
				t.Fatalf("response = %q, want %q", got, tt.wantMessage)
			}
			state, err := h.lessons.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get lesson state: %v", err)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("lesson step = %q, want %q", state.Step, tt.wantStep)
			}
			if tt.wantStep == LessonStepWaitingPlatform && state.Date.IsZero() {
				t.Fatal("valid date was not saved")
			}
		})
	}
}

func TestCreationMessageHandlerLessonPlatformPrompt(t *testing.T) {
	h := newCreationMessageHarness(t)
	h.lessons.Start(creationMessageAdminID)
	if err := h.lessons.UpdateState(creationMessageAdminID, 42, LessonStepWaitingDate); err != nil {
		t.Fatalf("set lesson student: %v", err)
	}
	if err := h.lessons.UpdateDate(creationMessageAdminID, time.Now().Add(72*time.Hour), LessonStepWaitingPlatform); err != nil {
		t.Fatalf("set lesson date: %v", err)
	}

	got := h.send(t, "anything")
	if got != "Please choose a meeting platform." {
		t.Fatalf("response = %q", got)
	}
	calls := h.calls()
	if _, ok := calls[len(calls)-1].params["reply_markup"]; !ok {
		t.Fatal("platform prompt has no inline keyboard")
	}
	state, err := h.lessons.GetState(creationMessageAdminID)
	if err != nil {
		t.Fatalf("get lesson state: %v", err)
	}
	if state.Step != LessonStepWaitingPlatform {
		t.Fatalf("lesson step = %q, want %q", state.Step, LessonStepWaitingPlatform)
	}
}

func TestCreationMessageHandlerLessonURLValidation(t *testing.T) {
	tests := []struct {
		name        string
		platform    string
		text        string
		wantMessage string
		wantStep    LessonCreationStep
	}{
		{name: "empty URL", platform: "Zoom", text: "  ", wantMessage: "Please enter a valid url.", wantStep: LessonStepWaitingURL},
		{name: "malformed URL", platform: "Zoom", text: "not a url", wantMessage: "Please enter a valid url.", wantStep: LessonStepWaitingURL},
		{name: "URL contains credentials", platform: "Zoom", text: "https://teacher:secret@zoom.us/j/123", wantMessage: "Invalid URL.", wantStep: LessonStepWaitingURL},
		{name: "insecure scheme", platform: "Zoom", text: "http://zoom.us/j/123", wantMessage: "Invalid scheme.", wantStep: LessonStepWaitingURL},
		{name: "untrusted hostname", platform: "Zoom", text: "https://example.com/j/123", wantMessage: "Invalid hostname.", wantStep: LessonStepWaitingURL},
		{name: "unknown platform", platform: "Other", text: "https://zoom.us/j/123", wantMessage: "Invalid platform", wantStep: LessonStepWaitingURL},
		{name: "Zoom", platform: "Zoom", text: "  https://us02.zoom.us/j/123  ", wantMessage: "Please confirm the lesson:", wantStep: LessonStepWaitingConfirm},
		{name: "Google Meet", platform: "Google Meet", text: "https://meet.google.com/abc-defg-hij", wantMessage: "Please confirm the lesson:", wantStep: LessonStepWaitingConfirm},
		{name: "Yandex Telemost", platform: "Yandex Telemost", text: "https://telemost.yandex.ru/j/123", wantMessage: "Please confirm the lesson:", wantStep: LessonStepWaitingConfirm},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.startLessonAtURLStep(t, tt.platform)

			got := h.send(t, tt.text)
			if !strings.HasPrefix(got, tt.wantMessage) {
				t.Fatalf("response = %q, want prefix %q", got, tt.wantMessage)
			}
			state, err := h.lessons.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get lesson state: %v", err)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("lesson step = %q, want %q", state.Step, tt.wantStep)
			}
			if tt.wantStep == LessonStepWaitingConfirm {
				if !strings.Contains(got, "Student database ID: 42") ||
					!strings.Contains(got, "Platform: "+tt.platform) ||
					!strings.Contains(got, strings.TrimSpace(tt.text)) {
					t.Fatalf("confirmation message does not contain lesson details: %q", got)
				}
				if state.URL != strings.TrimSpace(tt.text) {
					t.Fatalf("stored URL = %q, want trimmed URL %q", state.URL, strings.TrimSpace(tt.text))
				}
			}
		})
	}
}

func TestCreationMessageHandlerUnknownLessonStep(t *testing.T) {
	h := newCreationMessageHarness(t)
	h.lessons.states.start(creationMessageAdminID, LessonCreationState{Step: "unexpected"})

	got := h.send(t, "message")
	if got != "Unknown step" {
		t.Fatalf("response = %q", got)
	}
}

func TestCreationMessageHandlerHomeworkStudentID(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		student     domain.Student
		repositoryErr error
		wantMessage string
		wantStep    HomeworkCreationStep
		wantCalls   int
	}{
		{
			name: "invalid numeric input", text: "abc",
			wantMessage: "Invalid Telegram ID. Please enter a valid numeric ID.",
			wantStep: HomeworkStepWaitingStudentID,
		},
		{
			name: "zero ID", text: "0",
			wantMessage: "telegram ID must be more than 0",
			wantStep: HomeworkStepWaitingStudentID,
		},
		{
			name: "student not found", text: "12345",
			repositoryErr: domain.ErrNotFound,
			wantMessage: "Student not found. Please check the Telegram ID and try again.",
			wantStep: HomeworkStepWaitingStudentID, wantCalls: 1,
		},
		{
			name: "inactive student", text: "12345",
			student: domain.Student{ID: 7, TelegramID: 12345, Name: "Inactive"},
			wantMessage: "This student is inactive.",
			wantStep: HomeworkStepWaitingStudentID, wantCalls: 1,
		},
		{
			name: "active student advances to title", text: "12345",
			student: domain.Student{ID: 8, TelegramID: 12345, Name: "Alice", IsActive: true},
			wantMessage: "Please enter the homework title",
			wantStep: HomeworkStepWaitingTitle, wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.startHomeworkAtStep(t, HomeworkStepWaitingStudentID)
			h.studentRepo.student = tt.student
			h.studentRepo.getErr = tt.repositoryErr

			got := h.send(t, tt.text)
			if got != tt.wantMessage {
				t.Fatalf("response = %q, want %q", got, tt.wantMessage)
			}
			if h.studentRepo.getCalls != tt.wantCalls {
				t.Fatalf("GetStudentByTelegramID calls = %d, want %d", h.studentRepo.getCalls, tt.wantCalls)
			}
			state, err := h.homeworks.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get homework state: %v", err)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("homework step = %q, want %q", state.Step, tt.wantStep)
			}
			if tt.wantStep == HomeworkStepWaitingTitle && state.StudentID != 8 {
				t.Fatalf("homework student ID = %d, want 8", state.StudentID)
			}
		})
	}
}

func TestCreationMessageHandlerHomeworkStudentLookupError(t *testing.T) {
	h := newCreationMessageHarness(t)
	h.startHomeworkAtStep(t, HomeworkStepWaitingStudentID)
	repositoryFailure := errors.New("student repository unavailable")
	h.studentRepo.getErr = repositoryFailure

	err := h.trigger("12345", creationMessageAdminID)
	if !errors.Is(err, repositoryFailure) {
		t.Fatalf("error = %v, want wrapped repository error", err)
	}
	if len(h.calls()) != 0 {
		t.Fatal("handler sent a success response after the repository failed")
	}
	state, stateErr := h.homeworks.GetState(creationMessageAdminID)
	if stateErr != nil {
		t.Fatalf("get homework state: %v", stateErr)
	}
	if state.Step != HomeworkStepWaitingStudentID {
		t.Fatalf("homework step = %q, want %q", state.Step, HomeworkStepWaitingStudentID)
	}
}

func TestCreationMessageHandlerHomeworkTitleValidation(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		wantMessage string
		wantTitle   string
		wantStep    HomeworkCreationStep
	}{
		{name: "too short", text: "ab", wantMessage: "Please enter a title again.", wantStep: HomeworkStepWaitingTitle},
		{name: "too long", text: strings.Repeat("x", 31), wantMessage: "Please enter a title again.", wantStep: HomeworkStepWaitingTitle},
		{name: "valid title is trimmed", text: "  Unit 1  ", wantMessage: "Please enter the homework description", wantTitle: "Unit 1", wantStep: HomeworkStepWaitingDescription},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.startHomeworkAtStep(t, HomeworkStepWaitingTitle)

			got := h.send(t, tt.text)
			if got != tt.wantMessage {
				t.Fatalf("response = %q, want %q", got, tt.wantMessage)
			}
			state, err := h.homeworks.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get homework state: %v", err)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("homework step = %q, want %q", state.Step, tt.wantStep)
			}
			if state.Title != tt.wantTitle {
				t.Fatalf("homework title = %q, want %q", state.Title, tt.wantTitle)
			}
		})
	}
}

func TestCreationMessageHandlerHomeworkDescriptionValidation(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		wantMessage string
		wantValue   string
		wantStep    HomeworkCreationStep
	}{
		{name: "too short", text: "ab", wantMessage: "Please enter a description again", wantStep: HomeworkStepWaitingDescription},
		{name: "too long", text: strings.Repeat("x", 3501), wantMessage: "Please enter a description again", wantStep: HomeworkStepWaitingDescription},
		{name: "valid description is trimmed", text: "  Complete all exercises  ", wantMessage: "Please enter the homework deadline (DD-MM-YYYY HH:MM), or type skip.", wantValue: "Complete all exercises", wantStep: HomeworkStepWaitingDue},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.startHomeworkAtStep(t, HomeworkStepWaitingDescription)

			got := h.send(t, tt.text)
			if got != tt.wantMessage {
				t.Fatalf("response = %q, want %q", got, tt.wantMessage)
			}
			state, err := h.homeworks.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get homework state: %v", err)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("homework step = %q, want %q", state.Step, tt.wantStep)
			}
			if state.Description != tt.wantValue {
				t.Fatalf("homework description = %q, want %q", state.Description, tt.wantValue)
			}
		})
	}
}

func TestCreationMessageHandlerHomeworkDueDate(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		wantMessage string
		wantStep    HomeworkCreationStep
		wantDue     bool
	}{
		{
			name: "invalid date format", text: "next week",
			wantMessage: "Please enter a valid date and time (DD-MM-YYYY HH:MM)",
			wantStep: HomeworkStepWaitingDue,
		},
		{
			name: "past date", text: time.Now().UTC().Add(-time.Hour).Format("02-01-2006 15:04"),
			wantMessage: "The deadline date must be in the future",
			wantStep: HomeworkStepWaitingDue,
		},
		{
			name: "skip deadline", text: " skip ",
			wantMessage: "Please confirm the homework", wantStep: HomeworkStepWaitingConfirm,
		},
		{
			name: "future deadline", text: time.Now().UTC().Add(72 * time.Hour).Format("02-01-2006 15:04"),
			wantMessage: "Please confirm the homework", wantStep: HomeworkStepWaitingConfirm, wantDue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.startHomeworkAtStep(t, HomeworkStepWaitingDue)

			got := h.send(t, tt.text)
			if !strings.HasPrefix(got, tt.wantMessage) {
				t.Fatalf("response = %q, want prefix %q", got, tt.wantMessage)
			}
			state, err := h.homeworks.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get homework state: %v", err)
			}
			if state.Step != tt.wantStep {
				t.Fatalf("homework step = %q, want %q", state.Step, tt.wantStep)
			}
			if (state.DueAt != nil) != tt.wantDue {
				t.Fatalf("DueAt = %v, want non-nil %t", state.DueAt, tt.wantDue)
			}
			if tt.wantStep == HomeworkStepWaitingConfirm && !strings.Contains(got, "Deadline:") {
				t.Fatalf("confirmation message has no deadline field: %q", got)
			}
		})
	}
}

func TestCreationMessageHandlerHomeworkEditTextFields(t *testing.T) {
	tests := []struct {
		name       string
		step       HomeworkCreationStep
		text       string
		wantTitle  string
		wantDesc   string
		wantDue    bool
		wantPrompt string
	}{
		{
			name: "edit title", step: HomeworkStepWaitingTitle, text: "  Unit 2  ",
			wantTitle: "Unit 2", wantDue: true, wantPrompt: "Edit homework",
		},
		{
			name: "edit description", step: HomeworkStepWaitingDescription, text: "  Revised exercises  ",
			wantTitle: "Unit 1", wantDesc: "Revised exercises", wantDue: true, wantPrompt: "Edit homework",
		},
		{
			name: "clear deadline", step: HomeworkStepWaitingDue, text: "skip",
			wantTitle: "Unit 1", wantDesc: "Complete exercises", wantPrompt: "Edit homework",
		},
		{
			name: "set deadline", step: HomeworkStepWaitingDue,
			text: time.Now().UTC().Add(72 * time.Hour).Format("02-01-2006 15:04"),
			wantTitle: "Unit 1", wantDesc: "Complete exercises", wantDue: true, wantPrompt: "Edit homework",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			dueAt := time.Now().UTC().Add(24 * time.Hour)
			h.homeworks.StartEdit(creationMessageAdminID, domain.Homework{
				ID: 15, StudentID: 42, Version: 3,
				Title: "Unit 1", Description: "Complete exercises", DueAt: &dueAt,
			})
			if err := h.homeworks.StartEditingField(creationMessageAdminID, tt.step); err != nil {
				t.Fatalf("start editing field: %v", err)
			}

			got := h.send(t, tt.text)
			if !strings.HasPrefix(got, tt.wantPrompt) {
				t.Fatalf("response = %q, want prefix %q", got, tt.wantPrompt)
			}
			state, err := h.homeworks.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get homework state: %v", err)
			}
			if state.Step != HomeworkStepEditingMenu || !state.IsEditing {
				t.Fatalf("edit state = %+v, want editing_menu", state)
			}
			if state.Title != tt.wantTitle {
				t.Fatalf("title = %q, want %q", state.Title, tt.wantTitle)
			}
			if tt.wantDesc != "" && state.Description != tt.wantDesc {
				t.Fatalf("description = %q, want %q", state.Description, tt.wantDesc)
			}
			if (state.DueAt != nil) != tt.wantDue {
				t.Fatalf("DueAt = %v, want non-nil %t", state.DueAt, tt.wantDue)
			}
		})
	}
}

func TestCreationMessageHandlerHomeworkEditingRejectsInvalidText(t *testing.T) {
	tests := []struct {
		name        string
		step        HomeworkCreationStep
		text        string
		wantMessage string
	}{
		{name: "short title", step: HomeworkStepWaitingTitle, text: "ab", wantMessage: "Please enter a title again."},
		{name: "short description", step: HomeworkStepWaitingDescription, text: "ab", wantMessage: "Please enter a description again"},
		{name: "invalid due date", step: HomeworkStepWaitingDue, text: "tomorrow", wantMessage: "Please enter a valid date and time (DD-MM-YYYY HH:MM)"},
		{name: "past due date", step: HomeworkStepWaitingDue, text: time.Now().UTC().Add(-time.Hour).Format("02-01-2006 15:04"), wantMessage: "The deadline date must be in the future"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.homeworks.StartEdit(creationMessageAdminID, domain.Homework{
				ID: 15, StudentID: 42, Version: 3,
				Title: "Unit 1", Description: "Complete exercises",
			})
			if err := h.homeworks.StartEditingField(creationMessageAdminID, tt.step); err != nil {
				t.Fatalf("start editing field: %v", err)
			}

			got := h.send(t, tt.text)
			if got != tt.wantMessage {
				t.Fatalf("response = %q, want %q", got, tt.wantMessage)
			}
			state, err := h.homeworks.GetState(creationMessageAdminID)
			if err != nil {
				t.Fatalf("get homework state: %v", err)
			}
			if state.Step != tt.step || !state.IsEditing {
				t.Fatalf("invalid input changed edit state: %+v", state)
			}
		})
	}
}

func TestCreationMessageHandlerUnknownHomeworkStep(t *testing.T) {
	h := newCreationMessageHarness(t)
	h.homeworks.states.start(creationMessageAdminID, HomeworkCreationState{Step: "unexpected"})

	got := h.send(t, "message")
	const want = "Please start by /create_lesson or /create_homework"
	if got != want {
		t.Fatalf("response = %q, want %q", got, want)
	}
}

func TestCreationMessageHandlerInviteCreation(t *testing.T) {
	t.Run("creates invite and returns deep link", func(t *testing.T) {
		h := newCreationMessageHarness(t)
		h.invites.Start(creationMessageAdminID)

		got := h.send(t, "  Alice Example  ")
		if !strings.HasPrefix(got, "https://t.me/english_tutor_test_bot?start=") {
			t.Fatalf("invite response = %q, want bot deep link", got)
		}
		if h.inviteRepo.createCalls != 1 {
			t.Fatalf("CreateInvite calls = %d, want 1", h.inviteRepo.createCalls)
		}
		if h.inviteRepo.createdInvite.StudentName != "Alice Example" {
			t.Fatalf("invite student name = %q, want trimmed name", h.inviteRepo.createdInvite.StudentName)
		}
		if h.inviteRepo.createdInvite.Status != domain.StudentInviteStatusIssued {
			t.Fatalf("invite status = %q, want issued", h.inviteRepo.createdInvite.Status)
		}
		if h.invites.IsActive(creationMessageAdminID) {
			t.Fatal("invite dialog remains active after successful creation")
		}
	})

	tests := []struct {
		name        string
		repositoryErr error
		text        string
		wantMessage string
		wantErr     bool
		wantCalls   int
	}{
		{
			name: "empty name is rejected by service",
			text: "   ",
			wantMessage: "Invalid student name.",
		},
		{
			name: "duplicate invite error is displayed",
			text: "Alice",
			repositoryErr: domain.ErrAlreadyExists,
			wantMessage: "Can't create a unique link. Please try again.",
			wantCalls: 1,
		},
		{
			name: "unexpected repository error is returned",
			text: "Alice",
			repositoryErr: errors.New("database unavailable"),
			wantErr: true,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCreationMessageHarness(t)
			h.invites.Start(creationMessageAdminID)
			h.inviteRepo.createErr = tt.repositoryErr

			err := h.trigger(tt.text, creationMessageAdminID)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "database unavailable") {
					t.Fatalf("error = %v, want wrapped repository error", err)
				}
			} else {
				if err != nil {
					t.Fatalf("trigger invite message: %v", err)
				}
				calls := h.calls()
				if len(calls) != 1 {
					t.Fatalf("Telegram API calls = %d, want 1", len(calls))
				}
				if got := sentText(t, calls[0]); got != tt.wantMessage {
					t.Fatalf("response = %q, want %q", got, tt.wantMessage)
				}
			}
			if h.inviteRepo.createCalls != tt.wantCalls {
				t.Fatalf("CreateInvite calls = %d, want %d", h.inviteRepo.createCalls, tt.wantCalls)
			}
			if !h.invites.IsActive(creationMessageAdminID) {
				t.Fatal("invite dialog should remain active after a failed creation")
			}
		})
	}
}
