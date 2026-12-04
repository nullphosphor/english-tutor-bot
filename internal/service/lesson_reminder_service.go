package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type LessonReminderRepository interface {
	GetDueReminders(context.Context, time.Time) ([]domain.LessonReminder, error)
	MarkReminderSent(context.Context, int64, domain.LessonReminderType, domain.LessonReminderRecipient, time.Time) error
	MarkReminderFailed(context.Context, int64, domain.LessonReminderType, domain.LessonReminderRecipient, time.Time, string) error
}

type LessonReminderService struct {
	repository LessonReminderRepository
}

func NewLessonReminderService(repository LessonReminderRepository) *LessonReminderService {
	return &LessonReminderService{repository: repository}
}

func (s *LessonReminderService) GetDueReminders(
	ctx context.Context,
	now time.Time,
) ([]domain.LessonReminder, error) {
	if now.IsZero() {
		return nil, domain.ErrInvalidArgument
	}
	reminders, err := s.repository.GetDueReminders(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("get due lesson reminders: %w", err)
	}
	return reminders, nil
}

func (s *LessonReminderService) MarkReminderSent(
	ctx context.Context,
	lessonID int64,
	reminderType domain.LessonReminderType,
	recipient domain.LessonReminderRecipient,
	sentAt time.Time,
) error {
	if lessonID <= 0 || sentAt.IsZero() {
		return domain.ErrInvalidArgument
	}
	if reminderType != domain.LessonReminder24Hours && reminderType != domain.LessonReminder1Hour {
		return domain.ErrInvalidArgument
	}
	if recipient != domain.LessonReminderStudent && recipient != domain.LessonReminderTutor {
		return domain.ErrInvalidArgument
	}
	if err := s.repository.MarkReminderSent(ctx, lessonID, reminderType, recipient, sentAt); err != nil {
		return fmt.Errorf("mark lesson reminder sent: %w", err)
	}
	return nil
}

 
func (s *LessonReminderService) MarkReminderFailed(
	ctx context.Context,
	lessonID int64,
	reminderType domain.LessonReminderType,
	recipient domain.LessonReminderRecipient,
	failedAt time.Time,
	lastError string,
) error {
	lastError = strings.TrimSpace(lastError)
	if lessonID <= 0 || failedAt.IsZero() || lastError == "" {
		return domain.ErrInvalidArgument
	}
	if runes := []rune(lastError); len(runes) > 2000 {
		lastError = string(runes[:2000])
	}
	if reminderType != domain.LessonReminder24Hours && reminderType != domain.LessonReminder1Hour {
		return domain.ErrInvalidArgument
	}
	if recipient != domain.LessonReminderStudent && recipient != domain.LessonReminderTutor {
		return domain.ErrInvalidArgument
	}
	if err := s.repository.MarkReminderFailed(ctx, lessonID, reminderType, recipient, failedAt, lastError); err != nil {
		return fmt.Errorf("record lesson reminder failure: %w", err)
	}
	return nil
}
