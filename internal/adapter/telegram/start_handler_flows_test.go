package telegram

import (
	"context"
	"errors"
	"testing"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func TestStartHandlerUnavailableInvite(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 301

	inviteRepository := &startInviteRepositoryStub{
		requestErr: domain.ErrInviteUnavailable,
	}
	studentService := service.NewStudentService(
		startStudentRepositoryStub{err: domain.ErrNotFound},
	)
	inviteService := service.NewStudentInviteService(inviteRepository)

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger(
		"/start",
		tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New Student", "expired-token")),
	)
	if err != nil {
		t.Fatalf("trigger /start with unavailable invite: %v", err)
	}

	got := calls()
	if len(got) != 1 {
		t.Fatalf("Telegram API calls = %d, want 1 student response", len(got))
	}
	const want = "Link invite unavailable. Please contact the admin to get an invitation link."
	if message := sentText(t, got[0]); message != want {
		t.Fatalf("unavailable invite response = %q, want %q", message, want)
	}
	if inviteRepository.requestedBy != studentTelegramID {
		t.Fatalf("registration requester = %d, want %d", inviteRepository.requestedBy, studentTelegramID)
	}
}

func TestStartHandlerReturnsStudentLookupError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 302

	repositoryErr := errors.New("student database unavailable")
	inviteRepository := &startInviteRepositoryStub{}
	studentService := service.NewStudentService(
		startStudentRepositoryStub{err: repositoryErr},
	)
	inviteService := service.NewStudentInviteService(inviteRepository)

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger(
		"/start",
		tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New Student", "valid-looking-token")),
	)
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want wrapped student repository error", err)
	}
	if len(calls()) != 0 {
		t.Fatal("handler sent a response after student lookup failed")
	}
	if inviteRepository.requestedHash != "" {
		t.Fatal("handler attempted registration after an unexpected student lookup error")
	}
}

func TestStartHandlerReturnsInviteRequestError(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 100
	const studentTelegramID int64 = 303

	repositoryErr := errors.New("invite database unavailable")
	inviteRepository := &startInviteRepositoryStub{requestErr: repositoryErr}
	studentService := service.NewStudentService(
		startStudentRepositoryStub{err: domain.ErrNotFound},
	)
	inviteService := service.NewStudentInviteService(inviteRepository)

	bot.StartHandler(context.Background(), studentService, inviteService, adminID)

	err := bot.Trigger(
		"/start",
		tele.NewContext(bot.Bot, newStartUpdate(studentTelegramID, "New Student", "valid-looking-token")),
	)
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("error = %v, want wrapped invite repository error", err)
	}
	if len(calls()) != 0 {
		t.Fatal("handler sent a response after invite registration failed")
	}
	if inviteRepository.requestedBy != studentTelegramID {
		t.Fatalf("registration requester = %d, want %d", inviteRepository.requestedBy, studentTelegramID)
	}
}
