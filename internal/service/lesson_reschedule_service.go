package service

import (
	"context"
	"fmt"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type LessonRescheduleRepository interface {
	GetLessonByID(context.Context, int64) (domain.Lesson, error)
	RescheduleLesson(context.Context, domain.Lesson) (domain.Lesson, error)
}

type LessonRescheduleService struct {
	repository LessonRescheduleRepository
	now        func() time.Time
}

func NewLessonRescheduleService(repository LessonRescheduleRepository) *LessonRescheduleService {
	return &LessonRescheduleService{
		repository: repository,
		now:        time.Now,
	}
}

func (s *LessonRescheduleService) RescheduleLesson(
	ctx context.Context,
	lessonID int64,
	newDateTime time.Time,
) (domain.Lesson, error) {
	if lessonID <= 0 || newDateTime.IsZero() || !newDateTime.After(s.now()) {
		return domain.Lesson{}, domain.ErrInvalidArgument
	}

	lesson, err := s.repository.GetLessonByID(ctx, lessonID)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("get lesson to reschedule: %w", err)
	}
	if lesson.Status != domain.LessonStatusScheduled {
		return domain.Lesson{}, domain.ErrInvalidArgument
	}

	lesson.DateTime = newDateTime
	if err := lesson.Validate(); err != nil {
		return domain.Lesson{}, fmt.Errorf("validate rescheduled lesson: %w", err)
	}

	updated, err := s.repository.RescheduleLesson(ctx, lesson)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("reschedule lesson: %w", err)
	}
	return updated, nil
}
