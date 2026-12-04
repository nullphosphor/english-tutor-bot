package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type HomeworkReminderRepository interface {
	GetDueHomeworkReminders(context.Context, time.Time) ([]domain.HomeworkReminder, error)
	MarkHomeworkReminderSent(context.Context, int64, domain.HomeworkReminderType, domain.HomeworkReminderRecipient, time.Time) error
	MarkReminderFailed(context.Context, int64, domain.HomeworkReminderType, domain.HomeworkReminderRecipient, time.Time, string) error
}

type HomeworkReminderService struct {
	repository HomeworkReminderRepository
}

func NewHomeworkReminderService(repository HomeworkReminderRepository) *HomeworkReminderService {
	return &HomeworkReminderService{repository: repository}
}

func (s *HomeworkReminderService) GetDueReminders(
	ctx context.Context,
	now time.Time,
) ([]domain.HomeworkReminder, error) {
	if now.IsZero() {
		return nil, domain.ErrInvalidArgument
	}
	reminders, err := s.repository.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("get due homework reminders: %w", err)
	}
	return reminders, nil
}

func (s *HomeworkReminderService) MarkReminderSent(
	ctx context.Context,
	homeworkID int64,
	reminderType domain.HomeworkReminderType,
	recipient domain.HomeworkReminderRecipient,
	sentAt time.Time,
) error {
	if homeworkID <= 0 || sentAt.IsZero() {
		return domain.ErrInvalidArgument
	}
	if reminderType != domain.HomeworkReminder24Hours && reminderType != domain.HomeworkReminder1Hour {
		return domain.ErrInvalidArgument
	}
	if recipient != domain.HomeworkReminderStudent && recipient != domain.HomeworkReminderTutor {
		return domain.ErrInvalidArgument
	}
	if err := s.repository.MarkHomeworkReminderSent(ctx, homeworkID, reminderType, recipient, sentAt); err != nil {
		return fmt.Errorf("mark homework reminder sent: %w", err)
	}
	return nil
}

 
func (s *HomeworkReminderService) MarkReminderFailed(
	ctx context.Context,
	homeworkID int64,
	reminderType domain.HomeworkReminderType,
	recipient domain.HomeworkReminderRecipient,
	failedAt time.Time,
	lastError string,
) error {
	lastError = strings.TrimSpace(lastError)
	if homeworkID <= 0 || failedAt.IsZero() || lastError == "" {
		return domain.ErrInvalidArgument
	}
	if runes := []rune(lastError); len(runes) > 2000 {
		lastError = string(runes[:2000])
	}
	if reminderType != domain.HomeworkReminder24Hours && reminderType != domain.HomeworkReminder1Hour {
		return domain.ErrInvalidArgument
	}
	if recipient != domain.HomeworkReminderStudent && recipient != domain.HomeworkReminderTutor {
		return domain.ErrInvalidArgument
	}
	if err := s.repository.MarkReminderFailed(ctx, homeworkID, reminderType, recipient, failedAt, lastError); err != nil {
		return fmt.Errorf("record homework reminder failure: %w", err)
	}
	return nil
}
