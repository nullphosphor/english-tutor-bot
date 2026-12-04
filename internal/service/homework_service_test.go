package service

import (
	"context"
	"errors"
	"strings"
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
	submitErr     error
	reviewErr     error
	createCalls   int
	getCalls      int
	listCalls     int
	updateCalls   int
	deleteCalls    int
	submitCalls    int
	reviewCalls    int
	lastHomeworkID int64
	lastStudentID  int64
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

func (r *homeworkRepositoryStub) SubmitHomework(_ context.Context, homeworkID, studentID, version int64) (domain.Homework, error) {
	r.submitCalls++
	r.lastHomeworkID, r.lastStudentID, r.lastVersion = homeworkID, studentID, version
	if r.submitErr != nil { return domain.Homework{}, r.submitErr }
	if r.homework.ID != homeworkID || r.homework.StudentID != studentID || r.homework.Version != version || r.homework.Status != domain.HomeworkStatusPending {
		return domain.Homework{}, domain.ErrConflict
	}
	now := time.Now()
	r.homework.Status, r.homework.SubmittedAt = domain.HomeworkStatusSubmitted, &now
	r.homework.Version++
	return r.homework, nil
}

func (r *homeworkRepositoryStub) SubmitHomeworkWithText(
	ctx context.Context,
	homeworkID, studentID, version int64,
	submissionText string,
) (domain.Homework, error) {
	homework, err := r.SubmitHomework(ctx, homeworkID, studentID, version)
	if err != nil {
		return domain.Homework{}, err
	}
	homework.SubmissionText = submissionText
	r.homework.SubmissionText = submissionText
	return homework, nil
}

func (r *homeworkRepositoryStub) ReviewHomework(_ context.Context, homeworkID, version int64) (domain.Homework, error) {
	r.reviewCalls++
	r.lastHomeworkID, r.lastVersion = homeworkID, version
	if r.reviewErr != nil { return domain.Homework{}, r.reviewErr }
	if r.homework.ID != homeworkID || r.homework.Version != version || r.homework.Status != domain.HomeworkStatusSubmitted {
		return domain.Homework{}, domain.ErrConflict
	}
	now := time.Now()
	r.homework.Status, r.homework.ReviewedAt = domain.HomeworkStatusReviewed, &now
	r.homework.Version++
	return r.homework, nil
}

func (r *homeworkRepositoryStub) ReviewHomeworkWithFeedback(
	ctx context.Context,
	homeworkID, version int64,
	feedback string,
) (domain.Homework, error) {
	homework, err := r.ReviewHomework(ctx, homeworkID, version)
	if err != nil {
		return domain.Homework{}, err
	}
	homework.ReviewFeedback = feedback
	r.homework.ReviewFeedback = feedback
	return homework, nil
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

func TestHomeworkServiceSubmitAndReviewLifecycle(t *testing.T) {
	repo := &homeworkRepositoryStub{homework: domain.Homework{
		ID: 7, StudentID: 42, Version: 1, Status: domain.HomeworkStatusPending,
	}}
	svc := NewHomeworkService(repo)
	ctx := context.Background()

	for _, args := range [][3]int64{{0, 42, 1}, {7, 0, 1}, {7, 42, 0}} {
		if _, err := svc.SubmitHomework(ctx, args[0], args[1], args[2]); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("SubmitHomework(%v) error = %v, want %v", args, err, domain.ErrInvalidArgument)
		}
	}
	if repo.submitCalls != 0 { t.Fatal("repository called for invalid submission arguments") }

	submitted, err := svc.SubmitHomework(ctx, 7, 42, 1)
	if err != nil { t.Fatalf("SubmitHomework() error = %v", err) }
	if submitted.Status != domain.HomeworkStatusSubmitted || submitted.SubmittedAt == nil || submitted.ReviewedAt != nil || submitted.Version != 2 {
		t.Fatalf("submitted homework = %+v, unexpected state", submitted)
	}
	if _, err := svc.SubmitHomework(ctx, 7, 42, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("repeated SubmitHomework() error = %v, want %v", err, domain.ErrConflict)
	}

	if _, err := svc.ReviewHomework(ctx, 0, 2); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("ReviewHomework() invalid ID error = %v", err)
	}
	if _, err := svc.ReviewHomework(ctx, 7, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("ReviewHomework() invalid version error = %v", err)
	}
	if repo.reviewCalls != 0 { t.Fatal("repository called for invalid review arguments") }

	reviewed, err := svc.ReviewHomework(ctx, 7, 2)
	if err != nil { t.Fatalf("ReviewHomework() error = %v", err) }
	if reviewed.Status != domain.HomeworkStatusReviewed || reviewed.SubmittedAt == nil || reviewed.ReviewedAt == nil || reviewed.Version != 3 {
		t.Fatalf("reviewed homework = %+v, unexpected state", reviewed)
	}
	if _, err := svc.ReviewHomework(ctx, 7, 2); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("repeated ReviewHomework() error = %v, want %v", err, domain.ErrConflict)
	}
}

func TestHomeworkServiceSubmitHomeworkWithText(t *testing.T) {
	repository := &homeworkRepositoryStub{
		homework: domain.Homework{
			ID: 7, StudentID: 42, Version: 1, Status: domain.HomeworkStatusPending,
		},
	}
	homeworkService := NewHomeworkService(repository)

	submitted, err := homeworkService.SubmitHomeworkWithText(
		context.Background(), 7, 42, 1, "  My completed answer  ",
	)
	if err != nil {
		t.Fatalf("SubmitHomeworkWithText() error = %v", err)
	}
	if submitted.SubmissionText != "My completed answer" {
		t.Fatalf("SubmissionText = %q, want trimmed answer", submitted.SubmissionText)
	}
	if repository.homework.SubmissionText != "My completed answer" {
		t.Fatalf("stored SubmissionText = %q", repository.homework.SubmissionText)
	}

	for _, test := range []struct {
		homeworkID int64
		studentID int64
		version int64
		answer string
	}{
		{0, 42, 1, "answer"},
		{7, 0, 1, "answer"},
		{7, 42, 0, "answer"},
		{7, 42, 1, "   "},
		{7, 42, 1, strings.Repeat("x", 3501)},
	} {
		before := repository.submitCalls
		if _, err := homeworkService.SubmitHomeworkWithText(
			context.Background(), test.homeworkID, test.studentID, test.version, test.answer,
		); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("SubmitHomeworkWithText(%d, %d, %d) error = %v, want %v",
				test.homeworkID, test.studentID, test.version, err, domain.ErrInvalidArgument)
		}
		if repository.submitCalls != before {
			t.Error("repository called for invalid written submission")
		}
	}
}


func TestHomeworkServiceReviewHomeworkWithFeedback(t *testing.T) {
	repository := &homeworkRepositoryStub{
		homework: domain.Homework{
			ID: 7, StudentID: 42, Version: 3, Status: domain.HomeworkStatusSubmitted,
		},
	}
	homeworkService := NewHomeworkService(repository)

	reviewed, err := homeworkService.ReviewHomeworkWithFeedback(
		context.Background(), 7, 3, "  Great work. Review the third answer once more.  ",
	)
	if err != nil {
		t.Fatalf("ReviewHomeworkWithFeedback() error = %v", err)
	}
	const want = "Great work. Review the third answer once more."
	if reviewed.ReviewFeedback != want || repository.homework.ReviewFeedback != want {
		t.Fatalf("review feedback = %q, stored = %q, want %q",
			reviewed.ReviewFeedback, repository.homework.ReviewFeedback, want)
	}
	if reviewed.Status != domain.HomeworkStatusReviewed || reviewed.ReviewedAt == nil || reviewed.Version != 4 {
		t.Fatalf("reviewed homework = %+v, unexpected state", reviewed)
	}

	before := repository.reviewCalls
	for _, test := range []struct {
		homeworkID int64
		version int64
		feedback string
	}{
		{0, 3, "feedback"},
		{7, 0, "feedback"},
		{7, 3, strings.Repeat("x", 2001)},
	} {
		if _, err := homeworkService.ReviewHomeworkWithFeedback(
			context.Background(), test.homeworkID, test.version, test.feedback,
		); !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("ReviewHomeworkWithFeedback(%d, %d) error = %v, want %v",
				test.homeworkID, test.version, err, domain.ErrInvalidArgument)
		}
	}
	if repository.reviewCalls != before {
		t.Fatal("repository called for invalid review feedback")
	}
}

 
func TestHomeworkServiceRejectsPastDeadlines(t *testing.T) {
	now := time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC)
	repository := &homeworkRepositoryStub{}
	homeworkService := NewHomeworkService(repository)
	homeworkService.now = func() time.Time { return now }

	homework := validHomeworkForService()
	past := now.Add(-time.Minute)
	homework.DueAt = &past
	if _, err := homeworkService.CreateHomework(context.Background(), homework); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("CreateHomework() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repository.createCalls != 0 {
		t.Fatal("repository called for an expired homework deadline")
	}

	homework.ID, homework.Version = 1, 1
	if _, err := homeworkService.UpdateHomework(context.Background(), homework); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("UpdateHomework() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repository.updateCalls != 0 {
		t.Fatal("repository called for an expired updated deadline")
	}
}
