package service

import (
	"context"
	"errors"
	"testing"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type studentRepositoryStub struct {
	student       domain.Student
	students      []domain.Student
	createErr     error
	getErr        error
	listErr       error
	updateErr     error
	activeErr     error
	createCalls   int
	getIDCalls    int
	getTGIDCalls  int
	listCalls     int
	updateCalls   int
	activeCalls   int
	lastName      string
	lastStudentID int64
	lastActive    bool
}

func (r *studentRepositoryStub) CreateStudent(_ context.Context, student domain.Student) (domain.Student, error) {
	r.createCalls++
	if r.createErr != nil {
		return domain.Student{}, r.createErr
	}
	student.ID = 1
	r.student = student
	return student, nil
}

func (r *studentRepositoryStub) GetStudentByID(_ context.Context, studentID int64) (domain.Student, error) {
	r.getIDCalls++
	r.lastStudentID = studentID
	return r.student, r.getErr
}

func (r *studentRepositoryStub) GetStudentByTelegramID(_ context.Context, telegramID int64) (domain.Student, error) {
	r.getTGIDCalls++
	r.lastStudentID = telegramID
	return r.student, r.getErr
}

func (r *studentRepositoryStub) GetStudents(_ context.Context, isActive bool) ([]domain.Student, error) {
	r.listCalls++
	r.lastActive = isActive
	return r.students, r.listErr
}

func (r *studentRepositoryStub) UpdateStudentName(_ context.Context, name string, studentID int64) (domain.Student, error) {
	r.updateCalls++
	r.lastName, r.lastStudentID = name, studentID
	if r.updateErr != nil {
		return domain.Student{}, r.updateErr
	}
	r.student.Name = name
	return r.student, nil
}

func (r *studentRepositoryStub) SetStudentActive(_ context.Context, isActive bool, studentID int64) (domain.Student, error) {
	r.activeCalls++
	r.lastActive, r.lastStudentID = isActive, studentID
	if r.activeErr != nil {
		return domain.Student{}, r.activeErr
	}
	r.student.IsActive = isActive
	return r.student, nil
}

func TestStudentServiceCreateStudent(t *testing.T) {
	repo := &studentRepositoryStub{}
	service := NewStudentService(repo)
	student := domain.Student{TelegramID: 123, Name: "Alex"}

	got, err := service.CreateStudent(context.Background(), student)
	if err != nil {
		t.Fatalf("CreateStudent() error = %v", err)
	}
	if got.ID != 1 || got.Name != "Alex" {
		t.Fatalf("unexpected student: %#v", got)
	}
	if repo.createCalls != 1 {
		t.Fatalf("CreateStudent repository calls = %d, want 1", repo.createCalls)
	}

	invalid := domain.Student{TelegramID: 0, Name: "Alex"}
	if _, err := service.CreateStudent(context.Background(), invalid); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid student error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.createCalls != 1 {
		t.Fatal("repository must not be called for invalid student")
	}
}

func TestStudentServiceGetStudentValidatesIDs(t *testing.T) {
	repo := &studentRepositoryStub{}
	service := NewStudentService(repo)
	ctx := context.Background()

	if _, err := service.GetStudentByID(ctx, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("GetStudentByID() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.GetStudentByTelegramID(ctx, -1); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("GetStudentByTelegramID() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.getIDCalls != 0 || repo.getTGIDCalls != 0 {
		t.Fatal("repository must not be called for invalid IDs")
	}
}

func TestStudentServiceGetStudents(t *testing.T) {
	repo := &studentRepositoryStub{
		students: []domain.Student{{ID: 1, TelegramID: 123, Name: "Alex", IsActive: true}},
	}
	service := NewStudentService(repo)

	got, err := service.GetStudents(context.Background(), true)
	if err != nil {
		t.Fatalf("GetStudents() error = %v", err)
	}
	if len(got) != 1 || !got[0].IsActive {
		t.Fatalf("unexpected students: %#v", got)
	}
	if !repo.lastActive {
		t.Fatal("expected active filter to be forwarded")
	}
}

func TestStudentServiceUpdateStudentName(t *testing.T) {
	repo := &studentRepositoryStub{}
	service := NewStudentService(repo)

	if _, err := service.UpdateStudentName(context.Background(), "Alex", 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid student ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.UpdateStudentName(context.Background(), "  ", 1); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid name error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.updateCalls != 0 {
		t.Fatal("repository must not be called for invalid update")
	}

	if _, err := service.UpdateStudentName(context.Background(), "  Alex  ", 1); err != nil {
		t.Fatalf("UpdateStudentName() error = %v", err)
	}
	if repo.lastName != "Alex" || repo.lastStudentID != 1 {
		t.Fatalf("repository received name=%q studentID=%d, want Alex and 1", repo.lastName, repo.lastStudentID)
	}
}

func TestStudentServiceSetStudentActive(t *testing.T) {
	repo := &studentRepositoryStub{}
	service := NewStudentService(repo)

	if _, err := service.SetStudentActive(context.Background(), false, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid student ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.activeCalls != 0 {
		t.Fatal("repository must not be called for invalid student ID")
	}

	if _, err := service.SetStudentActive(context.Background(), false, 8); err != nil {
		t.Fatalf("SetStudentActive() error = %v", err)
	}
	if repo.lastActive || repo.lastStudentID != 8 {
		t.Fatalf("repository received active=%t studentID=%d, want false and 8", repo.lastActive, repo.lastStudentID)
	}
}
