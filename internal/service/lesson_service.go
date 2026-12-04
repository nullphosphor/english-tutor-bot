package service

import (
	"context"
	"fmt"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type LessonService struct {
	lessonRepository LessonRepository
	now              func() time.Time
}

func NewLessonService(
	lessonRepository LessonRepository,
) *LessonService {
	return &LessonService{
		lessonRepository: lessonRepository,
		now:              time.Now,
	}
}

type LessonRepository interface {
	CreateLesson(
		ctx context.Context,
		lesson domain.Lesson,
	) (domain.Lesson, error)

	GetLessonByID(
		ctx context.Context,
		id int64,
	) (domain.Lesson, error)

	GetLessonsByPeriod(
		ctx context.Context,
		from, to time.Time,
	) ([]domain.Lesson, error)

	GetStudentLessonsByPeriod(
		ctx context.Context,
		studentID int64,
		from, to time.Time,
	) ([]domain.Lesson, error)

	CountStudentLessons(
		ctx context.Context,
		studentID int64,
	) (int64, error)

	GetUpcomingStudentLessons(
		ctx context.Context,
		studentID int64,
		now time.Time,
	) ([]domain.Lesson, error)

	UpdateLesson(
		ctx context.Context,
		lesson domain.Lesson,
	) (domain.Lesson, error)

}

func (s *LessonService) CreateLesson(
	ctx context.Context,
	lesson domain.Lesson,
) (domain.Lesson, error) {
	if err := lesson.Validate(); err != nil {
		return domain.Lesson{}, fmt.Errorf("validate lesson: %w", err)
	}
	if !lesson.DateTime.After(s.now()) {
		return domain.Lesson{}, fmt.Errorf("lesson date must be in the future: %w", domain.ErrInvalidArgument)
	}

	createdLesson, err := s.lessonRepository.CreateLesson(ctx, lesson)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("create lesson: %w", err)
	}

	return createdLesson, nil
}

func (s *LessonService) GetLessonByID(
	ctx context.Context,
	id int64,
) (domain.Lesson, error) {
	lesson, err := s.lessonRepository.GetLessonByID(ctx, id)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("get lesson: %w", err)
	}

	return lesson, nil
}

func (s *LessonService) GetLessonsByPeriod(
	ctx context.Context,
	from, to time.Time,
) ([]domain.Lesson, error) {
	if from.After(to) {
		return []domain.Lesson{}, fmt.Errorf("the beginning of the period must not be later than its end: %w", domain.ErrInvalidArgument)
	}

	lessons, err := s.lessonRepository.GetLessonsByPeriod(
		ctx,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("get lessons: %w", err)
	}

	return lessons, nil
}

func (s *LessonService) GetStudentLessonsByPeriod(
	ctx context.Context,
	studentID int64,
	from, to time.Time,
) ([]domain.Lesson, error) {
	if studentID <= 0 {
		return nil, domain.ErrInvalidArgument
	}

	if from.After(to) {
		return []domain.Lesson{}, fmt.Errorf("the beginning of the period must not be later than its end: %w", domain.ErrInvalidArgument)
	}

	lessons, err := s.lessonRepository.GetStudentLessonsByPeriod(
		ctx,
		studentID,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("get student lessons: %w", err)
	}

	return lessons, nil
}

func (s *LessonService) CountStudentLessons(
	ctx context.Context,
	studentID int64,
) (int64, error) {
	if studentID <= 0 {
		return 0, domain.ErrInvalidArgument
	}

	count, err := s.lessonRepository.CountStudentLessons(
		ctx,
		studentID,
	)
	if err != nil {
		return 0, fmt.Errorf("count student lessons from service: %w", err)
	}

	return count, nil
}

func (s *LessonService) GetUpcomingStudentLessons(
	ctx context.Context,
	studentID int64,
	now time.Time,
) ([]domain.Lesson, error) {
	if studentID <= 0 {
		return nil, domain.ErrInvalidArgument
	}

	lessons, err := s.lessonRepository.GetUpcomingStudentLessons(
		ctx,
		studentID,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("get upcoming student lessons: %w", err)
	}

	return lessons, nil
}

func (s *LessonService) transitionLesson(
	ctx context.Context,
	id int64,
	action string,
	transition func(*domain.Lesson) error,
) (domain.Lesson, error) {
	lesson, err := s.lessonRepository.GetLessonByID(ctx, id)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("get lesson: %w", err)
	}
	if err := transition(&lesson); err != nil {
		return domain.Lesson{}, fmt.Errorf("%s lesson: %w", action, err)
	}
	updated, err := s.lessonRepository.UpdateLesson(ctx, lesson)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("update lesson: %w", err)
	}
	return updated, nil
}

func (s *LessonService) StartLesson(ctx context.Context, id int64) (domain.Lesson, error) {
	return s.transitionLesson(ctx, id, "start", (*domain.Lesson).StartLesson)
}

func (s *LessonService) FinishLesson(ctx context.Context, id int64) (domain.Lesson, error) {
	return s.transitionLesson(ctx, id, "finish", (*domain.Lesson).FinishLesson)
}

func (s *LessonService) CancelLesson(ctx context.Context, id int64) (domain.Lesson, error) {
	return s.transitionLesson(ctx, id, "cancel", (*domain.Lesson).CancelLesson)
}
