package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestStudentValidate(t *testing.T) {
	tests := []struct {
		name    string
		student Student
		wantErr bool
	}{
		{
			name: "valid student",
			student: Student{
				TelegramID: 123456789,
				Name:       "Alex",
			},
		},
		{
			name: "zero Telegram ID",
			student: Student{
				TelegramID: 0,
				Name:       "Alex",
			},
			wantErr: true,
		},
		{
			name: "negative Telegram ID",
			student: Student{
				TelegramID: -1,
				Name:       "Alex",
			},
			wantErr: true,
		},
		{
			name: "empty name",
			student: Student{
				TelegramID: 123,
				Name:       "",
			},
			wantErr: true,
		},
		{
			name: "whitespace name",
			student: Student{
				TelegramID: 123,
				Name:       "   ",
			},
			wantErr: true,
		},
		{
			name: "name exceeds maximum length",
			student: Student{
				TelegramID: 123,
				Name:       strings.Repeat("a", 101),
			},
			wantErr: true,
		},
		{
			name: "name uses Unicode characters",
			student: Student{
				TelegramID: 123,
				Name:       "Алексей",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			student := tt.student
			err := student.Validate()

			if tt.wantErr && !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("Validate() error = %v, want %v", err, ErrInvalidArgument)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestStudentValidateTrimsName(t *testing.T) {
	student := Student{
		TelegramID: 123,
		Name:       "  Alex  ",
	}

	if err := student.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	if student.Name != "Alex" {
		t.Fatalf("name = %q, want %q", student.Name, "Alex")
	}
}
