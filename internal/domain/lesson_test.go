package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func validLesson() Lesson {
	return NewLesson(
		1,
		time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC),
		"Zoom",
		"https://zoom.us/j/123456",
	)
}

func TestLessonValidate(t *testing.T) {
	tests := []struct {
		name    string
		prepare func() Lesson
		wantErr bool
	}{
		{
			name: "valid lesson",
			prepare: func() Lesson {
				return validLesson()
			},
		},
		{
			name: "invalid student ID",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.StudentID = 0
				return lesson
			},
			wantErr: true,
		},
		{
			name: "zero date",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.DateTime = time.Time{}
				return lesson
			},
			wantErr: true,
		},
		{
			name: "unsupported platform",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.Platform = "Unsupported"
				return lesson
			},
			wantErr: true,
		},
		{
			name: "empty URL",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.URL = ""
				return lesson
			},
			wantErr: true,
		},
		{
			name: "whitespace URL",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.URL = "   "
				return lesson
			},
			wantErr: true,
		},
		{
			name: "URL exceeds maximum length",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.URL = "https://zoom.us/" + strings.Repeat("x", 2048)
				return lesson
			},
			wantErr: true,
		},
		{
			name: "invalid status",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.Status = "unknown"
				return lesson
			},
			wantErr: true,
		},
		{
			name: "Google Meet",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.Platform = "Google Meet"
				lesson.URL = "https://meet.google.com/abc-defg-hij"
				return lesson
			},
		},
		{
			name: "Yandex Telemost",
			prepare: func() Lesson {
				lesson := validLesson()
				lesson.Platform = "Yandex Telemost"
				lesson.URL = "https://telemost.yandex.ru/j/123"
				return lesson
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lesson := tt.prepare()
			err := lesson.Validate()

			if tt.wantErr && !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("Validate() error = %v, want %v", err, ErrInvalidArgument)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestLessonStartLesson(t *testing.T) {
	lesson := validLesson()

	if err := lesson.StartLesson(); err != nil {
		t.Fatalf("StartLesson() error = %v", err)
	}

	if lesson.Status != LessonStatusInProgress {
		t.Fatalf("status = %q, want %q", lesson.Status, LessonStatusInProgress)
	}
	if lesson.StartedAt == nil {
		t.Fatal("StartedAt is nil after starting a lesson")
	}
	if lesson.FinishedAt != nil {
		t.Fatal("FinishedAt must be nil after starting a lesson")
	}

	if err := lesson.StartLesson(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("second StartLesson() error = %v, want %v", err, ErrInvalidArgument)
	}
}

func TestLessonFinishLesson(t *testing.T) {
	lesson := validLesson()

	if err := lesson.FinishLesson(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("FinishLesson() for scheduled lesson error = %v, want %v", err, ErrInvalidArgument)
	}

	if err := lesson.StartLesson(); err != nil {
		t.Fatalf("StartLesson() error = %v", err)
	}

	startedAt := *lesson.StartedAt
	if err := lesson.FinishLesson(); err != nil {
		t.Fatalf("FinishLesson() error = %v", err)
	}

	if lesson.Status != LessonStatusCompleted {
		t.Fatalf("status = %q, want %q", lesson.Status, LessonStatusCompleted)
	}
	if lesson.FinishedAt == nil {
		t.Fatal("FinishedAt is nil after finishing a lesson")
	}
	if lesson.FinishedAt.Before(startedAt) {
		t.Fatal("FinishedAt is before StartedAt")
	}
	if err := lesson.FinishLesson(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("second FinishLesson() error = %v, want %v", err, ErrInvalidArgument)
	}
}

func TestLessonCancelLesson(t *testing.T) {
	t.Run("cancel scheduled lesson", func(t *testing.T) {
		lesson := validLesson()

		if err := lesson.CancelLesson(); err != nil {
			t.Fatalf("CancelLesson() error = %v", err)
		}
		if lesson.Status != LessonStatusCancelled {
			t.Fatalf("status = %q, want %q", lesson.Status, LessonStatusCancelled)
		}
		if lesson.StartedAt != nil || lesson.FinishedAt != nil {
			t.Fatal("timestamps must remain nil when a scheduled lesson is cancelled")
		}
	})

	t.Run("cancel in-progress lesson", func(t *testing.T) {
		lesson := validLesson()
		if err := lesson.StartLesson(); err != nil {
			t.Fatalf("StartLesson() error = %v", err)
		}

		if err := lesson.CancelLesson(); err != nil {
			t.Fatalf("CancelLesson() error = %v", err)
		}
		if lesson.Status != LessonStatusCancelled {
			t.Fatalf("status = %q, want %q", lesson.Status, LessonStatusCancelled)
		}
		if lesson.StartedAt == nil || lesson.FinishedAt == nil {
			t.Fatal("both timestamps must be set after cancelling an in-progress lesson")
		}
		if lesson.FinishedAt.Before(*lesson.StartedAt) {
			t.Fatal("FinishedAt is before StartedAt")
		}
	})

	t.Run("cannot cancel completed lesson", func(t *testing.T) {
		lesson := validLesson()
		if err := lesson.StartLesson(); err != nil {
			t.Fatalf("StartLesson() error = %v", err)
		}
		if err := lesson.FinishLesson(); err != nil {
			t.Fatalf("FinishLesson() error = %v", err)
		}

		if err := lesson.CancelLesson(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("CancelLesson() error = %v, want %v", err, ErrInvalidArgument)
		}
	})

	t.Run("cannot cancel already cancelled lesson", func(t *testing.T) {
		lesson := validLesson()
		if err := lesson.CancelLesson(); err != nil {
			t.Fatalf("first CancelLesson() error = %v", err)
		}

		if err := lesson.CancelLesson(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("second CancelLesson() error = %v, want %v", err, ErrInvalidArgument)
		}
	})
}
