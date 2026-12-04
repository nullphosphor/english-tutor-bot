package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

type homeworkAnswerRepositoryStub struct {
	homework domain.Homework
	getErr error
	submitErr error
	reviewErr error
	getCalls int
	submitCalls int
	reviewCalls int
	gotFeedback string
	gotHomeworkID int64
	gotStudentID int64
	gotVersion int64
	gotAnswer string
}

func (s *homeworkAnswerRepositoryStub) CreateHomework(context.Context, domain.Homework) (domain.Homework, error) {
	return domain.Homework{}, nil
}
func (s *homeworkAnswerRepositoryStub) GetHomeworkByID(_ context.Context, id int64) (domain.Homework, error) {
	s.getCalls++
	if s.getErr != nil {
		return domain.Homework{}, s.getErr
	}
	if s.homework.ID != id {
		return domain.Homework{}, domain.ErrNotFound
	}
	return s.homework, nil
}
func (s *homeworkAnswerRepositoryStub) GetHomeworksByStudentID(context.Context, int64) ([]domain.Homework, error) {
	return nil, nil
}
func (s *homeworkAnswerRepositoryStub) SubmitHomework(context.Context, int64, int64, int64) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}
func (s *homeworkAnswerRepositoryStub) SubmitHomeworkWithText(
	_ context.Context,
	homeworkID, studentID, version int64,
	answer string,
) (domain.Homework, error) {
	s.submitCalls++
	s.gotHomeworkID, s.gotStudentID, s.gotVersion, s.gotAnswer = homeworkID, studentID, version, answer
	if s.submitErr != nil {
		return domain.Homework{}, s.submitErr
	}
	updated := s.homework
	updated.SubmissionText = answer
	updated.Status = domain.HomeworkStatusSubmitted
	updated.Version++
	return updated, nil
}
func (s *homeworkAnswerRepositoryStub) ReviewHomework(context.Context, int64, int64) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (s *homeworkAnswerRepositoryStub) ReviewHomeworkWithFeedback(
	_ context.Context,
	homeworkID, version int64,
	feedback string,
) (domain.Homework, error) {
	s.reviewCalls++
	s.gotFeedback = feedback
	if s.reviewErr != nil {
		return domain.Homework{}, s.reviewErr
	}
	if s.homework.ID != homeworkID || s.homework.Version != version ||
		s.homework.Status != domain.HomeworkStatusSubmitted {
		return domain.Homework{}, domain.ErrConflict
	}
	s.homework.Status = domain.HomeworkStatusReviewed
	s.homework.ReviewFeedback = feedback
	s.homework.Version++
	now := time.Now()
	s.homework.ReviewedAt = &now
	return s.homework, nil
}

func (s *homeworkAnswerRepositoryStub) UpdateHomework(context.Context, domain.Homework) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}
func (s *homeworkAnswerRepositoryStub) DeleteHomework(context.Context, int64, int64) error {
	return domain.ErrConflict
}

func TestSubmitHomeworkAnswerHandlerLifecycleAndValidation(t *testing.T) {
	t.Run("submits written answer and notifies tutor", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &homeworkAnswerRepositoryStub{
			homework: domain.Homework{
				ID: 7, StudentID: 42, Version: 3, Title: "Unit 1",
				Status: domain.HomeworkStatusPending,
			},
		}
		studentService := service.NewStudentService(startStudentRepositoryStub{
			student: domain.Student{ID: 42, TelegramID: 4200, Name: "Alex", IsActive: true},
		})
		bot.SubmitHomeworkAnswerHandler(
			context.Background(),
			studentService,
			service.NewHomeworkService(repository),
			commandHandlerAdminID,
		)

		err := bot.Trigger(
			"/submit_homework",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(
				4200,
				"/submit_homework 7 My written answer",
				"7 My written answer",
			)),
		)
		if err != nil {
			t.Fatalf("trigger /submit_homework: %v", err)
		}
		if repository.submitCalls != 1 || repository.gotHomeworkID != 7 ||
			repository.gotStudentID != 42 || repository.gotVersion != 3 ||
			repository.gotAnswer != "My written answer" {
			t.Fatalf("unexpected submission repository call: %+v", repository)
		}
		got := calls()
		if len(got) != 2 {
			t.Fatalf("Telegram API calls = %d, want tutor notification and student response", len(got))
		}
		if message := sentText(t, got[0]); !strings.Contains(message, "Alex submitted a written answer") {
			t.Errorf("tutor notification = %q", message)
		}
		if message := sentText(t, got[1]); !strings.Contains(message, "submitted successfully") {
			t.Errorf("student response = %q", message)
		}
	})

	t.Run("does not allow another student's homework", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &homeworkAnswerRepositoryStub{
			homework: domain.Homework{ID: 7, StudentID: 99, Version: 1, Status: domain.HomeworkStatusPending},
		}
		studentService := service.NewStudentService(startStudentRepositoryStub{
			student: domain.Student{ID: 42, TelegramID: 4200, Name: "Alex", IsActive: true},
		})
		bot.SubmitHomeworkAnswerHandler(context.Background(), studentService, service.NewHomeworkService(repository), commandHandlerAdminID)
		if err := bot.Trigger(
			"/submit_homework",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(4200, "/submit_homework 7 answer", "7 answer")),
		); err != nil {
			t.Fatalf("trigger unauthorized homework submission: %v", err)
		}
		if repository.submitCalls != 0 {
			t.Fatal("homework submission repository called for another student's assignment")
		}
		if message := sentText(t, calls()[0]); message != "Homework not found." {
			t.Fatalf("response = %q", message)
		}
	})

	t.Run("rejects empty and oversized answer", func(t *testing.T) {
		for _, test := range []struct {
			name string
			payload string
		}{
			{name: "empty answer", payload: "7 "},
			{name: "oversized answer", payload: "7 " + strings.Repeat("x", 3501)},
		} {
			t.Run(test.name, func(t *testing.T) {
				bot, calls := newTelegramTestBot(t)
				repository := &homeworkAnswerRepositoryStub{
					homework: domain.Homework{ID: 7, StudentID: 42, Version: 1, Status: domain.HomeworkStatusPending},
				}
				studentService := service.NewStudentService(startStudentRepositoryStub{
					student: domain.Student{ID: 42, TelegramID: 4200, Name: "Alex", IsActive: true},
				})
				bot.SubmitHomeworkAnswerHandler(context.Background(), studentService, service.NewHomeworkService(repository), commandHandlerAdminID)
				if err := bot.Trigger(
					"/submit_homework",
					tele.NewContext(bot.Bot, newCommandMessageUpdate(4200, "/submit_homework "+test.payload, test.payload)),
				); err != nil {
					t.Fatalf("trigger invalid answer: %v", err)
				}
				if repository.submitCalls != 0 {
					t.Fatal("repository called for invalid written answer")
				}
				if len(calls()) != 1 {
					t.Fatalf("Telegram API calls = %d, want 1", len(calls()))
				}
			})
		}
	})

	t.Run("rejects repeated submission", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &homeworkAnswerRepositoryStub{
			homework: domain.Homework{ID: 7, StudentID: 42, Version: 2, Status: domain.HomeworkStatusSubmitted},
		}
		studentService := service.NewStudentService(startStudentRepositoryStub{
			student: domain.Student{ID: 42, TelegramID: 4200, Name: "Alex", IsActive: true},
		})
		bot.SubmitHomeworkAnswerHandler(context.Background(), studentService, service.NewHomeworkService(repository), commandHandlerAdminID)
		if err := bot.Trigger(
			"/submit_homework",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(4200, "/submit_homework 7 second answer", "7 second answer")),
		); err != nil {
			t.Fatalf("trigger repeated answer: %v", err)
		}
		if repository.submitCalls != 0 {
			t.Fatal("repository called for already submitted homework")
		}
		if !strings.Contains(sentText(t, calls()[0]), "already been submitted") {
			t.Fatalf("response = %q", sentText(t, calls()[0]))
		}
	})

	t.Run("maps stale submission conflict", func(t *testing.T) {
		bot, calls := newTelegramTestBot(t)
		repository := &homeworkAnswerRepositoryStub{
			homework: domain.Homework{ID: 7, StudentID: 42, Version: 2, Status: domain.HomeworkStatusPending},
			submitErr: domain.ErrConflict,
		}
		studentService := service.NewStudentService(startStudentRepositoryStub{
			student: domain.Student{ID: 42, TelegramID: 4200, Name: "Alex", IsActive: true},
		})
		bot.SubmitHomeworkAnswerHandler(context.Background(), studentService, service.NewHomeworkService(repository), commandHandlerAdminID)
		if err := bot.Trigger(
			"/submit_homework",
			tele.NewContext(bot.Bot, newCommandMessageUpdate(4200, "/submit_homework 7 answer", "7 answer")),
		); err != nil {
			t.Fatalf("trigger stale answer: %v", err)
		}
		if !errors.Is(repository.submitErr, domain.ErrConflict) {
			t.Fatal("invalid fixture")
		}
		if !strings.Contains(sentText(t, calls()[0]), "has changed") {
			t.Fatalf("response = %q", sentText(t, calls()[0]))
		}
	})
}


func TestReviewHomeworkHandlerSavesAndSendsFeedback(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	const adminID int64 = 9200
	const studentID int64 = 42
	repository := &homeworkAnswerRepositoryStub{
		homework: domain.Homework{
			ID: 7, StudentID: studentID, Version: 3,
			Title: "Unit 4", Status: domain.HomeworkStatusSubmitted,
		},
	}
	studentService := service.NewStudentService(startStudentRepositoryStub{
		student: domain.Student{ID: studentID, TelegramID: 4200, Name: "Alex", IsActive: true},
	})
	bot.ReviewHomeworkHandler(context.Background(), studentService, service.NewHomeworkService(repository), adminID)

	const feedback = "Great work. Review exercise three once more."
	err := bot.Trigger(
		"/review_homework",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(
			adminID,
			"/review_homework 7 "+feedback,
			"7 "+feedback,
		)),
	)
	if err != nil {
		t.Fatalf("trigger /review_homework: %v", err)
	}
	if repository.reviewCalls != 1 || repository.gotFeedback != feedback {
		t.Fatalf("review calls = %d, feedback = %q", repository.reviewCalls, repository.gotFeedback)
	}
	if repository.homework.Status != domain.HomeworkStatusReviewed ||
		repository.homework.ReviewFeedback != feedback {
		t.Fatalf("reviewed homework = %+v", repository.homework)
	}

	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want student notification and tutor response", len(got))
	}
	if message := sentText(t, got[0]); !strings.Contains(message, feedback) || !strings.Contains(message, "Unit 4") {
		t.Errorf("student feedback notification = %q", message)
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "Feedback has been saved") {
		t.Errorf("tutor response = %q", message)
	}
}

func TestReviewHomeworkHandlerRejectsNonTutor(t *testing.T) {
	bot, calls := newTelegramTestBot(t)
	repository := &homeworkAnswerRepositoryStub{
		homework: domain.Homework{ID: 7, StudentID: 42, Version: 1, Status: domain.HomeworkStatusSubmitted},
	}
	bot.ReviewHomeworkHandler(
		context.Background(),
		service.NewStudentService(startStudentRepositoryStub{}),
		service.NewHomeworkService(repository),
		commandHandlerAdminID,
	)
	err := bot.Trigger(
		"/review_homework",
		tele.NewContext(bot.Bot, newCommandMessageUpdate(commandHandlerAdminID+1, "/review_homework 7 feedback", "7 feedback")),
	)
	if err != nil {
		t.Fatalf("trigger unauthorized /review_homework: %v", err)
	}
	if repository.reviewCalls != 0 {
		t.Fatal("unauthorized user must not be able to review homework")
	}
	if message := sentText(t, calls()[0]); !strings.Contains(message, "aren't authorized") {
		t.Fatalf("unauthorized response = %q", message)
	}
}
