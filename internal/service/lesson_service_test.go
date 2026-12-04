package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type lessonRepositoryStub struct {
	lesson            domain.Lesson
	lessons           []domain.Lesson
	studentLessons    []domain.Lesson
	count             int64
	createErr         error
	getErr            error
	listErr           error
	studentListErr    error
	countErr          error
	upcomingErr       error
	updateErr         error
	createCalls       int
	getCalls          int
	updateCalls       int
	lastStudentID     int64
	lastPeriodFrom    time.Time
	lastPeriodTo      time.Time
	lastUpdatedLesson domain.Lesson
}

func (r *lessonRepositoryStub) CreateLesson(_ context.Context, lesson domain.Lesson) (domain.Lesson, error) {
	r.createCalls++
	if r.createErr != nil {
		return domain.Lesson{}, r.createErr
	}
	if r.lesson.ID != 0 {
		return r.lesson, nil
	}
	lesson.ID = 1
	r.lesson = lesson
	return lesson, nil
}

func (r *lessonRepositoryStub) GetLessonByID(_ context.Context, id int64) (domain.Lesson, error) {
	r.getCalls++
	if r.getErr != nil {
		return domain.Lesson{}, r.getErr
	}
	if r.lesson.ID == 0 || r.lesson.ID != id {
		return domain.Lesson{}, domain.ErrNotFound
	}
	return r.lesson, nil
}

func (r *lessonRepositoryStub) GetLessonsByPeriod(_ context.Context, from, to time.Time) ([]domain.Lesson, error) {
	r.lastPeriodFrom, r.lastPeriodTo = from, to
	return r.lessons, r.listErr
}

func (r *lessonRepositoryStub) GetStudentLessonsByPeriod(_ context.Context, studentID int64, from, to time.Time) ([]domain.Lesson, error) {
	r.lastStudentID = studentID
	r.lastPeriodFrom, r.lastPeriodTo = from, to
	return r.studentLessons, r.studentListErr
}

func (r *lessonRepositoryStub) CountStudentLessons(_ context.Context, studentID int64) (int64, error) {
	r.lastStudentID = studentID
	return r.count, r.countErr
}

func (r *lessonRepositoryStub) GetUpcomingStudentLessons(_ context.Context, studentID int64, _ time.Time) ([]domain.Lesson, error) {
	r.lastStudentID = studentID
	return r.studentLessons, r.upcomingErr
}

func (r *lessonRepositoryStub) UpdateLesson(_ context.Context, lesson domain.Lesson) (domain.Lesson, error) {
	r.updateCalls++
	r.lastUpdatedLesson = lesson
	if r.updateErr != nil {
		return domain.Lesson{}, r.updateErr
	}
	lesson.Version++
	r.lesson = lesson
	return lesson, nil
}

func newValidLesson() domain.Lesson {
	return domain.NewLesson(
		1,
		time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC),
		"Zoom",
		"https://zoom.us/j/123",
	)
}

func TestLessonServiceCreateLesson(t *testing.T) {
	t.Run("creates valid lesson", func(t *testing.T) {
		repo := &lessonRepositoryStub{}
		service := NewLessonService(repo)

		got, err := service.CreateLesson(context.Background(), newValidLesson())
		if err != nil {
			t.Fatalf("CreateLesson() error = %v", err)
		}
		if got.ID != 1 {
			t.Fatalf("lesson ID = %d, want 1", got.ID)
		}
		if repo.createCalls != 1 {
			t.Fatalf("CreateLesson calls = %d, want 1", repo.createCalls)
		}
	})

	t.Run("rejects invalid lesson before repository calls", func(t *testing.T) {
		repo := &lessonRepositoryStub{}
		service := NewLessonService(repo)
		lesson := newValidLesson()
		lesson.StudentID = 0

		_, err := service.CreateLesson(context.Background(), lesson)
		if !errors.Is(err, domain.ErrInvalidArgument) {
			t.Fatalf("CreateLesson() error = %v, want %v", err, domain.ErrInvalidArgument)
		}
		if repo.createCalls != 0 {
			t.Fatal("repository must not be called for invalid lesson")
		}
	})

	t.Run("maps database uniqueness conflict to duplicate lesson", func(t *testing.T) {
		repo := &lessonRepositoryStub{createErr: domain.ErrDuplicateLesson}
		service := NewLessonService(repo)

		_, err := service.CreateLesson(context.Background(), newValidLesson())
		if !errors.Is(err, domain.ErrDuplicateLesson) {
			t.Fatalf("CreateLesson() error = %v, want %v", err, domain.ErrDuplicateLesson)
		}
		if repo.createCalls != 1 {
			t.Fatalf("CreateLesson calls = %d, want 1", repo.createCalls)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		wantErr := errors.New("database unavailable")
		repo := &lessonRepositoryStub{createErr: wantErr}
		service := NewLessonService(repo)

		_, err := service.CreateLesson(context.Background(), newValidLesson())
		if !errors.Is(err, wantErr) {
			t.Fatalf("CreateLesson() error = %v, want wrapped %v", err, wantErr)
		}
	})
}

func TestLessonServiceGetLessonsByPeriod(t *testing.T) {
	repo := &lessonRepositoryStub{}
	service := NewLessonService(repo)
	from := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)

	if _, err := service.GetLessonsByPeriod(context.Background(), to, from); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("reversed period error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if len(repo.lessons) != 0 {
		t.Fatal("unexpected repository data")
	}
}

func TestLessonServiceGetStudentLessonsByPeriod(t *testing.T) {
	repo := &lessonRepositoryStub{
		studentLessons: []domain.Lesson{{ID: 7, StudentID: 3}},
	}
	service := NewLessonService(repo)
	ctx := context.Background()
	from := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)

	if _, err := service.GetStudentLessonsByPeriod(ctx, 0, from, to); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid student ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.GetStudentLessonsByPeriod(ctx, 3, to, from); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("reversed period error = %v, want %v", err, domain.ErrInvalidArgument)
	}

	got, err := service.GetStudentLessonsByPeriod(ctx, 3, from, to)
	if err != nil {
		t.Fatalf("GetStudentLessonsByPeriod() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != 7 {
		t.Fatalf("unexpected lessons: %#v", got)
	}
	if repo.lastStudentID != 3 {
		t.Fatalf("student ID passed to repository = %d, want 3", repo.lastStudentID)
	}
}

func TestLessonServiceStudentQueriesValidateID(t *testing.T) {
	repo := &lessonRepositoryStub{}
	service := NewLessonService(repo)
	ctx := context.Background()

	if _, err := service.CountStudentLessons(ctx, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("CountStudentLessons() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.GetUpcomingStudentLessons(ctx, -1, time.Now()); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("GetUpcomingStudentLessons() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.lastStudentID != 0 {
		t.Fatal("repository must not be called for invalid student IDs")
	}
}

func TestLessonServiceLifecycle(t *testing.T) {
	tests := []struct {
		name   string
		status domain.LessonStatus
		action func(*LessonService, context.Context, int64) (domain.Lesson, error)
		want   domain.LessonStatus
	}{
		{
			name:   "start",
			status: domain.LessonStatusScheduled,
			action: (*LessonService).StartLesson,
			want:   domain.LessonStatusInProgress,
		},
		{
			name:   "finish",
			status: domain.LessonStatusInProgress,
			action: (*LessonService).FinishLesson,
			want:   domain.LessonStatusCompleted,
		},
		{
			name:   "cancel scheduled",
			status: domain.LessonStatusScheduled,
			action: (*LessonService).CancelLesson,
			want:   domain.LessonStatusCancelled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lesson := newValidLesson()
			lesson.ID = 10
			lesson.Status = tt.status
			if tt.status == domain.LessonStatusInProgress {
				startedAt := time.Now().Add(-time.Minute)
				lesson.StartedAt = &startedAt
			}

			repo := &lessonRepositoryStub{lesson: lesson}
			service := NewLessonService(repo)

			got, err := tt.action(service, context.Background(), lesson.ID)
			if err != nil {
				t.Fatalf("lifecycle action error = %v", err)
			}
			if got.Status != tt.want {
				t.Fatalf("status = %q, want %q", got.Status, tt.want)
			}
			if repo.updateCalls != 1 {
				t.Fatalf("UpdateLesson calls = %d, want 1", repo.updateCalls)
			}
		})
	}
}

func TestLessonServiceLifecyclePropagatesErrors(t *testing.T) {
	wantErr := errors.New("database error")
	repo := &lessonRepositoryStub{getErr: wantErr}
	service := NewLessonService(repo)

	if _, err := service.StartLesson(context.Background(), 1); !errors.Is(err, wantErr) {
		t.Fatalf("StartLesson() error = %v, want wrapped %v", err, wantErr)
	}

	lesson := newValidLesson()
	lesson.ID = 1
	repo = &lessonRepositoryStub{lesson: lesson, updateErr: wantErr}
	service = NewLessonService(repo)

	if _, err := service.StartLesson(context.Background(), 1); !errors.Is(err, wantErr) {
		t.Fatalf("StartLesson() update error = %v, want wrapped %v", err, wantErr)
	}
}

 
func TestLessonServiceRejectsPastCreationTime(t *testing.T) {
	now := time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC)
	repository := &lessonRepositoryStub{}
	lessonService := NewLessonService(repository)
	lessonService.now = func() time.Time { return now }

	lesson := newValidLesson()
	lesson.DateTime = now.Add(-time.Minute)
	if _, err := lessonService.CreateLesson(context.Background(), lesson); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("CreateLesson() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repository.createCalls != 0 {
		t.Fatal("repository called for a past lesson")
	}
}
