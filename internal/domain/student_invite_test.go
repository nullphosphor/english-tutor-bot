package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestStudentInviteValidate(t *testing.T) {
	tests := []struct {
		name    string
		invite  StudentInvite
		wantErr bool
	}{
		{
			name: "valid invitation",
			invite: StudentInvite{
				StudentName: "Alex",
				TokenHash:   "hash",
				ExpiresAt:   time.Now().Add(time.Hour),
			},
		},
		{
			name: "empty student name",
			invite: StudentInvite{
				StudentName: "",
			},
			wantErr: true,
		},
		{
			name: "whitespace student name",
			invite: StudentInvite{
				StudentName: "   ",
			},
			wantErr: true,
		},
		{
			name: "name exceeds maximum length",
			invite: StudentInvite{
				StudentName: strings.Repeat("a", 101),
			},
			wantErr: true,
		},
		{
			name: "Unicode student name",
			invite: StudentInvite{
				StudentName: "Алексей",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invite := tt.invite
			err := invite.Validate()

			if tt.wantErr && !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("Validate() error = %v, want %v", err, ErrInvalidArgument)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestStudentInviteValidateTrimsName(t *testing.T) {
	invite := StudentInvite{StudentName: "  Alex  "}

	if err := invite.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	if invite.StudentName != "Alex" {
		t.Fatalf("student name = %q, want %q", invite.StudentName, "Alex")
	}
}
