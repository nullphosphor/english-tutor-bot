package telegram

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

const commandHandlerAdminID int64 = 9200

func newCommandMessageUpdate(senderID int64, text, payload string) tele.Update {
	return tele.Update{
		Message: &tele.Message{
			Sender:  &tele.User{ID: senderID},
			Chat:    &tele.Chat{ID: senderID},
			Text:    text,
			Payload: payload,
		},
	}
}

type commandInviteRepositoryStub struct {
	createdInvite domain.StudentInvite
	createErr     error
	createCalls   int
}

func (s *commandInviteRepositoryStub) CreateInvite(_ context.Context, invite domain.StudentInvite) (domain.StudentInvite, error) {
	s.createCalls++
	s.createdInvite = invite
	if s.createErr != nil {
		return domain.StudentInvite{}, s.createErr
	}
	invite.ID = 51
	return invite, nil
}

func (s *commandInviteRepositoryStub) RequestRegistration(context.Context, string, int64) (domain.StudentInvite, error) {
	return domain.StudentInvite{}, nil
}

func (s *commandInviteRepositoryStub) GetPendingInvites(context.Context) ([]domain.StudentInvite, error) {
	return nil, nil
}

func (s *commandInviteRepositoryStub) ApproveInvite(context.Context, int64) (domain.Student, error) {
	return domain.Student{}, nil
}

func (s *commandInviteRepositoryStub) RejectInvite(context.Context, int64) (domain.StudentInvite, error) {
	return domain.StudentInvite{}, nil
}

type commandLessonRepositoryStub struct {
	lessons []domain.Lesson
	from    time.Time
	to      time.Time
	getErr  error
	getCalls int
}

func (s *commandLessonRepositoryStub) CreateLesson(context.Context, domain.Lesson) (domain.Lesson, error) {
	return domain.Lesson{}, nil
}

func (s *commandLessonRepositoryStub) GetLessonByID(context.Context, int64) (domain.Lesson, error) {
	return domain.Lesson{}, nil
}

func (s *commandLessonRepositoryStub) GetLessonsByPeriod(_ context.Context, from, to time.Time) ([]domain.Lesson, error) {
	s.getCalls++
	s.from = from
	s.to = to
	return s.lessons, s.getErr
}

func (s *commandLessonRepositoryStub) GetStudentLessonsByPeriod(context.Context, int64, time.Time, time.Time) ([]domain.Lesson, error) {
	return nil, nil
}

func (s *commandLessonRepositoryStub) CountStudentLessons(context.Context, int64) (int64, error) {
	return 0, nil
}

func (s *commandLessonRepositoryStub) GetUpcomingStudentLessons(context.Context, int64, time.Time) ([]domain.Lesson, error) {
	return nil, nil
}

func (s *commandLessonRepositoryStub) UpdateLesson(context.Context, domain.Lesson) (domain.Lesson, error) {
	return domain.Lesson{}, nil
}

func (s *commandLessonRepositoryStub) ExistsActiveLesson(context.Context, int64, time.Time) (bool, error) {
	return false, nil
}

type commandHomeworkRepositoryStub struct{}

func (commandHomeworkRepositoryStub) CreateHomework(context.Context, domain.Homework) (domain.Homework, error) {
	return domain.Homework{}, nil
}

func (commandHomeworkRepositoryStub) GetHomeworkByID(context.Context, int64) (domain.Homework, error) {
	return domain.Homework{}, nil
}

func (commandHomeworkRepositoryStub) GetHomeworksByStudentID(context.Context, int64) ([]domain.Homework, error) {
	return nil, nil
}

func (commandHomeworkRepositoryStub) SubmitHomework(context.Context, int64, int64, int64) (domain.Homework, error) {
	return domain.Homework{}, nil
}

func (commandHomeworkRepositoryStub) SubmitHomeworkWithText(context.Context, int64, int64, int64, string) (domain.Homework, error) {
	return domain.Homework{}, nil
}

func (commandHomeworkRepositoryStub) ReviewHomework(context.Context, int64, int64) (domain.Homework, error) {
	return domain.Homework{}, nil
}

func (commandHomeworkRepositoryStub) UpdateHomework(context.Context, domain.Homework) (domain.Homework, error) {
	return domain.Homework{}, nil
}

func (commandHomeworkRepositoryStub) DeleteHomework(context.Context, int64, int64) error {
	return nil
}

func TestCreateLessonHandlerAuthorization(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	lessonManager := NewLessonCreationManager()
	homeworkManager := NewHomeworkCreationManager()
	inviteManager := NewStudentInviteCreationManager()

	bot.CreateLessonHandler(lessonManager, homeworkManager, inviteManager, commandHandlerAdminID)

	err := bot.Trigger(
		"/create_lesson",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID+1, "/create_lesson", "")),
	)
	if err != nil {
		t.Fatalf("trigger /create_lesson as non-admin: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if message := sentText(t, got[0]); message != "You aren't authorized to use this command." {
		t.Fatalf("unauthorized response = %q", message)
	}
	if _, err := lessonManager.GetState(commandHandlerAdminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("lesson state after unauthorized command = %v, want no active dialog", err)
	}
}

func TestCreateLessonHandlerStartsDialog(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	lessonManager := NewLessonCreationManager()
	homeworkManager := NewHomeworkCreationManager()
	inviteManager := NewStudentInviteCreationManager()

	bot.CreateLessonHandler(lessonManager, homeworkManager, inviteManager, commandHandlerAdminID)

	err := bot.Trigger(
		"/create_lesson",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_lesson", "")),
	)
	if err != nil {
		t.Fatalf("trigger /create_lesson: %v", err)
	}

	state, err := lessonManager.GetState(commandHandlerAdminID)
	if err != nil {
		t.Fatalf("get lesson dialog: %v", err)
	}
	if state.Step != LessonStepWaitingStudentID {
		t.Fatalf("lesson dialog step = %q, want %q", state.Step, LessonStepWaitingStudentID)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if message := sentText(t, got[0]); message != "Please enter the student's Telegram ID." {
		t.Fatalf("start response = %q", message)
	}
	if _, ok := got[0].params["reply_markup"]; !ok {
		t.Fatal("start response does not contain a cancel keyboard")
	}
}

func TestCreateLessonHandlerBlocksConflictingDialogs(t *testing.T) {
	tests := []struct {
		name        string
		startOther  func(*LessonCreationManager, *HomeworkCreationManager, *StudentInviteCreationManager)
		wantMessage string
	}{
		{
			name: "homework dialog is active",
			startOther: func(_ *LessonCreationManager, homework *HomeworkCreationManager, _ *StudentInviteCreationManager) {
				homework.Start(commandHandlerAdminID)
			},
			wantMessage: "You must first complete or cancel the creation of your homework.",
		},
		{
			name: "invitation dialog is active",
			startOther: func(_ *LessonCreationManager, _ *HomeworkCreationManager, invites *StudentInviteCreationManager) {
				invites.Start(commandHandlerAdminID)
			},
			wantMessage: "You must first complete or cancel the student invitation creation.",
		},
		{
			name: "lesson dialog is already active",
			startOther: func(lessons *LessonCreationManager, _ *HomeworkCreationManager, _ *StudentInviteCreationManager) {
				lessons.Start(commandHandlerAdminID)
			},
			wantMessage: "You must first complete or cancel the creation of your lesson.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			lessonManager := NewLessonCreationManager()
			homeworkManager := NewHomeworkCreationManager()
			inviteManager := NewStudentInviteCreationManager()
			tt.startOther(lessonManager, homeworkManager, inviteManager)

			bot.CreateLessonHandler(lessonManager, homeworkManager, inviteManager, commandHandlerAdminID)

			err := bot.Trigger(
				"/create_lesson",
				tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_lesson", "")),
			)
			if err != nil {
				t.Fatalf("trigger /create_lesson: %v", err)
			}
			got := calls()
			if len(got) != 1 {
				t.Fatalf("Telegram API calls = %d, want 1", len(got))
			}
			if message := sentText(t, got[0]); message != tt.wantMessage {
				t.Fatalf("response = %q, want %q", message, tt.wantMessage)
			}
		})
	}
}

func TestCreateHomeworkHandlerAuthorization(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	homeworkManager := NewHomeworkCreationManager()
	lessonManager := NewLessonCreationManager()
	inviteManager := NewStudentInviteCreationManager()

	bot.CreateHomeworkHandler(homeworkManager, lessonManager, inviteManager, commandHandlerAdminID)

	err := bot.Trigger(
		"/create_homework",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID+1, "/create_homework", "")),
	)
	if err != nil {
		t.Fatalf("trigger /create_homework as non-admin: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if message := sentText(t, got[0]); message != "You aren't authorized to use this command." {
		t.Fatalf("unauthorized response = %q", message)
	}
	if _, err := homeworkManager.GetState(commandHandlerAdminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("homework state after unauthorized command = %v, want no active dialog", err)
	}
}

func TestCreateHomeworkHandlerStartsDialog(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	homeworkManager := NewHomeworkCreationManager()
	lessonManager := NewLessonCreationManager()
	inviteManager := NewStudentInviteCreationManager()

	bot.CreateHomeworkHandler(homeworkManager, lessonManager, inviteManager, commandHandlerAdminID)

	err := bot.Trigger(
		"/create_homework",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_homework", "")),
	)
	if err != nil {
		t.Fatalf("trigger /create_homework: %v", err)
	}

	state, err := homeworkManager.GetState(commandHandlerAdminID)
	if err != nil {
		t.Fatalf("get homework dialog: %v", err)
	}
	if state.Step != HomeworkStepWaitingStudentID {
		t.Fatalf("homework dialog step = %q, want %q", state.Step, HomeworkStepWaitingStudentID)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if message := sentText(t, got[0]); message != "Please enter the student's Telegram ID." {
		t.Fatalf("start response = %q", message)
	}
	if _, ok := got[0].params["reply_markup"]; !ok {
		t.Fatal("start response does not contain a cancel keyboard")
	}
}

func TestCreateHomeworkHandlerBlocksConflictingDialogs(t *testing.T) {
	tests := []struct {
		name        string
		startOther  func(*LessonCreationManager, *HomeworkCreationManager, *StudentInviteCreationManager)
		wantMessage string
	}{
		{
			name: "lesson dialog is active",
			startOther: func(lessons *LessonCreationManager, _ *HomeworkCreationManager, _ *StudentInviteCreationManager) {
				lessons.Start(commandHandlerAdminID)
			},
			wantMessage: "You must first complete or cancel the creation of your lesson.",
		},
		{
			name: "invitation dialog is active",
			startOther: func(_ *LessonCreationManager, _ *HomeworkCreationManager, invites *StudentInviteCreationManager) {
				invites.Start(commandHandlerAdminID)
			},
			wantMessage: "You must first complete or cancel the student invitation creation.",
		},
		{
			name: "homework dialog is already active",
			startOther: func(_ *LessonCreationManager, homework *HomeworkCreationManager, _ *StudentInviteCreationManager) {
				homework.Start(commandHandlerAdminID)
			},
			wantMessage: "You must first complete or cancel the creation of your homework.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			homeworkManager := NewHomeworkCreationManager()
			lessonManager := NewLessonCreationManager()
			inviteManager := NewStudentInviteCreationManager()
			tt.startOther(lessonManager, homeworkManager, inviteManager)

			bot.CreateHomeworkHandler(homeworkManager, lessonManager, inviteManager, commandHandlerAdminID)

			err := bot.Trigger(
				"/create_homework",
				tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_homework", "")),
			)
			if err != nil {
				t.Fatalf("trigger /create_homework: %v", err)
			}
			got := calls()
			if len(got) != 1 {
				t.Fatalf("Telegram API calls = %d, want 1", len(got))
			}
			if message := sentText(t, got[0]); message != tt.wantMessage {
				t.Fatalf("response = %q, want %q", message, tt.wantMessage)
			}
		})
	}
}

func TestCreateInviteHandlerAuthorizationAndEmptyPayload(t *testing.T) {
	tests := []struct {
		name        string
		senderID    int64
		payload     string
		wantMessage string
	}{
		{
			name:        "non-admin is rejected",
			senderID:    commandHandlerAdminID + 1,
			payload:     "Alice",
			wantMessage: "You aren't authorized to use this command.",
		},
		{
			name:        "empty payload is rejected",
			senderID:    commandHandlerAdminID,
			payload:     "",
			wantMessage: "Empty student name.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			bot.CreateInviteHandler(context.Background(), nil, commandHandlerAdminID)

			err := bot.Trigger(
				"/create_invite",
				tele.NewContext(bot.Bot, newCommandMessageUpdate(tt.senderID, "/create_invite "+tt.payload, tt.payload)),
			)
			if err != nil {
				t.Fatalf("trigger /create_invite: %v", err)
			}
			got := calls()
			if len(got) != 1 {
				t.Fatalf("Telegram API calls = %d, want 1", len(got))
			}
			if message := sentText(t, got[0]); message != tt.wantMessage {
				t.Fatalf("response = %q, want %q", message, tt.wantMessage)
			}
		})
	}
}

func TestCreateInviteHandlerRejectsInvalidName(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	repository := &commandInviteRepositoryStub{}
	inviteService := service.NewStudentInviteService(repository)
	bot.CreateInviteHandler(context.Background(), inviteService, commandHandlerAdminID)

	err := bot.Trigger(
		"/create_invite",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_invite", "   ")),
	)
	if err != nil {
		t.Fatalf("trigger /create_invite with whitespace name: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if message := sentText(t, got[0]); message != "Invalid student name." {
		t.Fatalf("response = %q", message)
	}
	if repository.createCalls != 0 {
		t.Fatalf("CreateInvite calls = %d, want 0 for invalid name", repository.createCalls)
	}
}

func TestCreateInviteHandlerMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name          string
		repositoryErr error
		wantMessage   string
		wantErr        bool
	}{
		{
			name:          "duplicate invite",
			repositoryErr: domain.ErrAlreadyExists,
			wantMessage:   "Can't create a unique link. Please try again.",
		},
		{
			name:          "unexpected repository failure",
			repositoryErr: errors.New("database unavailable"),
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			repository := &commandInviteRepositoryStub{createErr: tt.repositoryErr}
			inviteService := service.NewStudentInviteService(repository)
			bot.CreateInviteHandler(context.Background(), inviteService, commandHandlerAdminID)

			err := bot.Trigger(
				"/create_invite",
				tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_invite Alice", "Alice")),
			)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "database unavailable") {
					t.Fatalf("error = %v, want wrapped repository error", err)
				}
			} else {
				if err != nil {
					t.Fatalf("trigger /create_invite: %v", err)
				}
				got := calls()
				if len(got) != 1 {
					t.Fatalf("Telegram API calls = %d, want 1", len(got))
				}
				if message := sentText(t, got[0]); message != tt.wantMessage {
					t.Fatalf("response = %q, want %q", message, tt.wantMessage)
				}
			}
			if repository.createCalls != 1 {
				t.Fatalf("CreateInvite calls = %d, want 1", repository.createCalls)
			}
		})
	}
}

func TestCreateInviteHandlerCreatesDeepLink(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	bot.Me = &tele.User{ID: 999, Username: "english_tutor_test_bot"}
	repository := &commandInviteRepositoryStub{}
	inviteService := service.NewStudentInviteService(repository)
	bot.CreateInviteHandler(context.Background(), inviteService, commandHandlerAdminID)

	err := bot.Trigger(
		"/create_invite",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/create_invite Alice Example", "  Alice Example  ")),
	)
	if err != nil {
		t.Fatalf("trigger /create_invite: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}

	link := sentText(t, got[0])
	const prefix = "https://t.me/english_tutor_test_bot?start="
	if !strings.HasPrefix(link, prefix) {
		t.Fatalf("invite link = %q, want prefix %q", link, prefix)
	}
	token := strings.TrimPrefix(link, prefix)
	if token == "" || strings.Contains(token, " ") {
		t.Fatalf("invite token = %q, want non-empty URL-safe token", token)
	}

	if repository.createCalls != 1 {
		t.Fatalf("CreateInvite calls = %d, want 1", repository.createCalls)
	}
	if repository.createdInvite.StudentName != "Alice Example" {
		t.Fatalf("stored student name = %q, want trimmed name", repository.createdInvite.StudentName)
	}
	if repository.createdInvite.Status != domain.StudentInviteStatusIssued {
		t.Fatalf("stored invite status = %q, want issued", repository.createdInvite.Status)
	}
	if len(repository.createdInvite.TokenHash) != 64 {
		t.Fatalf("stored token hash length = %d, want 64", len(repository.createdInvite.TokenHash))
	}
	if _, err := hex.DecodeString(repository.createdInvite.TokenHash); err != nil {
		t.Fatalf("stored token hash is not hexadecimal: %v", err)
	}
	if !repository.createdInvite.ExpiresAt.After(time.Now()) {
		t.Fatal("created invitation is already expired")
	}
}

func TestTodayLessonsHandlerReturnsLessonsForConfiguredLocalDay(t *testing.T) {
	location := time.FixedZone("UTC+03", 3*60*60)
	now := time.Now().In(location)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	repository := &commandLessonRepositoryStub{
		lessons: []domain.Lesson{
			{
				ID:        10,
				StudentID: 22,
				DateTime:  from.Add(9 * time.Hour),
				Platform:  "Zoom",
				URL:       "https://zoom.us/j/test",
				Status:    domain.LessonStatusScheduled,
			},
		},
	}
	bot, calls := newTelegramTestBot(t)
	bot.TodayLessonsHandler(
		context.Background(),
		service.NewLessonService(repository),
		config.Config{TimeZone: location},
		commandHandlerAdminID,
	)

	err := bot.Trigger(
		"/today",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/today", "")),
	)
	if err != nil {
		t.Fatalf("trigger /today: %v", err)
	}

	if repository.getCalls != 1 {
		t.Fatalf("GetLessonsByPeriod calls = %d, want 1", repository.getCalls)
	}
	if !repository.from.Equal(from) {
		t.Fatalf("query start = %v, want %v", repository.from, from)
	}
	wantTo := from.AddDate(0, 0, 1)
	if !repository.to.Equal(wantTo) {
		t.Fatalf("query end = %v, want %v", repository.to, wantTo)
	}
	if repository.from.Location().String() != location.String() ||
		repository.to.Location().String() != location.String() {
		t.Fatalf("query time zones = %q..%q, want %q",
			repository.from.Location(), repository.to.Location(), location)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	message := sentText(t, got[0])
	for _, want := range []string{
		"There are your lessons today:",
		"Student ID: 22",
		"Platform: Zoom",
		"https://zoom.us/j/test",
		string(domain.LessonStatusScheduled),
	} {
		if !strings.Contains(message, want) {
			t.Fatalf("today lessons message %q does not contain %q", message, want)
		}
	}
}

func TestTodayLessonsHandlerEmptyDay(t *testing.T) {
	repository := &commandLessonRepositoryStub{lessons: []domain.Lesson{}}
	bot, calls := newTelegramTestBot(t)
	bot.TodayLessonsHandler(
		context.Background(),
		service.NewLessonService(repository),
		config.Config{TimeZone: time.UTC},
		commandHandlerAdminID,
	)

	err := bot.Trigger(
		"/today",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/today", "")),
	)
	if err != nil {
		t.Fatalf("trigger /today: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	const want = "Enjoy your day off! :) You don't have any lessons today"
	if message := sentText(t, got[0]); message != want {
		t.Fatalf("empty day message = %q, want %q", message, want)
	}
}

func TestTodayLessonsHandlerReturnsRepositoryError(t *testing.T) {
	repositoryErr := errors.New("database unavailable")
	repository := &commandLessonRepositoryStub{getErr: repositoryErr}
	bot, calls := newTelegramTestBot(t)
	bot.TodayLessonsHandler(
		context.Background(),
		service.NewLessonService(repository),
		config.Config{TimeZone: time.UTC},
		commandHandlerAdminID,
	)

	err := bot.Trigger(
		"/today",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/today", "")),
	)
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want wrapped repository error", err)
	}
	if len(calls()) != 0 {
		t.Fatal("handler sent a success response after the repository failed")
	}
}

func TestRegisterHandlersRegistersAdminCommands(t *testing.T) {
	tests := []struct {
		name        string
		command     string
		payload     string
		wantMessage string
		checkState  func(*testing.T, *LessonCreationManager, *HomeworkCreationManager)
	}{
		{
			name:        "start",
			command:     "/start",
			wantMessage: "Welcome, admin! Choose an action.",
		},
		{
			name:        "create lesson",
			command:     "/create_lesson",
			wantMessage: "Please enter the student's Telegram ID.",
			checkState: func(t *testing.T, lessons *LessonCreationManager, _ *HomeworkCreationManager) {
				state, err := lessons.GetState(commandHandlerAdminID)
				if err != nil {
					t.Fatalf("get registered lesson handler state: %v", err)
				}
				if state.Step != LessonStepWaitingStudentID {
					t.Fatalf("registered lesson handler step = %q", state.Step)
				}
			},
		},
		{
			name:        "create homework",
			command:     "/create_homework",
			wantMessage: "Please enter the student's Telegram ID.",
			checkState: func(t *testing.T, _ *LessonCreationManager, homeworks *HomeworkCreationManager) {
				state, err := homeworks.GetState(commandHandlerAdminID)
				if err != nil {
					t.Fatalf("get registered homework handler state: %v", err)
				}
				if state.Step != HomeworkStepWaitingStudentID {
					t.Fatalf("registered homework handler step = %q", state.Step)
				}
			},
		},
		{
			name:        "create invite requires a payload",
			command:     "/create_invite",
			wantMessage: "Empty student name.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			lessons := NewLessonCreationManager()
			homeworks := NewHomeworkCreationManager()
			invites := NewStudentInviteCreationManager()

			bot.RegisterHandlers(
				context.Background(),
				nil, // lessonService: routes tested here do not call it
				lessons,
				nil, // studentService: admin /start does not call it
				nil, // studentInviteService: empty /create_invite does not call it
				invites,
				nil, // homeworkService
				homeworks,
				config.Config{TimeZone: time.UTC},
				commandHandlerAdminID,
			)

			err := bot.Trigger(
				tt.command,
				tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, tt.command+" "+tt.payload, tt.payload)),
			)
			if err != nil {
				t.Fatalf("trigger registered command %q: %v", tt.command, err)
			}

			got := calls()
			if len(got) != 1 {
				t.Fatalf("Telegram API calls = %d, want 1", len(got))
			}
			if message := sentText(t, got[0]); message != tt.wantMessage {
				t.Fatalf("registered command response = %q, want %q", message, tt.wantMessage)
			}
			if tt.checkState != nil {
				tt.checkState(t, lessons, homeworks)
			}
		})
	}
}

func TestCancelDialogHandler(t *testing.T) {
	tests := []struct {
		name        string
		start       func(*LessonCreationManager, *HomeworkCreationManager, *StudentInviteCreationManager)
		wantMessage string
	}{
		{
			name: "lesson dialog",
			start: func(lessons *LessonCreationManager, _ *HomeworkCreationManager, _ *StudentInviteCreationManager) {
				lessons.Start(commandHandlerAdminID)
			},
			wantMessage: "Lesson creation was cancelled.",
		},
		{
			name: "homework dialog",
			start: func(_ *LessonCreationManager, homeworks *HomeworkCreationManager, _ *StudentInviteCreationManager) {
				homeworks.Start(commandHandlerAdminID)
			},
			wantMessage: "The homework operation was cancelled.",
		},
		{
			name: "invite dialog",
			start: func(_ *LessonCreationManager, _ *HomeworkCreationManager, invites *StudentInviteCreationManager) {
				invites.Start(commandHandlerAdminID)
			},
			wantMessage: "Student invitation creation was cancelled.",
		},
		{
			name:        "no active dialog",
			wantMessage: "There is no active operation to cancel.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			lessons := NewLessonCreationManager()
			homeworks := NewHomeworkCreationManager()
			invites := NewStudentInviteCreationManager()
			if tt.start != nil {
				tt.start(lessons, homeworks, invites)
			}
			bot.CancelDialogHandler(lessons, homeworks, invites, commandHandlerAdminID)

			if err := bot.Trigger(
				"/cancel",
				tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/cancel", "")),
			); err != nil {
				t.Fatalf("trigger /cancel: %v", err)
			}
			got := calls()
			if len(got) != 1 {
				t.Fatalf("Telegram API calls = %d, want 1", len(got))
			}
			if message := sentText(t, got[0]); message != tt.wantMessage {
				t.Fatalf("cancel response = %q, want %q", message, tt.wantMessage)
			}
			if _, err := lessons.GetState(commandHandlerAdminID); !errors.Is(err, ErrDialogNotFound) {
				t.Fatalf("lesson dialog should be closed, error = %v", err)
			}
			if _, err := homeworks.GetState(commandHandlerAdminID); !errors.Is(err, ErrDialogNotFound) {
				t.Fatalf("homework dialog should be closed, error = %v", err)
			}
			if invites.IsActive(commandHandlerAdminID) {
				t.Fatal("invite dialog should be closed")
			}
		})
	}
}

type renameStudentRepositoryStub struct {
	student  domain.Student
	err      error
	gotName  string
	gotID    int64
}

func (s *renameStudentRepositoryStub) CreateStudent(_ context.Context, student domain.Student) (domain.Student, error) {
	return student, s.err
}
func (s *renameStudentRepositoryStub) GetStudentByID(context.Context, int64) (domain.Student, error) {
	return s.student, s.err
}
func (s *renameStudentRepositoryStub) GetStudentByTelegramID(context.Context, int64) (domain.Student, error) {
	return s.student, s.err
}
func (s *renameStudentRepositoryStub) GetStudents(context.Context, bool) ([]domain.Student, error) {
	return nil, s.err
}
func (s *renameStudentRepositoryStub) UpdateStudentName(_ context.Context, name string, studentID int64) (domain.Student, error) {
	s.gotName = name
	s.gotID = studentID
	student := s.student
	student.Name = name
	return student, s.err
}
func (s *renameStudentRepositoryStub) SetStudentActive(context.Context, bool, int64) (domain.Student, error) {
	return s.student, s.err
}

func TestRenameStudentHandler(t *testing.T) {
	t.Run("renames student", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &renameStudentRepositoryStub{
			student: domain.Student{ID: 77, TelegramID: 700, Name: "Alex", IsActive: true},
		}
		bot.RenameStudentHandler(
			context.Background(),
			service.NewStudentService(repository),
			commandHandlerAdminID,
		)

		err := bot.Trigger(
			"/rename_student",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/rename_student 77 Alex Smith", "77 Alex Smith")),
		)
		if err != nil {
			t.Fatalf("trigger /rename_student: %v", err)
		}
		if repository.gotID != 77 || repository.gotName != "Alex Smith" {
			t.Fatalf("repository received ID=%d name=%q", repository.gotID, repository.gotName)
		}
		got := calls()
		if len(got) != 1 || !strings.Contains(sentText(t, got[0]), "Alex Smith") {
			t.Fatalf("unexpected rename response: %+v", got)
		}
	})

	t.Run("rejects malformed command", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &renameStudentRepositoryStub{}
		bot.RenameStudentHandler(
			context.Background(),
			service.NewStudentService(repository),
			commandHandlerAdminID,
		)
		if err := bot.Trigger(
			"/rename_student",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/rename_student", "")),
		); err != nil {
			t.Fatalf("trigger malformed command: %v", err)
		}
		if got := sentText(t, calls()[0]); got != "Usage: /rename_student <student ID> <new name>" {
			t.Fatalf("response = %q", got)
		}
		if repository.gotID != 0 {
			t.Fatal("repository called for malformed command")
		}
	})
}

type commandRescheduleRepositoryStub struct {
	lesson    domain.Lesson
	getErr    error
	updateErr error
	updated   domain.Lesson
}

func (s *commandRescheduleRepositoryStub) GetLessonByID(context.Context, int64) (domain.Lesson, error) {
	return s.lesson, s.getErr
}

func (s *commandRescheduleRepositoryStub) RescheduleLesson(_ context.Context, lesson domain.Lesson) (domain.Lesson, error) {
	if s.updateErr != nil {
		return domain.Lesson{}, s.updateErr
	}
	s.updated = lesson
	lesson.Version++
	return lesson, nil
}

func TestRescheduleLessonHandler(t *testing.T) {
	t.Run("reschedules lesson", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		lesson := domain.NewLesson(
			42,
			time.Date(2027, time.March, 10, 12, 0, 0, 0, time.UTC),
			"Zoom",
			"https://zoom.us/j/123",
		)
		lesson.ID = 17
		lesson.Version = 1
		repository := &commandRescheduleRepositoryStub{lesson: lesson}
		studentService := service.NewStudentService(startStudentRepositoryStub{
			student: domain.Student{ID: 42, TelegramID: 4242, Name: "Alex", IsActive: true},
		})
		bot.RescheduleLessonHandler(
			context.Background(),
			service.NewLessonRescheduleService(repository),
			studentService,
			config.Config{TimeZone: time.UTC},
			commandHandlerAdminID,
		)

		err := bot.Trigger(
			"/reschedule_lesson",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(
				commandHandlerAdminID,
				"/reschedule_lesson 17 11-03-2027 14:30",
				"17 11-03-2027 14:30",
			)),
		)
		if err != nil {
			t.Fatalf("trigger /reschedule_lesson: %v", err)
		}
		if !repository.updated.DateTime.Equal(time.Date(2027, time.March, 11, 14, 30, 0, 0, time.UTC)) {
			t.Fatalf("new lesson date = %v", repository.updated.DateTime)
		}
		got := calls()
		if len(got) != 2 {
			t.Fatalf("Telegram API calls = %d, want student notification and tutor response", len(got))
		}
		if message := sentText(t, got[0]); !strings.Contains(message, "rescheduled by your tutor") ||
			!strings.Contains(message, "11-03-2027 14:30") {
			t.Fatalf("student notification = %q", message)
		}
		if message := sentText(t, got[1]); !strings.Contains(message, "rescheduled successfully") {
			t.Fatalf("tutor response = %q", message)
		}
	})

	t.Run("rejects malformed command", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &commandRescheduleRepositoryStub{}
		bot.RescheduleLessonHandler(
			context.Background(),
			service.NewLessonRescheduleService(repository),
			nil,
			config.Config{TimeZone: time.UTC},
			commandHandlerAdminID,
		)
		if err := bot.Trigger(
			"/reschedule_lesson",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/reschedule_lesson", "")),
		); err != nil {
			t.Fatalf("trigger malformed reschedule: %v", err)
		}
		if message := sentText(t, calls()[0]); !strings.HasPrefix(message, "Usage:") {
			t.Fatalf("response = %q, want usage hint", message)
		}
		if repository.updated.ID != 0 {
			t.Fatal("repository called for malformed command")
		}
	})
}

func TestWeekLessonsHandlerQueriesSevenDays(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	repository := &commandLessonRepositoryStub{}
	bot.WeekLessonsHandler(
		context.Background(),
		service.NewLessonService(repository),
		config.Config{TimeZone: time.UTC},
		commandHandlerAdminID,
	)

	before := time.Now().UTC()
	err := bot.Trigger(
		"/week",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/week", "")),
	)
	after := time.Now().UTC()
	if err != nil {
		t.Fatalf("trigger /week: %v", err)
	}
	if repository.getCalls != 1 {
		t.Fatalf("GetLessonsByPeriod calls = %d, want 1", repository.getCalls)
	}
	if repository.to.Sub(repository.from) != 7*24*time.Hour {
		t.Fatalf("weekly range = %s, want 7 days", repository.to.Sub(repository.from))
	}
	if repository.from.Hour() != 0 || repository.from.Minute() != 0 || repository.from.Second() != 0 {
		t.Fatalf("weekly range does not start at midnight: %v", repository.from)
	}
	if repository.from.Before(before.Add(-24*time.Hour)) || repository.from.After(after) {
		t.Fatalf("weekly range start %v is outside today's UTC date", repository.from)
	}
	if len(calls()) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(calls()))
	}
}

type writtenSubmissionRepositoryStub struct {
	homework domain.Homework
	submittedText string
}

func (s *writtenSubmissionRepositoryStub) CreateHomework(context.Context, domain.Homework) (domain.Homework, error) {
	return domain.Homework{}, nil
}
func (s *writtenSubmissionRepositoryStub) GetHomeworkByID(_ context.Context, id int64) (domain.Homework, error) {
	if s.homework.ID != id { return domain.Homework{}, domain.ErrNotFound }
	return s.homework, nil
}
func (s *writtenSubmissionRepositoryStub) GetHomeworksByStudentID(context.Context, int64) ([]domain.Homework, error) {
	return []domain.Homework{s.homework}, nil
}
func (s *writtenSubmissionRepositoryStub) SubmitHomework(context.Context, int64, int64, int64) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}
func (s *writtenSubmissionRepositoryStub) SubmitHomeworkWithText(_ context.Context, homeworkID, studentID, version int64, answer string) (domain.Homework, error) {
	if s.homework.ID != homeworkID || s.homework.StudentID != studentID ||
		s.homework.Version != version || s.homework.Status != domain.HomeworkStatusPending {
		return domain.Homework{}, domain.ErrConflict
	}
	s.submittedText = answer
	s.homework.SubmissionText = answer
	s.homework.Status = domain.HomeworkStatusSubmitted
	s.homework.Version++
	now := time.Now()
	s.homework.SubmittedAt = &now
	return s.homework, nil
}
func (s *writtenSubmissionRepositoryStub) ReviewHomework(context.Context, int64, int64) (domain.Homework, error) {
	return domain.Homework{}, nil
}
func (s *writtenSubmissionRepositoryStub) UpdateHomework(context.Context, domain.Homework) (domain.Homework, error) {
	return domain.Homework{}, nil
}
func (s *writtenSubmissionRepositoryStub) DeleteHomework(context.Context, int64, int64) error {
	return nil
}

func TestSubmitHomeworkAnswerCommandHandler(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const studentTelegramID int64 = 9301
	const studentID int64 = 51
	studentService := service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{ID: studentID, TelegramID: studentTelegramID, Name: "Alex", IsActive: true},
	})
	repository := &writtenSubmissionRepositoryStub{
		homework: domain.Homework{
			ID: 77, StudentID: studentID, Version: 1,
			Title: "Unit 5", Status: domain.HomeworkStatusPending,
		},
	}
	homeworkService := service.NewHomeworkService(repository)
	bot.SubmitHomeworkAnswerHandler(context.Background(), studentService, homeworkService, commandHandlerAdminID)

	answer := "I went to school yesterday."
	err := bot.Trigger(
		"/submit_homework",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(studentTelegramID, "/submit_homework 77 "+answer, "77 "+answer)),
	)
	if err != nil {
		t.Fatalf("submit answer command returned error: %v", err)
	}
	if repository.submittedText != answer {
		t.Fatalf("stored answer = %q, want %q", repository.submittedText, answer)
	}
	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want tutor notification and student confirmation", len(got))
	}
	if message := sentText(t, got[0]); !strings.Contains(message, "written answer") || !strings.Contains(message, "Unit 5") {
		t.Errorf("tutor notification = %q", message)
	}
	if _, ok := got[0].params["reply_markup"]; !ok {
		t.Error("tutor notification does not include the view-answer button")
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "submitted successfully") {
		t.Errorf("student confirmation = %q", message)
	}
}

func TestSubmitHomeworkAnswerHandlerRejectsAnotherStudentsHomework(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const studentTelegramID int64 = 9302
	studentService := service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{ID: 52, TelegramID: studentTelegramID, Name: "Alex", IsActive: true},
	})
	repository := &writtenSubmissionRepositoryStub{
		homework: domain.Homework{ID: 77, StudentID: 51, Version: 1, Status: domain.HomeworkStatusPending},
	}
	bot.SubmitHomeworkAnswerHandler(
		context.Background(), studentService, service.NewHomeworkService(repository), commandHandlerAdminID,
	)

	err := bot.Trigger(
		"/submit_homework",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(studentTelegramID, "/submit_homework 77 My answer", "77 My answer")),
	)
	if err != nil {
		t.Fatalf("submit answer command returned error: %v", err)
	}
	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if repository.submittedText != "" {
		t.Fatal("homework belonging to another student must not be submitted")
	}
	if repository.submittedText != "" {
		t.Fatal("homework belonging to another student must not be submitted")
	}
}

func TestHelpHandlerShowsTutorCommands(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	bot.HelpHandler(context.Background(), nil, commandHandlerAdminID)
	if err := bot.Trigger(
		"/help",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID, "/help", "")),
	); err != nil {
		t.Fatalf("trigger tutor /help: %v", err)
	}
	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	message := sentText(t, got[0])
	for _, want := range []string{"/create_lesson", "/create_homework", "/stats", "/cancel"} {
		if !strings.Contains(message, want) {
			t.Errorf("help message = %q, want it to contain %q", message, want)
		}
	}
}

func TestHelpHandlerShowsStudentCommands(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const studentTelegramID int64 = 9303
	studentService := service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{ID: 53, TelegramID: studentTelegramID, Name: "Alex", IsActive: true},
	})
	bot.HelpHandler(context.Background(), studentService, commandHandlerAdminID)
	if err := bot.Trigger(
		"/help",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(studentTelegramID, "/help", "")),
	); err != nil {
		t.Fatalf("trigger student /help: %v", err)
	}
	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	message := sentText(t, got[0])
	for _, want := range []string{"/start", "/submit_homework", "My progress"} {
		if !strings.Contains(message, want) {
			t.Errorf("help message = %q, want it to contain %q", message, want)
		}
	}
}
