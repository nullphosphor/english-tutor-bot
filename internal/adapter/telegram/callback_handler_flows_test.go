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

func registerCallbackHandlerWithAllDependenciesForTest(
	bot *Bot,
	lessonManager *LessonCreationManager,
	lessonService *service.LessonService,
	studentService *service.StudentService,
	inviteService *service.StudentInviteService,
	inviteManager *StudentInviteCreationManager,
	homeworkManager *HomeworkCreationManager,
	homeworkService *service.HomeworkService,
	cfg config.Config,
	adminID int64,
) {
	bot.CallbackHandler(
		context.Background(),
		lessonManager,
		lessonService,
		studentService,
		inviteService,
		inviteManager,
		homeworkManager,
		homeworkService,
		cfg,
		adminID,
	)
}

func callbackConfigForTest() config.Config {
	return config.Config{TimeZone: time.UTC}
}

func triggerCallbackForTest(t *testing.T, bot *Bot, update tele.Update) error {
	t.Helper()
	return bot.Trigger(tele.OnCallback, tele.NewContext(bot.Bot, update))
}

type callbackFlowLessonRepositoryStub struct {
	lesson             domain.Lesson
	createdLesson      domain.Lesson
	updatedLesson      domain.Lesson
	lessons            []domain.Lesson
	upcomingLessons    []domain.Lesson
	lessonCount        int64
	getLessonErr       error
	createLessonErr    error
	updateLessonErr    error
	getLessonsErr      error
	getUpcomingErr     error
	countLessonsErr    error
	getLessonCalls     int
	createLessonCalls  int
	updateLessonCalls int
	getLessonsCalls    int
	getUpcomingCalls   int
	countLessonsCalls  int
	gotLessonID        int64
	gotStudentID       int64
	gotFrom            time.Time
	gotTo              time.Time
	gotNow             time.Time
}

func (s *callbackFlowLessonRepositoryStub) CreateLesson(_ context.Context, lesson domain.Lesson) (domain.Lesson, error) {
	s.createLessonCalls++
	if s.createLessonErr != nil {
		return domain.Lesson{}, s.createLessonErr
	}
	if s.createdLesson.ID != 0 {
		return s.createdLesson, nil
	}
	return lesson, nil
}

func (s *callbackFlowLessonRepositoryStub) GetLessonByID(_ context.Context, id int64) (domain.Lesson, error) {
	s.getLessonCalls++
	s.gotLessonID = id
	if s.getLessonErr != nil {
		return domain.Lesson{}, s.getLessonErr
	}
	return s.lesson, nil
}

func (s *callbackFlowLessonRepositoryStub) GetLessonsByPeriod(_ context.Context, from, to time.Time) ([]domain.Lesson, error) {
	s.getLessonsCalls++
	s.gotFrom = from
	s.gotTo = to
	return s.lessons, s.getLessonsErr
}

func (s *callbackFlowLessonRepositoryStub) GetStudentLessonsByPeriod(_ context.Context, studentID int64, from, to time.Time) ([]domain.Lesson, error) {
	s.gotStudentID = studentID
	s.gotFrom = from
	s.gotTo = to
	return nil, nil
}

func (s *callbackFlowLessonRepositoryStub) CountStudentLessons(_ context.Context, studentID int64) (int64, error) {
	s.countLessonsCalls++
	s.gotStudentID = studentID
	return s.lessonCount, s.countLessonsErr
}

func (s *callbackFlowLessonRepositoryStub) GetUpcomingStudentLessons(_ context.Context, studentID int64, now time.Time) ([]domain.Lesson, error) {
	s.getUpcomingCalls++
	s.gotStudentID = studentID
	s.gotNow = now
	return s.upcomingLessons, s.getUpcomingErr
}

func (s *callbackFlowLessonRepositoryStub) UpdateLesson(_ context.Context, lesson domain.Lesson) (domain.Lesson, error) {
	s.updateLessonCalls++
	if s.updateLessonErr != nil {
		return domain.Lesson{}, s.updateLessonErr
	}
	if s.updatedLesson.ID != 0 {
		return s.updatedLesson, nil
	}
	return lesson, nil
}

type callbackFlowHomeworkRepositoryStub struct {
	homework            domain.Homework
	createdHomework     domain.Homework
	updatedHomework     domain.Homework
	homeworks           []domain.Homework
	getHomeworkErr      error
	getHomeworksErr     error
	createHomeworkErr   error
	updateHomeworkErr   error
	deleteHomeworkErr   error
	getHomeworkCalls    int
	getHomeworksCalls   int
	createHomeworkCalls int
	updateHomeworkCalls int
	deleteHomeworkCalls int
	gotHomeworkID       int64
	gotStudentID        int64
	gotVersion          int64
	gotUpdatedHomework  domain.Homework
}

func (s *callbackFlowHomeworkRepositoryStub) CreateHomework(_ context.Context, homework domain.Homework) (domain.Homework, error) {
	s.createHomeworkCalls++
	if s.createHomeworkErr != nil {
		return domain.Homework{}, s.createHomeworkErr
	}
	if s.createdHomework.ID != 0 {
		return s.createdHomework, nil
	}
	return homework, nil
}

func (s *callbackFlowHomeworkRepositoryStub) GetHomeworkByID(_ context.Context, homeworkID int64) (domain.Homework, error) {
	s.getHomeworkCalls++
	s.gotHomeworkID = homeworkID
	if s.getHomeworkErr != nil {
		return domain.Homework{}, s.getHomeworkErr
	}
	return s.homework, nil
}

func (s *callbackFlowHomeworkRepositoryStub) GetHomeworksByStudentID(_ context.Context, studentID int64) ([]domain.Homework, error) {
	s.getHomeworksCalls++
	s.gotStudentID = studentID
	return s.homeworks, s.getHomeworksErr
}

func (s *callbackFlowHomeworkRepositoryStub) SubmitHomework(_ context.Context, _, _, _ int64) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *callbackFlowHomeworkRepositoryStub) SubmitHomeworkWithText(
	ctx context.Context, homeworkID, studentID, version int64, submissionText string,
) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *callbackFlowHomeworkRepositoryStub) ReviewHomework(_ context.Context, _, _ int64) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *callbackFlowHomeworkRepositoryStub) UpdateHomework(_ context.Context, homework domain.Homework) (domain.Homework, error) {
	s.updateHomeworkCalls++
	s.gotUpdatedHomework = homework
	if s.updateHomeworkErr != nil {
		return domain.Homework{}, s.updateHomeworkErr
	}
	if s.updatedHomework.ID != 0 {
		return s.updatedHomework, nil
	}
	return homework, nil
}

func (s *callbackFlowHomeworkRepositoryStub) DeleteHomework(_ context.Context, homeworkID, version int64) error {
	s.deleteHomeworkCalls++
	s.gotHomeworkID = homeworkID
	s.gotVersion = version
	return s.deleteHomeworkErr
}

type callbackFlowInviteRepositoryStub struct {
	student        domain.Student
	invite         domain.StudentInvite
	pendingInvites []domain.StudentInvite
	approveErr     error
	rejectErr      error
	approveCalls   int
	rejectCalls    int
	gotInviteID    int64
}

func (s *callbackFlowInviteRepositoryStub) CreateInvite(_ context.Context, invite domain.StudentInvite) (domain.StudentInvite, error) {
	return invite, nil
}
func (s *callbackFlowInviteRepositoryStub) RequestRegistration(context.Context, string, int64) (domain.StudentInvite, error) {
	return s.invite, nil
}
func (s *callbackFlowInviteRepositoryStub) GetPendingInvites(context.Context) ([]domain.StudentInvite, error) {
	return s.pendingInvites, nil
}
func (s *callbackFlowInviteRepositoryStub) ApproveInvite(_ context.Context, inviteID int64) (domain.Student, error) {
	s.approveCalls++
	s.gotInviteID = inviteID
	return s.student, s.approveErr
}
func (s *callbackFlowInviteRepositoryStub) RejectInvite(_ context.Context, inviteID int64) (domain.StudentInvite, error) {
	s.rejectCalls++
	s.gotInviteID = inviteID
	return s.invite, s.rejectErr
}

func activeStudentServiceForCallbackFlowTest(telegramID, studentID int64) *service.StudentService {
	return service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{ID: studentID, TelegramID: telegramID, Name: "Alice", IsActive: true},
	})
}

func TestCallbackHandlerStudentMyLessons(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 300
	const studentID int64 = 77

	lessonRepo := &callbackFlowLessonRepositoryStub{
		lessonCount: 9,
		upcomingLessons: []domain.Lesson{{
			ID: 10, StudentID: studentID,
			DateTime: time.Date(2027, 2, 10, 12, 30, 0, 0, time.UTC),
			Platform: "Zoom", URL: "https://zoom.us/j/123", Status: domain.LessonStatusScheduled,
		}},
	}
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, service.NewLessonService(lessonRepo),
		activeStudentServiceForCallbackFlowTest(studentTelegramID, studentID),
		nil, nil, nil, nil, callbackConfigForTest(), adminID,
	)

	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(studentTelegramID, "Alice", "my_lesson")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	if lessonRepo.countLessonsCalls != 1 || lessonRepo.getUpcomingCalls != 1 {
		t.Fatalf("lesson calls: count=%d upcoming=%d, want 1 each", lessonRepo.countLessonsCalls, lessonRepo.getUpcomingCalls)
	}
	if lessonRepo.gotStudentID != studentID {
		t.Errorf("student ID = %d, want %d", lessonRepo.gotStudentID, studentID)
	}
	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	message := sentText(t, got[1])
	for _, want := range []string{"My lessons", "Total lessons: 9", "Upcoming lessons", "Platform: Zoom", "URL: https://zoom.us/j/123"} {
		if !strings.Contains(message, want) {
			t.Errorf("message = %q, want it to contain %q", message, want)
		}
	}
}

func TestCallbackHandlerStudentMyLessonsReturnsServiceErrors(t *testing.T) {
	tests := []struct {
		name      string
		repo      *callbackFlowLessonRepositoryStub
		wantError string
		wantUpcoming bool
	}{
		{name: "count error", repo: &callbackFlowLessonRepositoryStub{countLessonsErr: errors.New("count failed")}, wantError: "count failed"},
		{name: "upcoming lessons error", repo: &callbackFlowLessonRepositoryStub{lessonCount: 3, getUpcomingErr: errors.New("upcoming failed")}, wantError: "upcoming failed", wantUpcoming: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			const studentTelegramID int64 = 301
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, service.NewLessonService(tt.repo),
				activeStudentServiceForCallbackFlowTest(studentTelegramID, 78),
				nil, nil, nil, nil, callbackConfigForTest(), adminID,
			)
			err := triggerCallbackForTest(t, bot, newCallbackUpdate(studentTelegramID, "Alice", "my_lesson"))
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error = %v, want error containing %q", err, tt.wantError)
			}
			if tt.repo.countLessonsCalls != 1 {
				t.Errorf("CountStudentLessons calls = %d, want 1", tt.repo.countLessonsCalls)
			}
			if tt.wantUpcoming && tt.repo.getUpcomingCalls != 1 {
				t.Errorf("GetUpcomingStudentLessons calls = %d, want 1", tt.repo.getUpcomingCalls)
			}
			if got := calls(); len(got) != 1 {
				t.Fatalf("Telegram API calls = %d, want 1", len(got))
			}
		})
	}
}

func TestCallbackHandlerAdminTodayLessons(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	lessonRepo := &callbackFlowLessonRepositoryStub{
		lessons: []domain.Lesson{{
			ID: 5, StudentID: 42, DateTime: time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC),
			Platform: "Zoom", URL: "https://zoom.us/j/456", Status: domain.LessonStatusScheduled,
		}},
	}
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, service.NewLessonService(lessonRepo), nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
	)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "today_lessons")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	if lessonRepo.getLessonsCalls != 1 || !lessonRepo.gotTo.After(lessonRepo.gotFrom) {
		t.Errorf("GetLessonsByPeriod calls=%d, from=%v, to=%v", lessonRepo.getLessonsCalls, lessonRepo.gotFrom, lessonRepo.gotTo)
	}
	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	message := sentText(t, got[1])
	for _, want := range []string{"There are your lessons today:", "Student ID: 42", "Status: scheduled"} {
		if !strings.Contains(message, want) {
			t.Errorf("message = %q, want it to contain %q", message, want)
		}
	}
}

func TestCallbackHandlerAdminTodayLessonsReturnsRepositoryError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	repositoryErr := errors.New("today lessons query failed")
	lessonRepo := &callbackFlowLessonRepositoryStub{getLessonsErr: repositoryErr}
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, service.NewLessonService(lessonRepo), nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
	)
	err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "today_lessons"))
	if err == nil || !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want wrapped repository error", err)
	}
	if lessonRepo.getLessonsCalls != 1 {
		t.Errorf("GetLessonsByPeriod calls = %d, want 1", lessonRepo.getLessonsCalls)
	}
	if got := calls(); len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
}

func TestCallbackHandlerAdminAddStudentStartsInvitation(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	inviteManager := NewStudentInviteCreationManager()
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, NewLessonCreationManager(), nil, nil, nil, inviteManager, NewHomeworkCreationManager(), nil, callbackConfigForTest(), adminID,
	)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "add_student")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	if !inviteManager.IsActive(adminID) {
		t.Fatal("student invitation manager is not active after add_student")
	}
	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	if message := sentText(t, got[1]); message != "Please enter a student name" {
		t.Errorf("message = %q, want invitation prompt", message)
	}
	if _, ok := got[1].params["reply_markup"]; !ok {
		t.Error("invitation prompt does not contain cancel keyboard")
	}
}

func TestCallbackHandlerAdminAddStudentBlocksActiveOperations(t *testing.T) {
	tests := []struct {
		name string
		setup func(int64, *LessonCreationManager, *StudentInviteCreationManager, *HomeworkCreationManager)
		want string
	}{
		{
			name: "homework creation",
			setup: func(id int64, _ *LessonCreationManager, _ *StudentInviteCreationManager, homework *HomeworkCreationManager) { homework.Start(id) },
			want: "You must first complete or cancel the creation of your homework.",
		},
		{
			name: "lesson creation",
			setup: func(id int64, lesson *LessonCreationManager, _ *StudentInviteCreationManager, _ *HomeworkCreationManager) { lesson.Start(id) },
			want: "You must first complete or cancel the creation of your lesson.",
		},
		{
			name: "invitation already active",
			setup: func(id int64, _ *LessonCreationManager, invite *StudentInviteCreationManager, _ *HomeworkCreationManager) { invite.Start(id) },
			want: "You are already creating a student invitation. Please complete or cancel it first.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			lessonManager := NewLessonCreationManager()
			inviteManager := NewStudentInviteCreationManager()
			homeworkManager := NewHomeworkCreationManager()
			tt.setup(adminID, lessonManager, inviteManager, homeworkManager)
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, lessonManager, nil, nil, nil, inviteManager, homeworkManager, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "add_student")); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			got := calls()
			if len(got) != 2 {
				t.Fatalf("Telegram API calls = %d, want 2", len(got))
			}
			if message := sentText(t, got[1]); message != tt.want {
				t.Errorf("message = %q, want %q", message, tt.want)
			}
		})
	}
}

func TestCallbackHandlerAdminInviteCancel(t *testing.T) {
	tests := []struct {
		name string
		active bool
		want string
		method string
	}{
		{name: "no active invitation", want: "There is no active student invitation to cancel.", method: "sendMessage"},
		{name: "cancel active invitation", active: true, want: "Student invitation creation was cancelled.", method: "editMessageText"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewStudentInviteCreationManager()
			if tt.active { manager.Start(adminID) }
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, nil, nil, nil, manager, nil, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "invite_cancel")); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			if manager.IsActive(adminID) {
				t.Error("invitation manager remains active")
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if got[1].method != tt.method { t.Errorf("API method = %q, want %q", got[1].method, tt.method) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminCreateLessonStartsDialog(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	lessonManager := NewLessonCreationManager()
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, lessonManager, nil, nil, nil, NewStudentInviteCreationManager(), NewHomeworkCreationManager(), nil, callbackConfigForTest(), adminID,
	)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "create_lesson")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	state, err := lessonManager.GetState(adminID)
	if err != nil { t.Fatalf("GetState: %v", err) }
	if state.Step != LessonStepWaitingStudentID { t.Errorf("step = %q, want %q", state.Step, LessonStepWaitingStudentID) }
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	if message := sentText(t, got[1]); message != "Please enter the student's Telegram ID." {
		t.Errorf("message = %q", message)
	}
}

func TestCallbackHandlerAdminCreateLessonBlocksActiveOperations(t *testing.T) {
	tests := []struct {
		name string
		setup func(int64, *LessonCreationManager, *StudentInviteCreationManager, *HomeworkCreationManager)
		want string
	}{
		{
			name: "homework active",
			setup: func(id int64, _ *LessonCreationManager, _ *StudentInviteCreationManager, homework *HomeworkCreationManager) { homework.Start(id) },
			want: "You must first complete or cancel the creation of your homework.",
		},
		{
			name: "invitation active",
			setup: func(id int64, _ *LessonCreationManager, invite *StudentInviteCreationManager, _ *HomeworkCreationManager) { invite.Start(id) },
			want: "You must first complete or cancel the student invitation creation.",
		},
		{
			name: "lesson already active",
			setup: func(id int64, lesson *LessonCreationManager, _ *StudentInviteCreationManager, _ *HomeworkCreationManager) { lesson.Start(id) },
			want: "You are already creating a lesson. Please complete or cancel it first.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			lessonManager := NewLessonCreationManager()
			inviteManager := NewStudentInviteCreationManager()
			homeworkManager := NewHomeworkCreationManager()
			tt.setup(adminID, lessonManager, inviteManager, homeworkManager)
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, lessonManager, nil, nil, nil, inviteManager, homeworkManager, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "create_lesson")); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminLessonPlatform(t *testing.T) {
	tests := []struct {
		name string
		payload string
		prepare bool
		want string
		wantStep LessonCreationStep
	}{
		{name: "valid platform", payload: "Zoom", prepare: true, want: "Please enter the meeting URL.", wantStep: LessonStepWaitingURL},
		{name: "invalid platform", payload: "Teams", prepare: true, want: "Invalid platform"},
		{name: "valid platform without active lesson flow", payload: "Google Meet", want: "Please start by running /create_lesson."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewLessonCreationManager()
			if tt.prepare {
				manager.Start(adminID)
				if err := manager.UpdateState(adminID, 42, LessonStepWaitingDate); err != nil { t.Fatal(err) }
				if err := manager.UpdateDate(adminID, time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC), LessonStepWaitingPlatform); err != nil { t.Fatal(err) }
			}
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, manager, nil, nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "lesson_platform|"+tt.payload)); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			if tt.wantStep != "" {
				state, err := manager.GetState(adminID)
				if err != nil { t.Fatalf("GetState: %v", err) }
				if state.Step != tt.wantStep || state.Platform != tt.payload {
					t.Errorf("state = %#v, want step %q and platform %q", state, tt.wantStep, tt.payload)
				}
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminCreateHomeworkStartsDialog(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	homeworkManager := NewHomeworkCreationManager()
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, NewLessonCreationManager(), nil, nil, nil, NewStudentInviteCreationManager(), homeworkManager, nil, callbackConfigForTest(), adminID,
	)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "create_homework")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	state, err := homeworkManager.GetState(adminID)
	if err != nil { t.Fatalf("GetState: %v", err) }
	if state.Step != HomeworkStepWaitingStudentID { t.Errorf("step = %q, want %q", state.Step, HomeworkStepWaitingStudentID) }
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	if message := sentText(t, got[1]); message != "Please enter the student's Telegram ID." {
		t.Errorf("message = %q", message)
	}
}

func TestCallbackHandlerAdminCreateHomeworkBlocksActiveOperations(t *testing.T) {
	tests := []struct {
		name string
		setup func(int64, *LessonCreationManager, *StudentInviteCreationManager, *HomeworkCreationManager)
		want string
	}{
		{
			name: "lesson active",
			setup: func(id int64, lesson *LessonCreationManager, _ *StudentInviteCreationManager, _ *HomeworkCreationManager) { lesson.Start(id) },
			want: "You must first complete or cancel the creation of your lesson.",
		},
		{
			name: "homework already active",
			setup: func(id int64, _ *LessonCreationManager, _ *StudentInviteCreationManager, homework *HomeworkCreationManager) { homework.Start(id) },
			want: "You are already creating homework. Please complete or cancel it first.",
		},
		{
			name: "invitation active",
			setup: func(id int64, _ *LessonCreationManager, invite *StudentInviteCreationManager, _ *HomeworkCreationManager) { invite.Start(id) },
			want: "You must first complete or cancel the student invitation creation.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			lessonManager := NewLessonCreationManager()
			inviteManager := NewStudentInviteCreationManager()
			homeworkManager := NewHomeworkCreationManager()
			tt.setup(adminID, lessonManager, inviteManager, homeworkManager)
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, lessonManager, nil, nil, nil, inviteManager, homeworkManager, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "create_homework")); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminLessonCancel(t *testing.T) {
	tests := []struct {
		name string
		prepare func(*testing.T, *LessonCreationManager, int64)
		want string
		method string
	}{
		{name: "missing dialog", want: "Please start by running /create_lesson.", method: "sendMessage"},
		{
			name: "cancel active dialog",
			prepare: func(_ *testing.T, manager *LessonCreationManager, id int64) { manager.Start(id) },
			want: "The lesson creation was cancelled.", method: "editMessageText",
		},
		{
			name: "cannot cancel while creating",
			prepare: func(t *testing.T, manager *LessonCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateState(id, 42, LessonStepWaitingDate); err != nil { t.Fatal(err) }
				if err := manager.UpdateDate(id, time.Now(), LessonStepWaitingPlatform); err != nil { t.Fatal(err) }
				if err := manager.UpdatePlatform(id, "Zoom", LessonStepWaitingURL); err != nil { t.Fatal(err) }
				if err := manager.UpdateURL(id, "https://zoom.us/j/123", LessonStepWaitingConfirm); err != nil { t.Fatal(err) }
				if _, err := manager.BeginCreation(id); err != nil { t.Fatal(err) }
			},
			want: "invalid step", method: "sendMessage",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewLessonCreationManager()
			if tt.prepare != nil { tt.prepare(t, manager, adminID) }
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, manager, nil, nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "lesson_cancel")); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if got[1].method != tt.method { t.Errorf("API method = %q, want %q", got[1].method, tt.method) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminHomeworkCancel(t *testing.T) {
	tests := []struct {
		name string
		prepare func(*testing.T, *HomeworkCreationManager, int64)
		want string
		method string
	}{
		{name: "missing dialog", want: "There is no active homework operation to cancel.", method: "sendMessage"},
		{
			name: "cancel creation",
			prepare: func(_ *testing.T, manager *HomeworkCreationManager, id int64) { manager.Start(id) },
			want: "The homework creation was cancelled.", method: "editMessageText",
		},
		{
			name: "cancel editing",
			prepare: func(_ *testing.T, manager *HomeworkCreationManager, id int64) {
				manager.StartEdit(id, domain.Homework{ID: 7, StudentID: 42, Version: 2, Title: "Unit 1", Description: "Complete exercises"})
			},
			want: "Homework editing was cancelled.", method: "editMessageText",
		},
		{
			name: "cannot cancel while processing",
			prepare: func(t *testing.T, manager *HomeworkCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateStudentID(id, 42); err != nil { t.Fatal(err) }
				if err := manager.UpdateTitle(id, "Unit 1"); err != nil { t.Fatal(err) }
				if err := manager.UpdateDescription(id, "Complete exercises"); err != nil { t.Fatal(err) }
				if err := manager.UpdateDueAt(id, nil); err != nil { t.Fatal(err) }
				if _, err := manager.BeginCreation(id); err != nil { t.Fatal(err) }
			},
			want: "This homework operation is already being processed and cannot be cancelled.", method: "sendMessage",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewHomeworkCreationManager()
			if tt.prepare != nil { tt.prepare(t, manager, adminID) }
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, nil, nil, nil, nil, manager, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_cancel")); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if got[1].method != tt.method { t.Errorf("API method = %q, want %q", got[1].method, tt.method) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminConfirmLessonCreation(t *testing.T) {
	tests := []struct {
		name string
		prepare func(*testing.T, *LessonCreationManager, int64)
		repo *callbackFlowLessonRepositoryStub
		wantMessage string
		wantErr bool
	}{
		{
			name: "create lesson successfully",
			prepare: func(t *testing.T, manager *LessonCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateState(id, 42, LessonStepWaitingDate); err != nil { t.Fatal(err) }
				if err := manager.UpdateDate(id, time.Date(2027, 2, 10, 12, 30, 0, 0, time.UTC), LessonStepWaitingPlatform); err != nil { t.Fatal(err) }
				if err := manager.UpdatePlatform(id, "Zoom", LessonStepWaitingURL); err != nil { t.Fatal(err) }
				if err := manager.UpdateURL(id, "https://zoom.us/j/123", LessonStepWaitingConfirm); err != nil { t.Fatal(err) }
			},
			wantMessage: "The lesson was successfully created",
		},
		{
			name: "duplicate lesson",
			prepare: func(t *testing.T, manager *LessonCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateState(id, 42, LessonStepWaitingDate); err != nil { t.Fatal(err) }
				if err := manager.UpdateDate(id, time.Date(2027, 2, 10, 12, 30, 0, 0, time.UTC), LessonStepWaitingPlatform); err != nil { t.Fatal(err) }
				if err := manager.UpdatePlatform(id, "Zoom", LessonStepWaitingURL); err != nil { t.Fatal(err) }
				if err := manager.UpdateURL(id, "https://zoom.us/j/123", LessonStepWaitingConfirm); err != nil { t.Fatal(err) }
			},
			repo: &callbackFlowLessonRepositoryStub{createLessonErr: domain.ErrDuplicateLesson},
			wantMessage: "You already have an active lesson scheduled for this student at this time.",
		},
		{name: "missing dialog", wantMessage: "Please start by running /create_lesson."},
		{
			name: "dialog not ready",
			prepare: func(_ *testing.T, manager *LessonCreationManager, id int64) { manager.Start(id) },
			wantMessage: "This lesson is no longer awaiting confirmation.",
		},
		{
			name: "repository error",
			prepare: func(t *testing.T, manager *LessonCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateState(id, 42, LessonStepWaitingDate); err != nil { t.Fatal(err) }
				if err := manager.UpdateDate(id, time.Date(2027, 2, 10, 12, 30, 0, 0, time.UTC), LessonStepWaitingPlatform); err != nil { t.Fatal(err) }
				if err := manager.UpdatePlatform(id, "Zoom", LessonStepWaitingURL); err != nil { t.Fatal(err) }
				if err := manager.UpdateURL(id, "https://zoom.us/j/123", LessonStepWaitingConfirm); err != nil { t.Fatal(err) }
			},
			repo: &callbackFlowLessonRepositoryStub{createLessonErr: errors.New("insert failed")},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewLessonCreationManager()
			if tt.prepare != nil { tt.prepare(t, manager, adminID) }
			repo := tt.repo
			if repo == nil { repo = &callbackFlowLessonRepositoryStub{} }
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, manager, service.NewLessonService(repo), nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
			)
			err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "lesson_confirm"))
			if tt.wantErr {
				if err == nil { t.Fatal("expected error, got nil") }
				if len(calls()) != 1 { t.Fatalf("Telegram API calls = %d, want 1", len(calls())) }
				state, stateErr := manager.GetState(adminID)
				if stateErr != nil || state.Step != LessonStepWaitingConfirm {
					t.Errorf("state after failed create = %#v, err=%v; want confirmation state", state, stateErr)
				}
				return
			}
			if err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); !strings.Contains(message, tt.wantMessage) {
				t.Errorf("message = %q, want it to contain %q", message, tt.wantMessage)
			}
			if tt.name == "create lesson successfully" {
				if _, stateErr := manager.GetState(adminID); !errors.Is(stateErr, ErrDialogNotFound) {
					t.Errorf("dialog after success error = %v, want ErrDialogNotFound", stateErr)
				}
			}
		})
	}
}

func TestCallbackHandlerAdminConfirmHomeworkCreation(t *testing.T) {
	tests := []struct {
		name string
		prepare func(*testing.T, *HomeworkCreationManager, int64)
		repo *callbackFlowHomeworkRepositoryStub
		wantMessage string
		wantErr bool
	}{
		{
			name: "create homework successfully",
			prepare: func(t *testing.T, manager *HomeworkCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateStudentID(id, 42); err != nil { t.Fatal(err) }
				if err := manager.UpdateTitle(id, "Unit 1"); err != nil { t.Fatal(err) }
				if err := manager.UpdateDescription(id, "Complete exercises"); err != nil { t.Fatal(err) }
				if err := manager.UpdateDueAt(id, nil); err != nil { t.Fatal(err) }
			},
			wantMessage: "The homework was successfully created!",
		},
		{name: "missing dialog", wantMessage: "Please start by running /create_homework."},
		{
			name: "dialog not ready",
			prepare: func(_ *testing.T, manager *HomeworkCreationManager, id int64) { manager.Start(id) },
			wantMessage: "This homework is no longer awaiting confirmation.",
		},
		{
			name: "repository error",
			prepare: func(t *testing.T, manager *HomeworkCreationManager, id int64) {
				manager.Start(id)
				if err := manager.UpdateStudentID(id, 42); err != nil { t.Fatal(err) }
				if err := manager.UpdateTitle(id, "Unit 1"); err != nil { t.Fatal(err) }
				if err := manager.UpdateDescription(id, "Complete exercises"); err != nil { t.Fatal(err) }
				if err := manager.UpdateDueAt(id, nil); err != nil { t.Fatal(err) }
			},
			repo: &callbackFlowHomeworkRepositoryStub{createHomeworkErr: errors.New("insert failed")},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewHomeworkCreationManager()
			if tt.prepare != nil { tt.prepare(t, manager, adminID) }
			repo := tt.repo
			if repo == nil { repo = &callbackFlowHomeworkRepositoryStub{} }
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, nil, nil, nil, nil, manager, service.NewHomeworkService(repo), callbackConfigForTest(), adminID,
			)
			err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_confirm"))
			if tt.wantErr {
				if err == nil { t.Fatal("expected error, got nil") }
				if len(calls()) != 1 { t.Fatalf("Telegram API calls = %d, want 1", len(calls())) }
				state, stateErr := manager.GetState(adminID)
				if stateErr != nil || state.Step != HomeworkStepWaitingConfirm {
					t.Errorf("state after failure = %#v, err=%v; want confirmation state", state, stateErr)
				}
				return
			}
			if err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); !strings.Contains(message, tt.wantMessage) {
				t.Errorf("message = %q, want it to contain %q", message, tt.wantMessage)
			}
			if tt.name == "create homework successfully" {
				if _, stateErr := manager.GetState(adminID); !errors.Is(stateErr, ErrDialogNotFound) {
					t.Errorf("dialog after success error = %v, want ErrDialogNotFound", stateErr)
				}
			}
		})
	}
}

func TestCallbackHandlerAdminLessonConfirmationAndStatusCallbacks(t *testing.T) {
	tests := []struct {
		name string
		callback string
		lesson domain.Lesson
		getErr error
		updateErr error
		wantMessage string
	}{
		{
			name: "start lesson", callback: "start_confirm|15",
			lesson: domain.Lesson{ID: 15, StudentID: 42, DateTime: time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC), Platform: "Zoom", URL: "https://zoom.us/j/123", Status: domain.LessonStatusScheduled},
			wantMessage: "Enjoy your day off!",
		},
		{
			name: "finish lesson", callback: "finish_confirm|16",
			lesson: domain.Lesson{ID: 16, StudentID: 42, DateTime: time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC), Platform: "Zoom", URL: "https://zoom.us/j/123", Status: domain.LessonStatusInProgress},
			wantMessage: "Enjoy your day off!",
		},
		{
			name: "cancel lesson and refresh empty day", callback: "cancel_yes|17",
			lesson: domain.Lesson{ID: 17, StudentID: 42, DateTime: time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC), Platform: "Zoom", URL: "https://zoom.us/j/123", Status: domain.LessonStatusScheduled},
			wantMessage: "Enjoy your day off!",
		},
		{name: "start lesson not found", callback: "start_confirm|18", getErr: domain.ErrNotFound, wantMessage: "Lesson not found"},
		{name: "finish lesson invalid status", callback: "finish_confirm|19", lesson: domain.Lesson{ID: 19, Status: domain.LessonStatusScheduled}, wantMessage: "Cannot finish lesson in its current status"},
		{name: "cancel lesson conflict", callback: "cancel_yes|20", lesson: domain.Lesson{ID: 20, Status: domain.LessonStatusScheduled}, updateErr: domain.ErrConflict, wantMessage: "This lesson has changed or is no longer available."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			repo := &callbackFlowLessonRepositoryStub{lesson: tt.lesson, getLessonErr: tt.getErr, updateLessonErr: tt.updateErr}
			var studentService *service.StudentService
			if tt.callback == "cancel_yes|17" {
				studentService = activeStudentServiceForCallbackFlowTest(4200, 42)
			}
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, service.NewLessonService(repo), studentService, nil, nil, nil, nil, callbackConfigForTest(), adminID,
			)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", tt.callback)); err != nil {
				t.Fatalf("CallbackHandler returned error: %v", err)
			}
			got := calls()
			wantCalls := 2
			responseIndex := 1
			if tt.callback == "cancel_yes|17" {
				wantCalls = 3
				if message := sentText(t, got[1]); !strings.Contains(message, "lesson has been cancelled by your tutor") {
					t.Errorf("student cancellation notification = %q", message)
				}
				responseIndex = 2
			}
			if len(got) != wantCalls { t.Fatalf("Telegram API calls = %d, want %d", len(got), wantCalls) }
			if message := sentText(t, got[responseIndex]); !strings.Contains(message, tt.wantMessage) {
				t.Errorf("message = %q, want it to contain %q", message, tt.wantMessage)
			}
			if tt.getErr == nil && tt.wantMessage == "Enjoy your day off!" && repo.updateLessonCalls != 1 {
				t.Errorf("UpdateLesson calls = %d, want 1", repo.updateLessonCalls)
			}
		})
	}
}

func TestCallbackHandlerAdminLessonConfirmationRejectsInvalidIDs(t *testing.T) {
	for _, action := range []string{"start_confirm", "finish_confirm", "cancel_yes"} {
		for _, payload := range []string{"not-a-number", "0", "-2"} {
			t.Run(action+"/"+payload, func(t *testing.T) {
				bot, calls := newTelegramTestBot(t)
				const adminID int64 = 100
				repo := &callbackFlowLessonRepositoryStub{}
				registerCallbackHandlerWithAllDependenciesForTest(
					bot, nil, service.NewLessonService(repo), nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
				)
				if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", action+"|"+payload)); err != nil {
					t.Fatalf("CallbackHandler returned error: %v", err)
				}
				if repo.getLessonCalls != 0 { t.Errorf("GetLessonByID calls = %d, want 0", repo.getLessonCalls) }
				if got := calls(); len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			})
		}
	}
}

func TestCallbackHandlerAdminCancelLessonConfirmationAndDecline(t *testing.T) {
	t.Run("show confirmation", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		registerCallbackHandlerForTest(bot, nil, adminID)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "cancel_confirm|15")); err != nil {
			t.Fatalf("CallbackHandler returned error: %v", err)
		}
		got := calls()
		if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
		if message := sentText(t, got[1]); message != "Are you sure you want to cancel the lesson?" { t.Errorf("message = %q", message) }
		if _, ok := got[1].params["reply_markup"]; !ok { t.Error("confirmation does not contain inline keyboard") }
	})
	t.Run("decline cancellation and refresh", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		repo := &callbackFlowLessonRepositoryStub{}
		registerCallbackHandlerWithAllDependenciesForTest(
			bot, nil, service.NewLessonService(repo), nil, nil, nil, nil, nil, callbackConfigForTest(), adminID,
		)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "cancel_no|15")); err != nil {
			t.Fatalf("CallbackHandler returned error: %v", err)
		}
		if repo.getLessonsCalls != 1 { t.Errorf("GetLessonsByPeriod calls = %d, want 1", repo.getLessonsCalls) }
		got := calls()
		if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
		if message := sentText(t, got[1]); !strings.Contains(message, "Enjoy your day off!") { t.Errorf("message = %q", message) }
	})
}

func TestCallbackHandlerAdminStudentInviteApproveAndReject(t *testing.T) {
	t.Run("approve invitation", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		repo := &callbackFlowInviteRepositoryStub{student: domain.Student{ID: 12, TelegramID: 1200, Name: "Charlie", IsActive: true}}
		inviteService := service.NewStudentInviteService(repo)
		registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, inviteService, nil, nil, nil, callbackConfigForTest(), adminID)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "student_invite_approve|77")); err != nil {
			t.Fatalf("CallbackHandler returned error: %v", err)
		}
		if repo.approveCalls != 1 || repo.gotInviteID != 77 { t.Errorf("ApproveInvite calls=%d inviteID=%d, want 1 and 77", repo.approveCalls, repo.gotInviteID) }
		got := calls()
		if len(got) != 3 { t.Fatalf("Telegram API calls = %d, want 3 (callback answer, student notification, admin edit)", len(got)) }
		if message := sentText(t, got[1]); !strings.Contains(message, "registration request has been approved") {
			t.Errorf("student notification = %q", message)
		}
		for _, want := range []string{"The student has been successfully registered", "Telegram ID: 1200", "Student name: Charlie", "Active: true"} {
			if message := sentText(t, got[2]); !strings.Contains(message, want) { t.Errorf("message = %q, want it to contain %q", message, want) }
		}
	})
	t.Run("approve unavailable invitation", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		inviteService := service.NewStudentInviteService(&callbackFlowInviteRepositoryStub{approveErr: domain.ErrInviteUnavailable})
		registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, inviteService, nil, nil, nil, callbackConfigForTest(), adminID)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "student_invite_approve|77")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
		got := calls()
		if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
		if message := sentText(t, got[1]); !strings.Contains(message, "already been processed") { t.Errorf("message = %q", message) }
	})
	t.Run("approve duplicate student", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		inviteService := service.NewStudentInviteService(&callbackFlowInviteRepositoryStub{approveErr: domain.ErrAlreadyExists})
		registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, inviteService, nil, nil, nil, callbackConfigForTest(), adminID)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "student_invite_approve|77")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
		got := calls()
		if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
		if message := sentText(t, got[1]); message != "student with this Telegram ID already exists." { t.Errorf("message = %q", message) }
	})
	t.Run("reject invitation", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		requesterID := int64(1200)
		repo := &callbackFlowInviteRepositoryStub{invite: domain.StudentInvite{ID: 78, StudentName: "Charlie", RequesterTelegramID: &requesterID}}
		inviteService := service.NewStudentInviteService(repo)
		registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, inviteService, nil, nil, nil, callbackConfigForTest(), adminID)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "student_invite_reject|78")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
		if repo.rejectCalls != 1 || repo.gotInviteID != 78 { t.Errorf("RejectInvite calls=%d inviteID=%d, want 1 and 78", repo.rejectCalls, repo.gotInviteID) }
		got := calls()
		if len(got) != 3 { t.Fatalf("Telegram API calls = %d, want 3 (callback answer, student notification, admin edit)", len(got)) }
		if message := sentText(t, got[1]); !strings.Contains(message, "registration request was declined") {
			t.Errorf("student notification = %q", message)
		}
		message := sentText(t, got[2])
		if !strings.Contains(message, "Registration request rejected") || !strings.Contains(message, "Student name: Charlie") { t.Errorf("message = %q", message) }
	})
	t.Run("reject unavailable invitation", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		inviteService := service.NewStudentInviteService(&callbackFlowInviteRepositoryStub{rejectErr: domain.ErrInviteUnavailable})
		registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, inviteService, nil, nil, nil, callbackConfigForTest(), adminID)
		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "student_invite_reject|78")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
		got := calls()
		if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
		if message := sentText(t, got[1]); !strings.Contains(message, "already been processed") { t.Errorf("message = %q", message) }
	})
}

func TestCallbackHandlerAdminInviteCallbacksRejectInvalidIDs(t *testing.T) {
	actions := []string{"student_invite_approve", "student_invite_reject"}
	payloads := []struct{ value, want string }{
		{"nope", "Invalid invite ID. Please enter a valid numeric ID."},
		{"0", "Invite ID must be positive."},
		{"-1", "Invite ID must be positive."},
	}
	for _, action := range actions {
		for _, payload := range payloads {
			t.Run(action+"/"+payload.value, func(t *testing.T) {
				bot, calls := newTelegramTestBot(t)
				const adminID int64 = 100
				repo := &callbackFlowInviteRepositoryStub{}
				inviteService := service.NewStudentInviteService(repo)
				registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, inviteService, nil, nil, nil, callbackConfigForTest(), adminID)
				if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", action+"|"+payload.value)); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
				if repo.approveCalls != 0 || repo.rejectCalls != 0 { t.Error("invite repository was called for invalid ID") }
				got := calls()
				if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
				if message := sentText(t, got[1]); message != payload.want { t.Errorf("message = %q, want %q", message, payload.want) }
			})
		}
	}
}

func TestCallbackHandlerAdminHomeworkEditFieldActions(t *testing.T) {
	tests := []struct {
		action string
		step HomeworkCreationStep
		prompt string
	}{
		{"homework_edit_title", HomeworkStepWaitingTitle, "Please enter the new homework title."},
		{"homework_edit_description", HomeworkStepWaitingDescription, "Please enter the new homework description."},
		{"homework_edit_due", HomeworkStepWaitingDue, "Please enter the new homework deadline (DD-MM-YYYY HH:MM), or type skip."},
	}
	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewHomeworkCreationManager()
			manager.StartEdit(adminID, domain.Homework{ID: 7, StudentID: 42, Version: 2, Title: "Unit 1", Description: "Complete exercises"})
			registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, nil, nil, manager, nil, callbackConfigForTest(), adminID)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", tt.action)); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			state, err := manager.GetState(adminID)
			if err != nil { t.Fatalf("GetState: %v", err) }
			if state.Step != tt.step { t.Errorf("step = %q, want %q", state.Step, tt.step) }
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); message != tt.prompt { t.Errorf("message = %q, want %q", message, tt.prompt) }
		})
	}
}

func TestCallbackHandlerAdminHomeworkReviewChanges(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	dueAt := time.Date(2027, 2, 10, 13, 30, 0, 0, time.UTC)
	manager := NewHomeworkCreationManager()
	manager.StartEdit(adminID, domain.Homework{ID: 7, StudentID: 42, Version: 2, Title: "Unit 2", Description: "Complete exercises", DueAt: &dueAt})
	registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, nil, nil, manager, nil, callbackConfigForTest(), adminID)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_review_changes")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
	state, err := manager.GetState(adminID)
	if err != nil { t.Fatalf("GetState: %v", err) }
	if state.Step != HomeworkStepEditingConfirm { t.Errorf("step = %q, want %q", state.Step, HomeworkStepEditingConfirm) }
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	message := sentText(t, got[1])
	for _, want := range []string{"Please review the changes", "Title: Unit 2", "Description: Complete exercises", "Deadline: 10-02-2027 13:30"} {
		if !strings.Contains(message, want) { t.Errorf("message = %q, want it to contain %q", message, want) }
	}
}

func TestCallbackHandlerAdminHomeworkUpdateConfirm(t *testing.T) {
	tests := []struct {
		name string
		updateErr error
		wantMessage string
		wantErr bool
	}{
		{name: "update successfully", wantMessage: "Homework was successfully updated."},
		{name: "conflict refreshes list", updateErr: domain.ErrConflict, wantMessage: "This homework has changed or is no longer available."},
		{name: "repository error returns to confirmation", updateErr: errors.New("update failed"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			manager := NewHomeworkCreationManager()
			manager.StartEdit(adminID, domain.Homework{ID: 7, StudentID: 42, Version: 2, Title: "Unit 2", Description: "Complete exercises"})
			if err := manager.BeginEditConfirmation(adminID); err != nil { t.Fatal(err) }
			repo := &callbackFlowHomeworkRepositoryStub{
				updateHomeworkErr: tt.updateErr,
				homeworks: []domain.Homework{{ID: 7, StudentID: 42, Title: "Unit 2", Description: "Complete exercises", Version: 3}},
			}
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, nil, nil, nil, nil, manager, service.NewHomeworkService(repo), callbackConfigForTest(), adminID,
			)
			err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_update_confirm"))
			if tt.wantErr {
				if err == nil || !errors.Is(err, tt.updateErr) { t.Fatalf("error = %v, want wrapped %v", err, tt.updateErr) }
				state, stateErr := manager.GetState(adminID)
				if stateErr != nil || state.Step != HomeworkStepEditingConfirm { t.Errorf("state = %#v, err=%v; want editing confirmation", state, stateErr) }
				return
			}
			if err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			if repo.updateHomeworkCalls != 1 { t.Errorf("UpdateHomework calls = %d, want 1", repo.updateHomeworkCalls) }
			if repo.gotUpdatedHomework.ID != 7 || repo.gotUpdatedHomework.StudentID != 42 || repo.gotUpdatedHomework.Version != 2 {
				t.Errorf("updated homework = %#v, want ID 7, student 42, version 2", repo.gotUpdatedHomework)
			}
			if repo.getHomeworksCalls != 1 { t.Errorf("GetHomeworksByStudentID calls = %d, want 1", repo.getHomeworksCalls) }
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); !strings.Contains(message, tt.wantMessage) { t.Errorf("message = %q, want it to contain %q", message, tt.wantMessage) }
		})
	}
}

func TestCallbackHandlerAdminHomeworkDeleteConfirmation(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, nil, nil, nil, nil, callbackConfigForTest(), adminID)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_delete|91|42|3")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	if message := sentText(t, got[1]); message != "Are you sure you want to delete this homework?" { t.Errorf("message = %q", message) }
	if _, ok := got[1].params["reply_markup"]; !ok { t.Error("delete confirmation does not contain inline keyboard") }
}

func TestCallbackHandlerAdminHomeworkDeleteConfirmationRejectsInvalidPayload(t *testing.T) {
	tests := []struct{ payload, want string }{
		{"x|42|1", "Invalid homework ID. Please enter a valid numeric ID."},
		{"0|42|1", "Homework ID must be a positive number."},
		{"91|x|1", "Invalid student ID. Please enter a valid numeric ID."},
		{"91|0|1", "student ID must be a positive number."},
		{"91|42|x", "Please try again."},
		{"91|42|0", "Please try again."},
	}
	for _, tt := range tests {
		t.Run(tt.payload, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, nil, nil, nil, nil, callbackConfigForTest(), adminID)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_delete|"+tt.payload)); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminDeleteHomework(t *testing.T) {
	tests := []struct {
		name string
		deleteErr error
		wantMessage string
		wantErr bool
	}{
		{name: "delete successfully", wantMessage: "Homework was successfully deleted."},
		{name: "conflict refreshes list", deleteErr: domain.ErrConflict, wantMessage: "This homework has changed or is no longer available."},
		{name: "repository error", deleteErr: errors.New("delete failed"), wantErr: true},
		{name: "invalid argument from service", deleteErr: domain.ErrInvalidArgument, wantMessage: "Invalid homework ID. Please enter a valid numeric ID."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			repo := &callbackFlowHomeworkRepositoryStub{
				deleteHomeworkErr: tt.deleteErr,
				homeworks: []domain.Homework{{ID: 91, StudentID: 42, Title: "Fractions", Description: "Solve exercises", Version: 4}},
			}
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, nil, nil, nil, nil, nil, service.NewHomeworkService(repo), callbackConfigForTest(), adminID,
			)
			err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "delete_homework|91|42|3"))
			if tt.wantErr {
				if err == nil || !errors.Is(err, tt.deleteErr) { t.Fatalf("error = %v, want wrapped %v", err, tt.deleteErr) }
				return
			}
			if err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			if repo.deleteHomeworkCalls != 1 || repo.gotHomeworkID != 91 || repo.gotVersion != 3 {
				t.Errorf("DeleteHomework calls=%d id=%d version=%d, want 1, 91, 3", repo.deleteHomeworkCalls, repo.gotHomeworkID, repo.gotVersion)
			}
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); !strings.Contains(message, tt.wantMessage) { t.Errorf("message = %q, want it to contain %q", message, tt.wantMessage) }
		})
	}
}

func TestCallbackHandlerAdminHomeworkEditLoadsState(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	dueAt := time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC)
	repo := &callbackFlowHomeworkRepositoryStub{
		homework: domain.Homework{ID: 91, StudentID: 42, Version: 3, Title: "Fractions", Description: "Solve exercises", DueAt: &dueAt},
	}
	homeworkManager := NewHomeworkCreationManager()
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, NewLessonCreationManager(), nil, nil, nil, NewStudentInviteCreationManager(), homeworkManager, service.NewHomeworkService(repo), callbackConfigForTest(), adminID,
	)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_edit|91|42|3")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
	state, err := homeworkManager.GetState(adminID)
	if err != nil { t.Fatalf("GetState: %v", err) }
	if !state.IsEditing || state.Step != HomeworkStepEditingMenu || state.HomeworkID != 91 || state.StudentID != 42 || state.Version != 3 {
		t.Errorf("editing state = %#v", state)
	}
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	message := sentText(t, got[1])
	for _, want := range []string{"Edit homework", "Title: Fractions", "Description: Solve exercises", "Deadline: 10-02-2027 12:00"} {
		if !strings.Contains(message, want) { t.Errorf("message = %q, want it to contain %q", message, want) }
	}
}

func TestCallbackHandlerAdminHomeworkEditRefreshesStaleItem(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	repo := &callbackFlowHomeworkRepositoryStub{
		homework: domain.Homework{ID: 91, StudentID: 42, Version: 4, Title: "Fractions", Description: "Solve exercises"},
		homeworks: []domain.Homework{{ID: 91, StudentID: 42, Version: 4, Title: "Fractions", Description: "Solve exercises"}},
	}
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, NewLessonCreationManager(), nil, nil, nil, NewStudentInviteCreationManager(), NewHomeworkCreationManager(), service.NewHomeworkService(repo), callbackConfigForTest(), adminID,
	)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_edit|91|42|3")); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
	if repo.getHomeworksCalls != 1 || repo.gotStudentID != 42 { t.Errorf("GetHomeworks calls=%d studentID=%d, want 1 and 42", repo.getHomeworksCalls, repo.gotStudentID) }
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	if message := sentText(t, got[1]); !strings.Contains(message, "This homework has changed or is no longer available.") { t.Errorf("message = %q", message) }
}

func TestCallbackHandlerAdminHomeworkEditRejectsInvalidPayload(t *testing.T) {
	tests := []struct{ payload, want string }{
		{"x|42|1", "Invalid homework ID. Please enter a valid numeric ID."},
		{"0|42|1", "Homework ID must be a positive number."},
		{"91|x|1", "Invalid student ID. Please enter a valid numeric ID."},
		{"91|0|1", "student ID must be a positive number."},
		{"91|42|x", "Please try again."},
		{"91|42|0", "Please try again."},
	}
	for _, tt := range tests {
		t.Run(tt.payload, func(t *testing.T) {
			bot, calls := newTelegramTestBot(t)
			const adminID int64 = 100
			registerCallbackHandlerWithAllDependenciesForTest(bot, nil, nil, nil, nil, nil, nil, nil, callbackConfigForTest(), adminID)
			if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "homework_edit|"+tt.payload)); err != nil { t.Fatalf("CallbackHandler returned error: %v", err) }
			got := calls()
			if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
			if message := sentText(t, got[1]); message != tt.want { t.Errorf("message = %q, want %q", message, tt.want) }
		})
	}
}

func TestCallbackHandlerAdminMainMenuUsesFallbackName(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	registerCallbackHandlerForTest(bot, nil, adminID)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "", "main_menu")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	const want = "Welcome, admin! Choose an action."
	if message := sentText(t, got[1]); message != want { t.Errorf("message = %q, want %q", message, want) }
}

func TestCallbackHandlerAdminUnknownOperation(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	registerCallbackHandlerForTest(bot, nil, adminID)
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "unknown_admin_operation")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	got := calls()
	if len(got) != 2 { t.Fatalf("Telegram API calls = %d, want 2", len(got)) }
	if message := sentText(t, got[1]); message != "Unknown operation" { t.Errorf("message = %q, want Unknown operation", message) }
}

func TestCallbackHandlerHomeworkPagination(t *testing.T) {
	homeworks := make([]domain.Homework, 10)
	for i := range homeworks {
		homeworks[i] = domain.Homework{
			ID:          int64(i + 1),
			StudentID:   77,
			Version:     1,
			Title:       "Homework " + string(rune('A'+i)),
			Description: "Complete the assigned exercises",
			Status:      domain.HomeworkStatusPending,
		}
	}

	t.Run("student can open the next page", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		const studentTelegramID int64 = 300
		repo := &callbackFlowHomeworkRepositoryStub{homeworks: homeworks}
		registerCallbackHandlerWithAllDependenciesForTest(
			bot,
			nil,
			nil,
			activeStudentServiceForCallbackFlowTest(studentTelegramID, 77),
			nil,
			nil,
			nil,
			service.NewHomeworkService(repo),
			callbackConfigForTest(),
			adminID,
		)

		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(studentTelegramID, "Alice", "homework_page|1")); err != nil {
			t.Fatalf("CallbackHandler returned error: %v", err)
		}
		got := calls()
		if len(got) != 2 {
			t.Fatalf("Telegram API calls = %d, want 2", len(got))
		}
		message := sentText(t, got[1])
		if !strings.Contains(message, "Homework I") || strings.Contains(message, "Homework A") {
			t.Fatalf("second student page has unexpected content: %q", message)
		}
	})

	t.Run("admin can open the next student's homework page", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		const adminID int64 = 100
		repo := &callbackFlowHomeworkRepositoryStub{homeworks: homeworks}
		registerCallbackHandlerWithAllDependenciesForTest(
			bot,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			service.NewHomeworkService(repo),
			callbackConfigForTest(),
			adminID,
		)

		if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "admin_homework_page|77|1")); err != nil {
			t.Fatalf("CallbackHandler returned error: %v", err)
		}
		got := calls()
		if len(got) != 2 {
			t.Fatalf("Telegram API calls = %d, want 2", len(got))
		}
		message := sentText(t, got[1])
		if !strings.Contains(message, "Homework I") || strings.Contains(message, "Homework A") {
			t.Fatalf("second admin page has unexpected content: %q", message)
		}
	})
}

func TestCallbackHandlerPendingInvitePages(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	pending := make([]domain.StudentInvite, 10)
	for i := range pending {
		requesterID := int64(1000 + i)
		requestedAt := time.Date(2027, time.January, 1, 10+i, 0, 0, 0, time.UTC)
		pending[i] = domain.StudentInvite{
			ID:                  int64(i + 1),
			StudentName:         "Student " + string(rune('A'+i)),
			RequesterTelegramID: &requesterID,
			Status:              domain.StudentInviteStatusPending,
			RequestedAt:         &requestedAt,
		}
	}
	repository := &callbackFlowInviteRepositoryStub{pendingInvites: pending}
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil, nil, service.NewStudentInviteService(repository),
		nil, nil, nil, callbackConfigForTest(), adminID,
	)

	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminID, "Teacher", "pending_invites_page|1")); err != nil {
		t.Fatalf("CallbackHandler returned error: %v", err)
	}
	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2", len(got))
	}
	message := sentText(t, got[1])
	for _, want := range []string{"page 2/2", "Request ID: 9", "Student J", "Telegram ID: 1009"} {
		if !strings.Contains(message, want) {
			t.Errorf("pending invite page = %q, want it to contain %q", message, want)
		}
	}
	if strings.Contains(message, "\nRequest ID: 1\n") {
		t.Errorf("second page unexpectedly contains the first request: %q", message)
	}
}
