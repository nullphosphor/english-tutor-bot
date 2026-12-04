package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type lessonRescheduleRepositoryStub struct {
	lesson       domain.Lesson
	getErr       error
	updateErr    error
	getCalls     int
	updateCalls  int
	updated      domain.Lesson
}

func (s *lessonRescheduleRepositoryStub) GetLessonByID(context.Context, int64) (domain.Lesson, error) {
	s.getCalls++
	return s.lesson, s.getErr
}

func (s *lessonRescheduleRepositoryStub) RescheduleLesson(_ context.Context, lesson domain.Lesson) (domain.Lesson, error) {
	s.updateCalls++
	s.updated = lesson
	if s.updateErr != nil {
		return domain.Lesson{}, s.updateErr
	}
	lesson.Version++
	return lesson, nil
}

func TestLessonRescheduleService(t *testing.T) {
	now := time.Date(2027, time.March, 1, 10, 0, 0, 0, time.UTC)
	newDate := now.Add(48 * time.Hour)
	lesson := domain.NewLesson(42, now.Add(24*time.Hour), "Zoom", "https://zoom.us/j/123")
	lesson.ID = 7
	lesson.Version = 3
	repository := &lessonRescheduleRepositoryStub{lesson: lesson}
	service := NewLessonRescheduleService(repository)
	service.now = func() time.Time { return now }

	got, err := service.RescheduleLesson(context.Background(), lesson.ID, newDate)
	if err != nil {
		t.Fatalf("RescheduleLesson() error = %v", err)
	}
	if !got.DateTime.Equal(newDate) || got.Version != 4 {
		t.Fatalf("rescheduled lesson = %+v", got)
	}
	if repository.getCalls != 1 || repository.updateCalls != 1 {
		t.Fatalf("repository calls: get=%d update=%d", repository.getCalls, repository.updateCalls)
	}
}

func TestLessonRescheduleServiceRejectsInvalidStateAndTime(t *testing.T) {
	now := time.Date(2027, time.March, 1, 10, 0, 0, 0, time.UTC)
	lesson := domain.NewLesson(42, now.Add(time.Hour), "Zoom", "https://zoom.us/j/123")
	lesson.ID = 7
	repository := &lessonRescheduleRepositoryStub{lesson: lesson}
	service := NewLessonRescheduleService(repository)
	service.now = func() time.Time { return now }

	for _, date := range []time.Time{time.Time{}, now, now.Add(-time.Hour)} {
		if _, err := service.RescheduleLesson(context.Background(), lesson.ID, date); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("RescheduleLesson(%v) error = %v, want %v", date, err, domain.ErrInvalidArgument)
		}
	}
	if repository.getCalls != 0 || repository.updateCalls != 0 {
		t.Fatal("repository called for invalid new lesson date")
	}

	lesson.Status = domain.LessonStatusInProgress
	repository.lesson = lesson
	if _, err := service.RescheduleLesson(context.Background(), lesson.ID, now.Add(2*time.Hour)); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("reschedule in-progress lesson error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repository.updateCalls != 0 {
		t.Fatal("repository update called for a lesson that is not scheduled")
	}
}

func TestLessonRescheduleServicePropagatesRepositoryErrors(t *testing.T) {
	now := time.Now()
	lesson := domain.NewLesson(42, now.Add(time.Hour), "Zoom", "https://zoom.us/j/123")
	lesson.ID = 7

	getErr := errors.New("database unavailable")
	repository := &lessonRescheduleRepositoryStub{getErr: getErr}
	service := NewLessonRescheduleService(repository)
	if _, err := service.RescheduleLesson(context.Background(), lesson.ID, now.Add(2*time.Hour)); !errors.Is(err, getErr) {
		t.Fatalf("GetLessonByID error = %v, want %v", err, getErr)
	}

	repository = &lessonRescheduleRepositoryStub{lesson: lesson, updateErr: domain.ErrDuplicateLesson}
	service = NewLessonRescheduleService(repository)
	if _, err := service.RescheduleLesson(context.Background(), lesson.ID, now.Add(2*time.Hour)); !errors.Is(err, domain.ErrDuplicateLesson) {
		t.Fatalf("RescheduleLesson conflict error = %v, want %v", err, domain.ErrDuplicateLesson)
	}
}
