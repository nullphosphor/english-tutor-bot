package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

type telegramAPICall struct {
	method string
	params map[string]json.RawMessage
}

func newTelegramTestBot(t *testing.T) (*Bot, func() []telegramAPICall) {
	t.Helper()

	const token = "123456:TEST-token"
	var (
		mu    sync.Mutex
		calls []telegramAPICall
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		var params map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		mu.Lock()
		calls = append(calls, telegramAPICall{method: method, params: params})
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"result":{"message_id":1,"date":1790000000,"chat":{"id":100,"type":"private"},"text":"ok"}}`)
	}))
	t.Cleanup(server.Close)

	telegramBot, err := tele.NewBot(tele.Settings{
		URL:     server.URL,
		Token:   token,
		Offline: true,
		Client:  server.Client(),
	})
	if err != nil {
		t.Fatalf("create offline Telegram bot: %v", err)
	}

	appBot := &Bot{Bot: telegramBot}
	getCalls := func() []telegramAPICall {
		mu.Lock()
		defer mu.Unlock()
		return append([]telegramAPICall(nil), calls...)
	}

	return appBot, getCalls
}

func newStartUpdate(telegramID int64, firstName, payload string) tele.Update {
	return tele.Update{
		Message: &tele.Message{
			Sender:  &tele.User{ID: telegramID, FirstName: firstName},
			Chat:    &tele.Chat{ID: telegramID},
			Text:    "/start",
			Payload: payload,
		},
	}
}

func sentText(t *testing.T, call telegramAPICall) string {
	t.Helper()

	raw, ok := call.params["text"]
	if !ok {
		t.Fatalf("%s request has no text parameter", call.method)
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		t.Fatalf("decode Telegram text parameter: %v", err)
	}
	return text
}

type startStudentRepositoryStub struct {
	student domain.Student
	err     error
}

func (s startStudentRepositoryStub) CreateStudent(context.Context, domain.Student) (domain.Student, error) {
	return s.student, s.err
}

func (s startStudentRepositoryStub) GetStudentByID(context.Context, int64) (domain.Student, error) {
	return s.student, s.err
}

func (s startStudentRepositoryStub) GetStudentByTelegramID(context.Context, int64) (domain.Student, error) {
	return s.student, s.err
}

func (s startStudentRepositoryStub) GetStudents(context.Context, bool) ([]domain.Student, error) {
	return nil, s.err
}

func (s startStudentRepositoryStub) UpdateStudentName(context.Context, string, int64) (domain.Student, error) {
	return s.student, s.err
}

func (s startStudentRepositoryStub) SetStudentActive(context.Context, bool, int64) (domain.Student, error) {
	return s.student, s.err
}

type startInviteRepositoryStub struct {
	invite        domain.StudentInvite
	requestErr    error
	requestedHash string
	requestedBy   int64
	pendingInvites []domain.StudentInvite
}

func (s *startInviteRepositoryStub) CreateInvite(_ context.Context, invite domain.StudentInvite) (domain.StudentInvite, error) {
	return invite, nil
}

func (s *startInviteRepositoryStub) RequestRegistration(_ context.Context, tokenHash string, telegramID int64) (domain.StudentInvite, error) {
	s.requestedHash = tokenHash
	s.requestedBy = telegramID
	return s.invite, s.requestErr
}

func (s *startInviteRepositoryStub) GetPendingInvites(context.Context) ([]domain.StudentInvite, error) {
	return s.pendingInvites, nil
}

func (s *startInviteRepositoryStub) ApproveInvite(context.Context, int64) (domain.Student, error) {
	return domain.Student{}, nil
}

func (s *startInviteRepositoryStub) RejectInvite(context.Context, int64) (domain.StudentInvite, error) {
	return domain.StudentInvite{}, nil
}

func TestStartHandlerAdminShowsAdminMenu(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100

	studentService := service.NewStudentService(startStudentRepositoryStub{
		err: errors.New("student service must not be called for admin"),
	})
	inviteService := service.NewStudentInviteService(&startInviteRepositoryStub{})

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(adminID, "Teacher", "")))
	if err != nil {
		t.Fatalf("trigger /start for admin: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if got[0].method != "sendMessage" {
		t.Fatalf("Telegram API method = %q, want sendMessage", got[0].method)
	}
	if text := sentText(t, got[0]); !strings.Contains(text, "Welcome, Teacher!") {
		t.Fatalf("admin start message = %q, want welcome message", text)
	}
	if _, ok := got[0].params["reply_markup"]; !ok {
		t.Fatal("admin /start response does not contain an inline menu")
	}
}

func TestStartHandlerActiveStudentShowsStudentMenu(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 200

	studentService := service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{
			ID:         5,
			TelegramID: studentTelegramID,
			Name:       "Alice",
			IsActive:   true,
		},
	})
	inviteService := service.NewStudentInviteService(&startInviteRepositoryStub{})

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "Alice", "")))
	if err != nil {
		t.Fatalf("trigger /start for active student: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if text := sentText(t, got[0]); !strings.Contains(text, "Hello, Alice. Choose an action") {
		t.Fatalf("active student start message = %q", text)
	}
	if _, ok := got[0].params["reply_markup"]; !ok {
		t.Fatal("active student /start response does not contain a student menu")
	}
}

func TestStartHandlerInactiveStudentIsDenied(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 201

	studentService := service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{
			ID:         6,
			TelegramID: studentTelegramID,
			Name:       "Inactive",
			IsActive:   false,
		},
	})
	inviteService := service.NewStudentInviteService(&startInviteRepositoryStub{})

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "Inactive", "")))
	if err != nil {
		t.Fatalf("trigger /start for inactive student: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	const want = "Your account is inactive. Please contact the admin for assistance."
	if text := sentText(t, got[0]); text != want {
		t.Fatalf("inactive student start message = %q, want %q", text, want)
	}
}

func TestStartHandlerUnregisteredStudentWithoutPayloadGetsInstructions(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 202

	studentService := service.NewStudentService(startStudentRepositoryStub{err: domain.ErrNotFound})
	inviteService := service.NewStudentInviteService(&startInviteRepositoryStub{})

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New", "")))
	if err != nil {
		t.Fatalf("trigger /start for unregistered student: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	if text := sentText(t, got[0]); !strings.Contains(text, "you are not registered") {
		t.Fatalf("unregistered student message = %q, want registration instructions", text)
	}
}

func TestStartHandlerInvitePayloadNotifiesAdminAndStudent(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 203

	inviteRepo := &startInviteRepositoryStub{
		invite: domain.StudentInvite{
			ID:          77,
			StudentName: "New Student",
			Status:      domain.StudentInviteStatusPending,
		},
	}
	studentService := service.NewStudentService(startStudentRepositoryStub{err: domain.ErrNotFound})
	inviteService := service.NewStudentInviteService(inviteRepo)

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New", "plain-invite-token")))
	if err != nil {
		t.Fatalf("trigger /start with invite payload: %v", err)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want 2 (admin notification and student response)", len(got))
	}
	if got[0].method != "sendMessage" || got[1].method != "sendMessage" {
		t.Fatalf("unexpected Telegram API methods: %q, %q", got[0].method, got[1].method)
	}
	if text := sentText(t, got[0]); !strings.Contains(text, "New student registration request") ||
		!strings.Contains(text, "Invite ID: 77") {
		t.Fatalf("admin registration notification = %q", text)
	}
	if _, ok := got[0].params["reply_markup"]; !ok {
		t.Fatal("admin registration notification does not contain approval buttons")
	}
	if text := sentText(t, got[1]); !strings.Contains(text, "awaiting approval") {
		t.Fatalf("student registration response = %q", text)
	}
	if inviteRepo.requestedBy != studentTelegramID {
		t.Fatalf("registration requested by Telegram ID %d, want %d", inviteRepo.requestedBy, studentTelegramID)
	}
	if len(inviteRepo.requestedHash) != 64 || inviteRepo.requestedHash == "plain-invite-token" {
		t.Fatalf("repository received token hash %q, want a SHA-256 hex hash", inviteRepo.requestedHash)
	}
}

func TestTodayLessonsHandlerRejectsNonAdmin(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 200

	bot.TodayLessonsHandler(context.Background(), nil, config.Config{}, adminID)

	err := bot.Trigger("/today", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "Student", "")))
	if err != nil {
		t.Fatalf("trigger /today as non-admin: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1", len(got))
	}
	const want = "You aren't authorized to use this command."
	if text := sentText(t, got[0]); text != want {
		t.Fatalf("/today unauthorized response = %q, want %q", text, want)
	}
}


func TestStartHandlerShowsExistingPendingRegistration(t *testing.T) {
	const adminID int64 = 100
	const studentTelegramID int64 = 204
	requesterID := studentTelegramID

	t.Run("without invite payload", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		inviteRepo := &startInviteRepositoryStub{
			pendingInvites: []domain.StudentInvite{{
				ID: 88,
				RequesterTelegramID: &requesterID,
				Status: domain.StudentInviteStatusPending,
			}},
		}
		studentService := service.NewStudentService(startStudentRepositoryStub{err: domain.ErrNotFound})
		bot.StartHandler(context.Background(), studentService, service.NewStudentInviteService(inviteRepo), adminID)

		if err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New", ""))); err != nil {
			t.Fatalf("trigger /start: %v", err)
		}
		got := calls()
		if len(got) != 1 || !strings.Contains(sentText(t, got[0]), "awaiting tutor approval") {
			t.Fatalf("pending registration response = %#v", got)
		}
	})

	t.Run("with an already-used invite link", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		inviteRepo := &startInviteRepositoryStub{
			requestErr: domain.ErrInviteUnavailable,
			pendingInvites: []domain.StudentInvite{{
				ID: 88,
				RequesterTelegramID: &requesterID,
				Status: domain.StudentInviteStatusPending,
			}},
		}
		studentService := service.NewStudentService(startStudentRepositoryStub{err: domain.ErrNotFound})
		bot.StartHandler(context.Background(), studentService, service.NewStudentInviteService(inviteRepo), adminID)

		if err := bot.Trigger("/start", tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New", "used-invite-token"))); err != nil {
			t.Fatalf("trigger /start with used invite: %v", err)
		}
		got := calls()
		if len(got) != 1 || !strings.Contains(sentText(t, got[0]), "already awaiting tutor approval") {
			t.Fatalf("repeated invite response = %#v", got)
		}
	})
}
