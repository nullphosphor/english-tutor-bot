package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type HomeworkService struct {
	homeworkRepository HomeworkRepository
	now                func() time.Time
}

func NewHomeworkService(
	homeworkRepository HomeworkRepository,
) *HomeworkService {
	return &HomeworkService{
		homeworkRepository: homeworkRepository,
		now:                time.Now,
	}
}

type homeworkReviewFeedbackRepository interface {
	ReviewHomeworkWithFeedback(
		ctx context.Context,
		homeworkID, version int64,
		feedback string,
	) (domain.Homework, error)
}

type HomeworkRepository interface {
	CreateHomework(
		ctx context.Context,
		homework domain.Homework,
	) (domain.Homework, error)

	GetHomeworkByID(
		ctx context.Context,
		homeworkID int64,
	) (domain.Homework, error)

	GetHomeworksByStudentID(
		ctx context.Context,
		studentID int64,
	) ([]domain.Homework, error)

	SubmitHomework(
		ctx context.Context,
		homeworkID, studentID, version int64,
	) (domain.Homework, error)

	SubmitHomeworkWithText(
		ctx context.Context,
		homeworkID, studentID, version int64,
		submissionText string,
	) (domain.Homework, error)

	ReviewHomework(
		ctx context.Context,
		homeworkID, version int64,
	) (domain.Homework, error)

	UpdateHomework(
		ctx context.Context,
		homework domain.Homework,
	) (domain.Homework, error)

	DeleteHomework(
		ctx context.Context,
		homeworkID int64,
		version int64,
	) error
}

func (w *HomeworkService) CreateHomework(
	ctx context.Context,
	homework domain.Homework,
) (domain.Homework, error) {
	if err := homework.Validate(); err != nil {
		return domain.Homework{}, fmt.Errorf("validate homework: %w", err)
	}
	if err := w.validateDueAt(homework.DueAt); err != nil {
		return domain.Homework{}, fmt.Errorf("validate homework deadline: %w", err)
	}

	homework, err := w.homeworkRepository.CreateHomework(
		ctx,
		homework,
	)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("create homework: %w", err)
	}

	return homework, nil
}

func (w *HomeworkService) GetHomeworkByID(
	ctx context.Context,
	homeworkID int64,
) (domain.Homework, error) {
	if homeworkID <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}

	homework, err := w.homeworkRepository.GetHomeworkByID(ctx, homeworkID)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("get homework from service: %w", err)
	}

	return homework, nil
}

func (w *HomeworkService) GetHomeworksByStudentID(
	ctx context.Context,
	studentID int64,
) ([]domain.Homework, error) {
	if studentID <= 0 {
		return nil, domain.ErrInvalidArgument
	}

	homeworks, err := w.homeworkRepository.GetHomeworksByStudentID(
		ctx,
		studentID,
	)
	if err != nil {
		return nil, fmt.Errorf("get homeworks by student id: %w", err)
	}

	return homeworks, nil
}

func (w *HomeworkService) SubmitHomework(
	ctx context.Context,
	homeworkID, studentID, version int64,
) (domain.Homework, error) {
	if homeworkID <= 0 || studentID <= 0 || version <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}
	homework, err := w.homeworkRepository.SubmitHomework(ctx, homeworkID, studentID, version)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("submit homework from service: %w", err)
	}
	return homework, nil
}

func (w *HomeworkService) SubmitHomeworkWithText(
	ctx context.Context,
	homeworkID, studentID, version int64,
	submissionText string,
) (domain.Homework, error) {
	if homeworkID <= 0 || studentID <= 0 || version <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}
	submissionText = strings.TrimSpace(submissionText)
	if length := len([]rune(submissionText)); length < 1 || length > 3500 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}
	homework, err := w.homeworkRepository.SubmitHomeworkWithText(
		ctx, homeworkID, studentID, version, submissionText,
	)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("submit homework answer: %w", err)
	}
	return homework, nil
}

func (w *HomeworkService) ReviewHomework(
	ctx context.Context,
	homeworkID, version int64,
) (domain.Homework, error) {
	if homeworkID <= 0 || version <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}
	homework, err := w.homeworkRepository.ReviewHomework(ctx, homeworkID, version)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("review homework from service: %w", err)
	}
	return homework, nil
}

func (w *HomeworkService) ReviewHomeworkWithFeedback(
	ctx context.Context,
	homeworkID, version int64,
	feedback string,
) (domain.Homework, error) {
	if homeworkID <= 0 || version <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}

	feedback = strings.TrimSpace(feedback)
	if length := len([]rune(feedback)); length > 2000 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}

	repository, ok := w.homeworkRepository.(homeworkReviewFeedbackRepository)
	if !ok {
		return domain.Homework{}, fmt.Errorf("homework repository does not support tutor feedback")
	}
	homework, err := repository.ReviewHomeworkWithFeedback(ctx, homeworkID, version, feedback)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("review homework with feedback: %w", err)
	}
	return homework, nil
}

func (w *HomeworkService) UpdateHomework(
	ctx context.Context,
	homework domain.Homework,
) (domain.Homework, error) {
	if homework.ID <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}

	if homework.Version <= 0 {
		return domain.Homework{}, domain.ErrInvalidArgument
	}

	if err := homework.Validate(); err != nil {
		return domain.Homework{}, fmt.Errorf("validate homework: %w", err)
	}
	if err := w.validateDueAt(homework.DueAt); err != nil {
		return domain.Homework{}, fmt.Errorf("validate homework deadline: %w", err)
	}

	homework, err := w.homeworkRepository.UpdateHomework(
		ctx,
		homework,
	)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("update homework from service: %w", err)
	}

	return homework, nil
}

func (w *HomeworkService) DeleteHomework(
	ctx context.Context,
	homeworkID int64,
	version int64,
) error {
	if homeworkID <= 0 {
		return domain.ErrInvalidArgument
	}

	if version <= 0 {
		return domain.ErrInvalidArgument
	}

	if err := w.homeworkRepository.DeleteHomework(
		ctx,
		homeworkID,
		version,
	); err != nil {
		return fmt.Errorf("delete homework from service: %w", err)
	}

	return nil
}


// validateDueAt keeps deadline rules in the service layer so every entry point,
// not only Telegram dialogs, enforces the same business rule.
func (w *HomeworkService) validateDueAt(dueAt *time.Time) error {
	if dueAt != nil && !dueAt.After(w.now()) {
		return domain.ErrInvalidArgument
	}
	return nil
}

type homeworkStatsRepository interface {
	GetTutorHomeworkStats(ctx context.Context, now time.Time) (domain.HomeworkStats, error)
}

// GetTutorStats returns aggregate homework counters for active students.
func (w *HomeworkService) GetTutorStats(ctx context.Context, now time.Time) (domain.HomeworkStats, error) {
	if now.IsZero() {
		return domain.HomeworkStats{}, domain.ErrInvalidArgument
	}
	repository, ok := w.homeworkRepository.(homeworkStatsRepository)
	if !ok {
		return domain.HomeworkStats{}, fmt.Errorf("homework repository does not support tutor statistics")
	}
	stats, err := repository.GetTutorHomeworkStats(ctx, now)
	if err != nil {
		return domain.HomeworkStats{}, fmt.Errorf("get tutor homework statistics: %w", err)
	}
	return stats, nil
}
