package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type homeworkReminderRepositoryStub struct {
	reminders []domain.HomeworkReminder
	getErr error
	markErr error
	failErr error
	getCalls int
	markCalls int
	failCalls int
	lastError string
	failedAt time.Time
	homeworkID int64
	kind domain.HomeworkReminderType
	recipient domain.HomeworkReminderRecipient
	sentAt time.Time
}

func (s *homeworkReminderRepositoryStub) GetDueHomeworkReminders(_ context.Context, _ time.Time) ([]domain.HomeworkReminder, error) {
	s.getCalls++
	return s.reminders, s.getErr
}

func (s *homeworkReminderRepositoryStub) MarkHomeworkReminderSent(
	_ context.Context,
	homeworkID int64,
	kind domain.HomeworkReminderType,
	recipient domain.HomeworkReminderRecipient,
	sentAt time.Time,
) error {
	s.markCalls++
	s.homeworkID, s.kind, s.recipient, s.sentAt = homeworkID, kind, recipient, sentAt
	return s.markErr
}

func TestHomeworkReminderServiceGetDueReminders(t *testing.T) {
	now := time.Date(2027, time.January, 10, 10, 0, 0, 0, time.UTC)
	want := []domain.HomeworkReminder{{HomeworkID: 7, Type: domain.HomeworkReminder1Hour}}
	repository := &homeworkReminderRepositoryStub{reminders: want}
	reminderService := NewHomeworkReminderService(repository)

	got, err := reminderService.GetDueReminders(context.Background(), now)
	if err != nil {
		t.Fatalf("GetDueReminders() error = %v", err)
	}
	if len(got) != 1 || got[0].HomeworkID != want[0].HomeworkID {
		t.Fatalf("GetDueReminders() = %#v, want %#v", got, want)
	}
	if repository.getCalls != 1 {
		t.Fatalf("repository calls = %d, want 1", repository.getCalls)
	}
}

func TestHomeworkReminderServiceValidatesAndPropagatesErrors(t *testing.T) {
	repository := &homeworkReminderRepositoryStub{getErr: errors.New("database unavailable")}
	reminderService := NewHomeworkReminderService(repository)

	if _, err := reminderService.GetDueReminders(context.Background(), time.Time{}); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("zero time error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repository.getCalls != 0 {
		t.Fatal("repository called with invalid time")
	}
	if _, err := reminderService.GetDueReminders(context.Background(), time.Now()); !errors.Is(err, repository.getErr) {
		t.Fatalf("repository error = %v, want %v", err, repository.getErr)
	}
}

func TestHomeworkReminderServiceMarkReminderSent(t *testing.T) {
	now := time.Now()
	repository := &homeworkReminderRepositoryStub{}
	reminderService := NewHomeworkReminderService(repository)

	if err := reminderService.MarkReminderSent(context.Background(), 7, domain.HomeworkReminder1Hour, domain.HomeworkReminderStudent, now); err != nil {
		t.Fatalf("MarkReminderSent() error = %v", err)
	}
	if repository.markCalls != 1 || repository.homeworkID != 7 ||
		repository.kind != domain.HomeworkReminder1Hour || repository.recipient != domain.HomeworkReminderStudent || !repository.sentAt.Equal(now) {
		t.Fatalf("unexpected repository call: %+v", repository)
	}

	for _, test := range []struct {
		homeworkID int64
		kind domain.HomeworkReminderType
		recipient domain.HomeworkReminderRecipient
		sentAt time.Time
	}{
		{homeworkID: 0, kind: domain.HomeworkReminder1Hour, recipient: domain.HomeworkReminderStudent, sentAt: now},
		{homeworkID: 7, kind: "unexpected", recipient: domain.HomeworkReminderStudent, sentAt: now},
		{homeworkID: 7, kind: domain.HomeworkReminder24Hours, recipient: domain.HomeworkReminderStudent},
		{homeworkID: 7, kind: domain.HomeworkReminder1Hour, recipient: "unknown", sentAt: now},
	} {
		if err := reminderService.MarkReminderSent(context.Background(), test.homeworkID, test.kind, test.recipient, test.sentAt); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("MarkReminderSent(%d, %q) error = %v, want %v", test.homeworkID, test.kind, err, domain.ErrInvalidArgument)
		}
	}
}

 
func (s *homeworkReminderRepositoryStub) MarkReminderFailed(
	_ context.Context,
	homeworkID int64,
	kind domain.HomeworkReminderType,
	recipient domain.HomeworkReminderRecipient,
	failedAt time.Time,
	lastError string,
) error {
	s.failCalls++
	s.homeworkID, s.kind, s.recipient, s.failedAt, s.lastError =
		homeworkID, kind, recipient, failedAt, lastError
	return s.failErr
}

func TestHomeworkReminderServiceMarkReminderFailed(t *testing.T) {
	now := time.Now()
	repository := &homeworkReminderRepositoryStub{}
	reminderService := NewHomeworkReminderService(repository)
	if err := reminderService.MarkReminderFailed(
		context.Background(), 7, domain.HomeworkReminder1Hour,
		domain.HomeworkReminderStudent, now, "temporary failure",
	); err != nil {
		t.Fatalf("MarkReminderFailed() error = %v", err)
	}
	if repository.failCalls != 1 || repository.homeworkID != 7 ||
		repository.kind != domain.HomeworkReminder1Hour ||
		repository.recipient != domain.HomeworkReminderStudent ||
		!repository.failedAt.Equal(now) || repository.lastError != "temporary failure" {
		t.Fatalf("unexpected failure repository call: %+v", repository)
	}
	for _, test := range []struct {
		id int64
		kind domain.HomeworkReminderType
		at time.Time
		message string
	}{
		{0, domain.HomeworkReminder1Hour, now, "error"},
		{7, "unknown", now, "error"},
		{7, domain.HomeworkReminder1Hour, time.Time{}, "error"},
		{7, domain.HomeworkReminder1Hour, now, " "},
	} {
		if err := reminderService.MarkReminderFailed(
			context.Background(), test.id, test.kind,
			domain.HomeworkReminderStudent, test.at, test.message,
		); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("MarkReminderFailed() error = %v, want %v", err, domain.ErrInvalidArgument)
		}
	}
	longError := strings.Repeat("x", 2001)
	if err := reminderService.MarkReminderFailed(
		context.Background(), 7, domain.HomeworkReminder1Hour,
		domain.HomeworkReminderStudent, now, longError,
	); err != nil {
		t.Fatalf("MarkReminderFailed() with a long error = %v", err)
	}
	if got := len([]rune(repository.lastError)); got != 2000 {
		t.Fatalf("stored error length = %d, want 2000", got)
	}
}
