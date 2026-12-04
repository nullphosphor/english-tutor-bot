package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func validHomework() Homework {
	dueAt := time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC)
	return NewHomework(1, "Unit 1", "Complete exercises 1–5", &dueAt)
}

func TestHomeworkValidate(t *testing.T) {
	tests := []struct {
		name    string
		prepare func() Homework
		wantErr bool
	}{
		{
			name: "valid homework",
			prepare: func() Homework {
				return validHomework()
			},
		},
		{
			name: "invalid student ID",
			prepare: func() Homework {
				homework := validHomework()
				homework.StudentID = 0
				return homework
			},
			wantErr: true,
		},
		{
			name: "title too short",
			prepare: func() Homework {
				homework := validHomework()
				homework.Title = "ab"
				return homework
			},
			wantErr: true,
		},
		{
			name: "title too long",
			prepare: func() Homework {
				homework := validHomework()
				homework.Title = strings.Repeat("a", 31)
				return homework
			},
			wantErr: true,
		},
		{
			name: "description too short",
			prepare: func() Homework {
				homework := validHomework()
				homework.Description = "ab"
				return homework
			},
			wantErr: true,
		},
		{
			name: "description too long",
			prepare: func() Homework {
				homework := validHomework()
				homework.Description = strings.Repeat("a", 3501)
				return homework
			},
			wantErr: true,
		},
		{
			name: "title containing only spaces",
			prepare: func() Homework {
				homework := validHomework()
				homework.Title = "   "
				return homework
			},
			wantErr: true,
		},
		{
			name: "description containing only spaces",
			prepare: func() Homework {
				homework := validHomework()
				homework.Description = "   "
				return homework
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			homework := tt.prepare()
			err := homework.Validate()

			if tt.wantErr && !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("Validate() error = %v, want %v", err, ErrInvalidArgument)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestHomeworkValidateTrimsText(t *testing.T) {
	homework := NewHomework(1, "  Unit 1  ", "  Complete exercises  ", nil)

	if err := homework.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	if homework.Title != "Unit 1" {
		t.Fatalf("title = %q, want %q", homework.Title, "Unit 1")
	}
	if homework.Description != "Complete exercises" {
		t.Fatalf("description = %q, want %q", homework.Description, "Complete exercises")
	}
}

func TestHomeworkValidateCountsRunes(t *testing.T) {
	homework := NewHomework(1, strings.Repeat("я", 30), strings.Repeat("я", 3500), nil)

	if err := homework.Validate(); err != nil {
		t.Fatalf("Validate() should accept maximum rune lengths, got %v", err)
	}
}

func TestHomeworkStatusIsValid(t *testing.T) {
	tests := []struct {
		status HomeworkStatus
		want bool
	}{
		{HomeworkStatusPending, true},
		{HomeworkStatusSubmitted, true},
		{HomeworkStatusReviewed, true},
		{HomeworkStatus("unknown"), false},
	}
	for _, tt := range tests {
		if got := tt.status.IsValid(); got != tt.want {
			t.Errorf("HomeworkStatus(%q).IsValid() = %t, want %t", tt.status, got, tt.want)
		}
	}
}
