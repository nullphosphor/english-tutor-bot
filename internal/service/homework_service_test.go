package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type homeworkRepositoryStub struct {
	homework      domain.Homework
	homeworks     []domain.Homework
	createErr     error
	getErr        error
	listErr       error
	updateErr     error
	deleteErr     error
	createCalls   int
	getCalls      int
	listCalls     int
	updateCalls   int
	deleteCalls   int
	lastStudentID int64
	lastHomework  domain.Homework
	lastVersion   int64
}

func (r *homeworkRepositoryStub) CreateHomework(_ context.Context, homework domain.Homework) (domain.Homework, error) {
	r.createCalls++
	r.lastHomework = homework
	if r.createErr != nil {
		return domain.Homework{}, r.createErr
	}
	homework.ID = 1
	homework.Version = 1
	r.homework = homework
	return homework, nil
}

func (r *homeworkRepositoryStub) GetHomeworkByID(_ context.Context, id int64) (domain.Homework, error) {
	r.getCalls++
	if r.getErr != nil {
		return domain.Homework{}, r.getErr
	}
	if r.homework.ID == 0 || r.homework.ID != id {
		return domain.Homework{}, domain.ErrNotFound
	}
	return r.homework, nil
}

func (r *homeworkRepositoryStub) GetHomeworksByStudentID(_ context.Context, studentID int64) ([]domain.Homework, error) {
	r.listCalls++
	r.lastStudentID = studentID
	return r.homeworks, r.listErr
}

func (r *homeworkRepositoryStub) UpdateHomework(_ context.Context, homework domain.Homework) (domain.Homework, error) {
	r.updateCalls++
	r.lastHomework = homework
	if r.updateErr != nil {
		return domain.Homework{}, r.updateErr
	}
	homework.Version++
	r.homework = homework
	return homework, nil
}

func (r *homeworkRepositoryStub) DeleteHomework(_ context.Context, homeworkID, version int64) error {
	r.deleteCalls++
	r.lastVersion = version
	if r.deleteErr != nil {
		return r.deleteErr
	}
	if r.homework.ID != 0 && r.homework.ID != homeworkID {
		return domain.ErrNotFound
	}
	return nil
}

func validHomeworkForService() domain.Homework {
	dueAt := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	return domain.NewHomework(1, "Unit 1", "Complete exercises 1–5", &dueAt)
}

func TestHomeworkServiceCreateHomework(t *testing.T) {
	t.Run("creates valid homework", func(t *testing.T) {
		repo := &homeworkRepositoryStub{}
		service := NewHomeworkService(repo)

		got, err := service.CreateHomework(context.Background(), validHomeworkForService())
		if err != nil {
			t.Fatalf("CreateHomework() error = %v", err)
		}
		if got.ID != 1 || got.Version != 1 {
			t.Fatalf("unexpected created homework: %#v", got)
		}
		if repo.createCalls != 1 {
			t.Fatalf("CreateHomework repository calls = %d, want 1", repo.createCalls)
		}
	})

	t.Run("rejects invalid homework", func(t *testing.T) {
		repo := &homeworkRepositoryStub{}
		service := NewHomeworkService(repo)
		homework := validHomeworkForService()
		homework.Title = "x"

		_, err := service.CreateHomework(context.Background(), homework)
		if !errors.Is(err, domain.ErrInvalidArgument) {
			t.Fatalf("CreateHomework() error = %v, want %v", err, domain.ErrInvalidArgument)
		}
		if repo.createCalls != 0 {
			t.Fatal("repository must not be called for invalid homework")
		}
	})
}

func TestHomeworkServiceGetHomeworkByID(t *testing.T) {
	repo := &homeworkRepositoryStub{
		homework: domain.Homework{ID: 5, StudentID: 2},
	}
	service := NewHomeworkService(repo)

	if _, err := service.GetHomeworkByID(context.Background(), 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.getCalls != 0 {
		t.Fatal("repository must not be called for invalid ID")
	}

	got, err := service.GetHomeworkByID(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetHomeworkByID() error = %v", err)
	}
	if got.ID != 5 {
		t.Fatalf("homework ID = %d, want 5", got.ID)
	}
}

func TestHomeworkServiceGetHomeworksByStudentID(t *testing.T) {
	repo := &homeworkRepositoryStub{
		homeworks: []domain.Homework{{ID: 1, StudentID: 4}},
	}
	service := NewHomeworkService(repo)

	if _, err := service.GetHomeworksByStudentID(context.Background(), -1); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid student ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.listCalls != 0 {
		t.Fatal("repository must not be called for invalid student ID")
	}

	got, err := service.GetHomeworksByStudentID(context.Background(), 4)
	if err != nil {
		t.Fatalf("GetHomeworksByStudentID() error = %v", err)
	}
	if len(got) != 1 || got[0].StudentID != 4 {
		t.Fatalf("unexpected homeworks: %#v", got)
	}
}

func TestHomeworkServiceUpdateHomework(t *testing.T) {
	tests := []struct {
		name     string
		prepare  func() domain.Homework
		wantErr  error
	}{
		{
			name: "invalid homework ID",
			prepare: func() domain.Homework {
				h := validHomeworkForService()
				h.ID = 0
				h.Version = 1
				return h
			},
			wantErr: domain.ErrInvalidArgument,
		},
		{
			name: "invalid version",
			prepare: func() domain.Homework {
				h := validHomeworkForService()
				h.ID = 1
				return h
			},
			wantErr: domain.ErrInvalidArgument,
		},
		{
			name: "invalid homework content",
			prepare: func() domain.Homework {
				h := validHomeworkForService()
				h.ID, h.Version = 1, 1
				h.Description = " "
				return h
			},
			wantErr: domain.ErrInvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &homeworkRepositoryStub{}
			service := NewHomeworkService(repo)

			_, err := service.UpdateHomework(context.Background(), tt.prepare())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateHomework() error = %v, want %v", err, tt.wantErr)
			}
			if repo.updateCalls != 0 {
				t.Fatal("repository must not be called for invalid homework")
			}
		})
	}

	t.Run("updates valid homework", func(t *testing.T) {
		repo := &homeworkRepositoryStub{}
		service := NewHomeworkService(repo)
		homework := validHomeworkForService()
		homework.ID, homework.Version = 3, 2

		got, err := service.UpdateHomework(context.Background(), homework)
		if err != nil {
			t.Fatalf("UpdateHomework() error = %v", err)
		}
		if repo.updateCalls != 1 {
			t.Fatalf("UpdateHomework calls = %d, want 1", repo.updateCalls)
		}
		if got.Version != 3 {
			t.Fatalf("updated version = %d, want 3", got.Version)
		}
	})
}

func TestHomeworkServiceDeleteHomework(t *testing.T) {
	repo := &homeworkRepositoryStub{}
	service := NewHomeworkService(repo)
	ctx := context.Background()

	if err := service.DeleteHomework(ctx, 0, 1); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid homework ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if err := service.DeleteHomework(ctx, 1, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid version error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.deleteCalls != 0 {
		t.Fatal("repository must not be called for invalid arguments")
	}

	if err := service.DeleteHomework(ctx, 1, 2); err != nil {
		t.Fatalf("DeleteHomework() error = %v", err)
	}
	if repo.deleteCalls != 1 || repo.lastVersion != 2 {
		t.Fatalf("delete calls=%d version=%d, want 1 and 2", repo.deleteCalls, repo.lastVersion)
	}
}
