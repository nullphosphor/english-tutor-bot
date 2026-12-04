package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type lessonReminderRepositoryStub struct {
	reminders []domain.LessonReminder
	getErr    error
	markErr   error
	failErr   error
	getCalls  int
	markCalls int
	failCalls int
	lastError string
	failedAt  time.Time
	lessonID  int64
	kind      domain.LessonReminderType
	recipient domain.LessonReminderRecipient
	sentAt    time.Time
}

func (s *lessonReminderRepositoryStub) GetDueReminders(
	_ context.Context,
	_ time.Time,
) ([]domain.LessonReminder, error) {
	s.getCalls++
	return s.reminders, s.getErr
}

func (s *lessonReminderRepositoryStub) MarkReminderSent(
	_ context.Context,
	lessonID int64,
	kind domain.LessonReminderType,
	recipient domain.LessonReminderRecipient,
	sentAt time.Time,
) error {
	s.markCalls++
	s.lessonID = lessonID
	s.kind = kind
	s.recipient = recipient
	s.sentAt = sentAt
	return s.markErr
}

func TestLessonReminderServiceGetDueReminders(t *testing.T) {
	now := time.Date(2027, time.January, 10, 10, 0, 0, 0, time.UTC)
	want := []domain.LessonReminder{{LessonID: 7, Type: domain.LessonReminder1Hour}}
	repository := &lessonReminderRepositoryStub{reminders: want}
	service := NewLessonReminderService(repository)

	got, err := service.GetDueReminders(context.Background(), now)
	if err != nil {
		t.Fatalf("GetDueReminders() error = %v", err)
	}
	if len(got) != 1 || got[0].LessonID != want[0].LessonID {
		t.Fatalf("GetDueReminders() = %#v, want %#v", got, want)
	}
	if repository.getCalls != 1 {
		t.Fatalf("repository calls = %d, want 1", repository.getCalls)
	}
}

func TestLessonReminderServiceValidatesAndPropagatesErrors(t *testing.T) {
	repository := &lessonReminderRepositoryStub{getErr: errors.New("database unavailable")}
	service := NewLessonReminderService(repository)

	if _, err := service.GetDueReminders(context.Background(), time.Time{}); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("zero time error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repository.getCalls != 0 {
		t.Fatal("repository called with invalid time")
	}

	now := time.Now()
	if _, err := service.GetDueReminders(context.Background(), now); !errors.Is(err, repository.getErr) {
		t.Fatalf("repository error = %v, want %v", err, repository.getErr)
	}
}

func TestLessonReminderServiceMarkReminderSent(t *testing.T) {
	now := time.Now()
	repository := &lessonReminderRepositoryStub{}
	service := NewLessonReminderService(repository)

	if err := service.MarkReminderSent(context.Background(), 7, domain.LessonReminder1Hour, domain.LessonReminderStudent, now); err != nil {
		t.Fatalf("MarkReminderSent() error = %v", err)
	}
	if repository.markCalls != 1 || repository.lessonID != 7 ||
		repository.kind != domain.LessonReminder1Hour || repository.recipient != domain.LessonReminderStudent || !repository.sentAt.Equal(now) {
		t.Fatalf("unexpected repository call: %+v", repository)
	}

	for _, test := range []struct {
		lessonID int64
		kind     domain.LessonReminderType
		sentAt   time.Time
	}{
		{lessonID: 0, kind: domain.LessonReminder1Hour, sentAt: now},
		{lessonID: 7, kind: "unexpected", sentAt: now},
		{lessonID: 7, kind: domain.LessonReminder24Hours},
	} {
		if err := service.MarkReminderSent(context.Background(), test.lessonID, test.kind, domain.LessonReminderStudent, test.sentAt); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("MarkReminderSent(%d, %q) error = %v, want %v", test.lessonID, test.kind, err, domain.ErrInvalidArgument)
		}
	}
}

 
func (s *lessonReminderRepositoryStub) MarkReminderFailed(
	_ context.Context,
	lessonID int64,
	kind domain.LessonReminderType,
	recipient domain.LessonReminderRecipient,
	failedAt time.Time,
	lastError string,
) error {
	s.failCalls++
	s.lessonID, s.kind, s.recipient = lessonID, kind, recipient
	s.failedAt, s.lastError = failedAt, lastError
	return s.failErr
}

func TestLessonReminderServiceMarkReminderFailed(t *testing.T) {
	now := time.Now()
	repository := &lessonReminderRepositoryStub{}
	reminderService := NewLessonReminderService(repository)
	if err := reminderService.MarkReminderFailed(
		context.Background(), 7, domain.LessonReminder1Hour,
		domain.LessonReminderStudent, now, "temporary failure",
	); err != nil {
		t.Fatalf("MarkReminderFailed() error = %v", err)
	}
	if repository.failCalls != 1 || repository.lessonID != 7 ||
		repository.kind != domain.LessonReminder1Hour ||
		repository.recipient != domain.LessonReminderStudent ||
		!repository.failedAt.Equal(now) || repository.lastError != "temporary failure" {
		t.Fatalf("unexpected failure repository call: %+v", repository)
	}

	for _, test := range []struct {
		id int64
		kind domain.LessonReminderType
		at time.Time
		message string
	}{
		{0, domain.LessonReminder1Hour, now, "error"},
		{7, "unknown", now, "error"},
		{7, domain.LessonReminder1Hour, time.Time{}, "error"},
		{7, domain.LessonReminder1Hour, now, " "},
	} {
		if err := reminderService.MarkReminderFailed(
			context.Background(), test.id, test.kind,
			domain.LessonReminderStudent, test.at, test.message,
		); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("MarkReminderFailed() error = %v, want %v", err, domain.ErrInvalidArgument)
		}
	}
	longError := strings.Repeat("x", 2001)
	if err := reminderService.MarkReminderFailed(
		context.Background(), 7, domain.LessonReminder1Hour,
		domain.LessonReminderStudent, now, longError,
	); err != nil {
		t.Fatalf("MarkReminderFailed() with a long error = %v", err)
	}
	if got := len([]rune(repository.lastError)); got != 2000 {
		t.Fatalf("stored error length = %d, want 2000", got)
	}
}
