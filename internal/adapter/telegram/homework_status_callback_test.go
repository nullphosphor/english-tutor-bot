package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
)

type homeworkStatusCallbackRepository struct {
	homework domain.Homework
	homeworks []domain.Homework

	submitErr error
	reviewErr error

	submitCalls int
	reviewCalls int
	getHomeworkCalls int
	getHomeworksCalls int

	gotSubmitHomeworkID int64
	gotSubmitStudentID int64
	gotSubmitVersion int64
	gotReviewHomeworkID int64
	gotReviewVersion int64
}

func newHomeworkStatusCallbackRepository(homework domain.Homework) *homeworkStatusCallbackRepository {
	return &homeworkStatusCallbackRepository{
		homework: homework,
		homeworks: []domain.Homework{homework},
	}
}

func (r *homeworkStatusCallbackRepository) syncHomeworks() {
	r.homeworks = []domain.Homework{r.homework}
}

func (r *homeworkStatusCallbackRepository) CreateHomework(_ context.Context, homework domain.Homework) (domain.Homework, error) {
	return homework, nil
}

func (r *homeworkStatusCallbackRepository) GetHomeworkByID(_ context.Context, homeworkID int64) (domain.Homework, error) {
	r.getHomeworkCalls++
	if r.homework.ID != homeworkID {
		return domain.Homework{}, domain.ErrNotFound
	}
	return r.homework, nil
}

func (r *homeworkStatusCallbackRepository) GetHomeworksByStudentID(_ context.Context, studentID int64) ([]domain.Homework, error) {
	r.getHomeworksCalls++
	if len(r.homeworks) > 0 && r.homeworks[0].StudentID != studentID {
		return nil, domain.ErrNotFound
	}
	return append([]domain.Homework(nil), r.homeworks...), nil
}

func (r *homeworkStatusCallbackRepository) SubmitHomework(_ context.Context, homeworkID, studentID, version int64) (domain.Homework, error) {
	r.submitCalls++
	r.gotSubmitHomeworkID = homeworkID
	r.gotSubmitStudentID = studentID
	r.gotSubmitVersion = version
	if r.submitErr != nil {
		return domain.Homework{}, r.submitErr
	}
	if r.homework.ID != homeworkID ||
		r.homework.StudentID != studentID ||
		r.homework.Version != version ||
		r.homework.Status != domain.HomeworkStatusPending {
		return domain.Homework{}, domain.ErrConflict
	}

	submittedAt := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC)
	r.homework.Status = domain.HomeworkStatusSubmitted
	r.homework.SubmittedAt = &submittedAt
	r.homework.Version++
	r.syncHomeworks()
	return r.homework, nil
}

func (r *homeworkStatusCallbackRepository) SubmitHomeworkWithText(
	ctx context.Context, homeworkID, studentID, version int64, submissionText string,
) (domain.Homework, error) {
	return domain.Homework{}, domain.ErrConflict
}

func (r *homeworkStatusCallbackRepository) ReviewHomework(_ context.Context, homeworkID, version int64) (domain.Homework, error) {
	r.reviewCalls++
	r.gotReviewHomeworkID = homeworkID
	r.gotReviewVersion = version
	if r.reviewErr != nil {
		return domain.Homework{}, r.reviewErr
	}
	if r.homework.ID != homeworkID ||
		r.homework.Version != version ||
		r.homework.Status != domain.HomeworkStatusSubmitted {
		return domain.Homework{}, domain.ErrConflict
	}

	reviewedAt := time.Date(2026, time.December, 4, 13, 0, 0, 0, time.UTC)
	r.homework.Status = domain.HomeworkStatusReviewed
	r.homework.ReviewedAt = &reviewedAt
	r.homework.Version++
	r.syncHomeworks()
	return r.homework, nil
}

func (r *homeworkStatusCallbackRepository) UpdateHomework(_ context.Context, homework domain.Homework) (domain.Homework, error) {
	return homework, nil
}

func (r *homeworkStatusCallbackRepository) DeleteHomework(context.Context, int64, int64) error {
	return nil
}

func callbackChatID(t *testing.T, call telegramAPICall) int64 {
	t.Helper()

	raw, ok := call.params["chat_id"]
	if !ok {
		t.Fatalf("%s call has no chat_id parameter", call.method)
	}

	var numericID int64
	if err := json.Unmarshal(raw, &numericID); err == nil {
		return numericID
	}

	var stringID string
	if err := json.Unmarshal(raw, &stringID); err != nil {
		t.Fatalf("decode chat_id %s: %v", string(raw), err)
	}
	numericID, err := strconv.ParseInt(stringID, 10, 64)
	if err != nil {
		t.Fatalf("parse chat_id %q: %v", stringID, err)
	}
	return numericID
}

func countTelegramMethod(calls []telegramAPICall, method string) int {
	count := 0
	for _, call := range calls {
		if call.method == method {
			count++
		}
	}
	return count
}

func TestCallbackHandlerStudentSubmitsHomeworkAndRejectsRepeatedButton(t *testing.T) {
	const (
		adminTelegramID   int64 = 100
		studentTelegramID int64 = 200
		studentID         int64 = 12
		homeworkID        int64 = 73
		initialVersion    int64 = 4
	)

	homework := domain.Homework{
		ID: homeworkID, StudentID: studentID, Version: initialVersion,
		Title: "Unit 7", Description: "Complete exercises 1 to 5",
		Status: domain.HomeworkStatusPending,
	}
	repository := newHomeworkStatusCallbackRepository(homework)
	homeworkService := service.NewHomeworkService(repository)
	studentService := activeStudentServiceForCallbackFlowTest(studentTelegramID, studentID)
	bot, calls := newTelegramTestBot(t)

	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil, studentService, nil, nil, nil,
		homeworkService, callbackConfigForTest(), adminTelegramID,
	)

	update := newCallbackUpdate(
		studentTelegramID,
		"Alice",
		"homework_submit|"+strconv.FormatInt(homeworkID, 10)+"|"+strconv.FormatInt(initialVersion, 10),
	)
	if err := triggerCallbackForTest(t, bot, update); err != nil {
		t.Fatalf("submit homework callback returned error: %v", err)
	}

	if repository.submitCalls != 1 {
		t.Fatalf("SubmitHomework calls = %d, want 1", repository.submitCalls)
	}
	if repository.gotSubmitHomeworkID != homeworkID ||
		repository.gotSubmitStudentID != studentID ||
		repository.gotSubmitVersion != initialVersion {
		t.Errorf(
			"SubmitHomework args = (%d, %d, %d), want (%d, %d, %d)",
			repository.gotSubmitHomeworkID,
			repository.gotSubmitStudentID,
			repository.gotSubmitVersion,
			homeworkID, studentID, initialVersion,
		)
	}
	if repository.homework.Status != domain.HomeworkStatusSubmitted ||
		repository.homework.Version != initialVersion+1 ||
		repository.homework.SubmittedAt == nil {
		t.Errorf("homework after submission = %#v, want submitted status, incremented version and timestamp", repository.homework)
	}

	firstCalls := calls()
	if len(firstCalls) != 3 {
		t.Fatalf("Telegram API calls after submission = %d, want 3", len(firstCalls))
	}
	if firstCalls[0].method != "answerCallbackQuery" ||
		firstCalls[1].method != "sendMessage" ||
		firstCalls[2].method != "editMessageText" {
		t.Errorf(
			"Telegram methods = %q, %q, %q; want answerCallbackQuery, sendMessage, editMessageText",
			firstCalls[0].method, firstCalls[1].method, firstCalls[2].method,
		)
	}
	if got := callbackChatID(t, firstCalls[1]); got != adminTelegramID {
		t.Errorf("submission notification chat_id = %d, want admin Telegram ID %d", got, adminTelegramID)
	}
	if message := sentText(t, firstCalls[1]); !strings.Contains(message, "Alice") || !strings.Contains(message, "Unit 7") {
		t.Errorf("admin submission notification = %q, want student and homework title", message)
	}
	studentMessage := sentText(t, firstCalls[2])
	for _, want := range []string{
		"Your homework was submitted",
		"Unit 7",
		"Status: Submitted — awaiting tutor review",
	} {
		if !strings.Contains(studentMessage, want) {
			t.Errorf("student response = %q, want it to contain %q", studentMessage, want)
		}
	}
	if markup := string(firstCalls[2].params["reply_markup"]); strings.Contains(markup, "homework_submit") {
		t.Errorf("submitted homework still has a submission button: %s", markup)
	}

	// Reusing the original button must not submit or notify twice.
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(studentTelegramID, "Alice", "homework_submit|"+strconv.FormatInt(homeworkID, 10)+"|"+strconv.FormatInt(initialVersion, 10))); err != nil {
		t.Fatalf("repeated submission callback returned error: %v", err)
	}
	allCalls := calls()
	if repository.submitCalls != 2 {
		t.Errorf("SubmitHomework calls after repeated button = %d, want 2 (second attempt must be rejected by state/version)", repository.submitCalls)
	}
	if countTelegramMethod(allCalls, "sendMessage") != 1 {
		t.Errorf("sendMessage calls after repeated button = %d, want only the original tutor notification", countTelegramMethod(allCalls, "sendMessage"))
	}
	if len(allCalls) != 5 || allCalls[3].method != "answerCallbackQuery" || allCalls[4].method != "editMessageText" {
		t.Errorf("API calls after stale button = %#v, want callback answer and refreshed list without notification", allCalls[3:])
	} else {
		refreshedMessage := sentText(t, allCalls[4])
		if !strings.Contains(refreshedMessage, "already changed or was submitted") ||
			!strings.Contains(refreshedMessage, "Status: Submitted — awaiting tutor review") {
			t.Errorf("stale-button response = %q, want refreshed submitted homework", refreshedMessage)
		}
	}
}

func TestCallbackHandlerAdminReviewsHomeworkAndRejectsRepeatedButton(t *testing.T) {
	const (
		adminTelegramID   int64 = 100
		studentTelegramID int64 = 200
		studentID         int64 = 12
		homeworkID        int64 = 73
		initialVersion    int64 = 5
	)

	submittedAt := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC)
	homework := domain.Homework{
		ID: homeworkID, StudentID: studentID, Version: initialVersion,
		Title: "Unit 7", Description: "Complete exercises 1 to 5",
		Status: domain.HomeworkStatusSubmitted, SubmittedAt: &submittedAt,
	}
	repository := newHomeworkStatusCallbackRepository(homework)
	homeworkService := service.NewHomeworkService(repository)
	studentService := activeStudentServiceForCallbackFlowTest(studentTelegramID, studentID)
	bot, calls := newTelegramTestBot(t)

	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil, studentService, nil, nil, nil,
		homeworkService, callbackConfigForTest(), adminTelegramID,
	)

	update := newCallbackUpdate(
		adminTelegramID,
		"Teacher",
		"homework_review|"+strconv.FormatInt(homeworkID, 10)+"|"+
			strconv.FormatInt(studentID, 10)+"|"+strconv.FormatInt(initialVersion, 10),
	)
	if err := triggerCallbackForTest(t, bot, update); err != nil {
		t.Fatalf("review homework callback returned error: %v", err)
	}

	if repository.getHomeworkCalls != 1 {
		t.Errorf("GetHomeworkByID calls = %d, want 1", repository.getHomeworkCalls)
	}
	if repository.reviewCalls != 1 ||
		repository.gotReviewHomeworkID != homeworkID ||
		repository.gotReviewVersion != initialVersion {
		t.Errorf(
			"ReviewHomework calls=%d args=(%d, %d), want 1 call with (%d, %d)",
			repository.reviewCalls,
			repository.gotReviewHomeworkID,
			repository.gotReviewVersion,
			homeworkID, initialVersion,
		)
	}
	if repository.homework.Status != domain.HomeworkStatusReviewed ||
		repository.homework.Version != initialVersion+1 ||
		repository.homework.ReviewedAt == nil {
		t.Errorf("homework after review = %#v, want reviewed status, incremented version and timestamp", repository.homework)
	}

	firstCalls := calls()
	if len(firstCalls) != 3 {
		t.Fatalf("Telegram API calls after review = %d, want 3", len(firstCalls))
	}
	if firstCalls[0].method != "answerCallbackQuery" ||
		firstCalls[1].method != "sendMessage" ||
		firstCalls[2].method != "editMessageText" {
		t.Errorf(
			"Telegram methods = %q, %q, %q; want answerCallbackQuery, sendMessage, editMessageText",
			firstCalls[0].method, firstCalls[1].method, firstCalls[2].method,
		)
	}
	if got := callbackChatID(t, firstCalls[1]); got != studentTelegramID {
		t.Errorf("review notification chat_id = %d, want student Telegram ID %d", got, studentTelegramID)
	}
	if message := sentText(t, firstCalls[1]); !strings.Contains(message, "reviewed your homework") || !strings.Contains(message, "Unit 7") {
		t.Errorf("student review notification = %q, want review status and homework title", message)
	}
	adminMessage := sentText(t, firstCalls[2])
	for _, want := range []string{
		"Homework review confirmed",
		"Unit 7",
		"Status: Reviewed by tutor",
	} {
		if !strings.Contains(adminMessage, want) {
			t.Errorf("admin response = %q, want it to contain %q", adminMessage, want)
		}
	}

	// Reusing the original button must not review or notify twice.
	if err := triggerCallbackForTest(t, bot, newCallbackUpdate(adminTelegramID, "Teacher", "homework_review|"+strconv.FormatInt(homeworkID, 10)+"|"+strconv.FormatInt(studentID, 10)+"|"+strconv.FormatInt(initialVersion, 10))); err != nil {
		t.Fatalf("repeated review callback returned error: %v", err)
	}
	allCalls := calls()
	if repository.reviewCalls != 1 {
		t.Errorf("ReviewHomework calls after repeated button = %d, want 1", repository.reviewCalls)
	}
	if countTelegramMethod(allCalls, "sendMessage") != 1 {
		t.Errorf("sendMessage calls after repeated button = %d, want only the original student notification", countTelegramMethod(allCalls, "sendMessage"))
	}
	if len(allCalls) != 5 || allCalls[3].method != "answerCallbackQuery" || allCalls[4].method != "editMessageText" {
		t.Errorf("API calls after stale button = %#v, want callback answer and refreshed list without notification", allCalls[3:])
	} else {
		refreshedMessage := sentText(t, allCalls[4])
		if !strings.Contains(refreshedMessage, "no longer awaiting review") ||
			!strings.Contains(refreshedMessage, "Status: Reviewed by tutor") {
			t.Errorf("stale-button response = %q, want refreshed reviewed homework", refreshedMessage)
		}
	}
}

func TestCallbackHandlerHomeworkStatusCallbacksRejectInvalidPayloads(t *testing.T) {
	tests := []struct {
		name string
		telegramID int64
		firstName string
		payload string
		wantMessage string
	}{
		{
			name: "submission invalid homework ID",
			telegramID: 200, firstName: "Alice",
			payload: "homework_submit|not-a-number|1",
			wantMessage: "Invalid homework. Please refresh your homework list.",
		},
		{
			name: "submission invalid version",
			telegramID: 200, firstName: "Alice",
			payload: "homework_submit|73|0",
			wantMessage: "This homework button is outdated. Please refresh your homework list.",
		},
		{
			name: "review invalid homework ID",
			telegramID: 100, firstName: "Teacher",
			payload: "homework_review|not-a-number|12|5",
			wantMessage: "Invalid homework. Please refresh the student's homework list.",
		},
		{
			name: "review invalid student ID",
			telegramID: 100, firstName: "Teacher",
			payload: "homework_review|73|0|5",
			wantMessage: "Invalid student. Please refresh the student's homework list.",
		},
		{
			name: "review invalid version",
			telegramID: 100, firstName: "Teacher",
			payload: "homework_review|73|12|not-a-number",
			wantMessage: "This homework button is outdated. Please refresh the student's homework list.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := newHomeworkStatusCallbackRepository(domain.Homework{
				ID: 73, StudentID: 12, Version: 5,
				Title: "Unit 7", Description: "Complete exercises 1 to 5",
				Status: domain.HomeworkStatusSubmitted,
			})
			homeworkService := service.NewHomeworkService(repository)
			studentService := activeStudentServiceForCallbackFlowTest(200, 12)
			bot, calls := newTelegramTestBot(t)
			registerCallbackHandlerWithAllDependenciesForTest(
				bot, nil, nil, studentService, nil, nil, nil,
				homeworkService, callbackConfigForTest(), 100,
			)

			err := triggerCallbackForTest(t, bot, newCallbackUpdate(tt.telegramID, tt.firstName, tt.payload))
			if err != nil {
				t.Fatalf("invalid status callback returned error: %v", err)
			}
			got := calls()
			if len(got) != 2 {
				t.Fatalf("Telegram API calls = %d, want callback answer and validation message", len(got))
			}
			if message := sentText(t, got[1]); message != tt.wantMessage {
				t.Errorf("validation message = %q, want %q", message, tt.wantMessage)
			}
			if repository.submitCalls != 0 || repository.reviewCalls != 0 {
				t.Errorf("status mutations were attempted: submit=%d review=%d", repository.submitCalls, repository.reviewCalls)
			}
		})
	}
}

func TestCallbackHandlerAdminReviewRejectsHomeworkForDifferentStudent(t *testing.T) {
	const (
		adminTelegramID int64 = 100
		requestedStudentID int64 = 12
	)

	homework := domain.Homework{
		ID: 73, StudentID: 99, Version: 5,
		Title: "Unit 7", Description: "Complete exercises 1 to 5",
		Status: domain.HomeworkStatusSubmitted,
	}
	repository := newHomeworkStatusCallbackRepository(homework)
	repository.homeworks = []domain.Homework{{
		ID: 73, StudentID: requestedStudentID, Version: 5,
		Title: "Unit 7", Description: "Complete exercises 1 to 5",
		Status: domain.HomeworkStatusPending,
	}}
	bot, calls := newTelegramTestBot(t)
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil,
		activeStudentServiceForCallbackFlowTest(200, requestedStudentID),
		nil, nil, nil, service.NewHomeworkService(repository),
		callbackConfigForTest(), adminTelegramID,
	)

	err := triggerCallbackForTest(
		t, bot,
		newCallbackUpdate(adminTelegramID, "Teacher", "homework_review|73|12|5"),
	)
	if err != nil {
		t.Fatalf("review callback returned error: %v", err)
	}
	if repository.reviewCalls != 0 {
		t.Errorf("ReviewHomework calls = %d, want 0 for homework owned by another student", repository.reviewCalls)
	}
	got := calls()
	if len(got) != 2 || got[1].method != "editMessageText" {
		t.Fatalf("Telegram API calls = %#v, want callback answer and refreshed list", got)
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "no longer awaiting review") {
		t.Errorf("response = %q, want stale/ownership-mismatch message", message)
	}
}

func TestCallbackHandlerHomeworkStatusMutationErrorsDoNotNotify(t *testing.T) {
	repositoryErr := errors.New("database unavailable")

	t.Run("submission error", func(t *testing.T) {
		repository := newHomeworkStatusCallbackRepository(domain.Homework{
			ID: 73, StudentID: 12, Version: 4,
			Title: "Unit 7", Description: "Complete exercises 1 to 5",
			Status: domain.HomeworkStatusPending,
		})
		repository.submitErr = repositoryErr
		bot, calls := newTelegramTestBot(t)
		registerCallbackHandlerWithAllDependenciesForTest(
			bot, nil, nil,
			activeStudentServiceForCallbackFlowTest(200, 12),
			nil, nil, nil, service.NewHomeworkService(repository),
			callbackConfigForTest(), 100,
		)

		err := triggerCallbackForTest(t, bot, newCallbackUpdate(200, "Alice", "homework_submit|73|4"))
		if !errors.Is(err, repositoryErr) {
			t.Fatalf("error = %v, want wrapped repository error", err)
		}
		if repository.submitCalls != 1 || repository.getHomeworksCalls != 0 {
			t.Errorf("repository calls: submit=%d getHomeworks=%d, want 1 and 0", repository.submitCalls, repository.getHomeworksCalls)
		}
		if got := calls(); len(got) != 1 || got[0].method != "answerCallbackQuery" {
			t.Errorf("Telegram API calls = %#v, want only callback answer and no notification", got)
		}
	})

	t.Run("review error", func(t *testing.T) {
		submittedAt := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC)
		repository := newHomeworkStatusCallbackRepository(domain.Homework{
			ID: 73, StudentID: 12, Version: 5,
			Title: "Unit 7", Description: "Complete exercises 1 to 5",
			Status: domain.HomeworkStatusSubmitted, SubmittedAt: &submittedAt,
		})
		repository.reviewErr = repositoryErr
		bot, calls := newTelegramTestBot(t)
		registerCallbackHandlerWithAllDependenciesForTest(
			bot, nil, nil,
			activeStudentServiceForCallbackFlowTest(200, 12),
			nil, nil, nil, service.NewHomeworkService(repository),
			callbackConfigForTest(), 100,
		)

		err := triggerCallbackForTest(t, bot, newCallbackUpdate(100, "Teacher", "homework_review|73|12|5"))
		if !errors.Is(err, repositoryErr) {
			t.Fatalf("error = %v, want wrapped repository error", err)
		}
		if repository.reviewCalls != 1 || repository.getHomeworksCalls != 0 {
			t.Errorf("repository calls: review=%d getHomeworks=%d, want 1 and 0", repository.reviewCalls, repository.getHomeworksCalls)
		}
		if got := calls(); len(got) != 1 || got[0].method != "answerCallbackQuery" {
			t.Errorf("Telegram API calls = %#v, want only callback answer and no notification", got)
		}
	})
}


func TestCallbackHandlerAdminReviewRaceConflictRefreshesList(t *testing.T) {
	const (
		adminTelegramID int64 = 100
		studentID       int64 = 12
	)

	submittedAt := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC)
	reviewedAt := time.Date(2026, time.December, 4, 13, 0, 0, 0, time.UTC)
	repository := newHomeworkStatusCallbackRepository(domain.Homework{
		ID: 73, StudentID: studentID, Version: 5,
		Title: "Unit 7", Description: "Complete exercises 1 to 5",
		Status: domain.HomeworkStatusSubmitted, SubmittedAt: &submittedAt,
	})
	repository.reviewErr = domain.ErrConflict
	// The read succeeded with the old state, but another request completed the review before the update.
	repository.homeworks = []domain.Homework{{
		ID: 73, StudentID: studentID, Version: 6,
		Title: "Unit 7", Description: "Complete exercises 1 to 5",
		Status: domain.HomeworkStatusReviewed, SubmittedAt: &submittedAt, ReviewedAt: &reviewedAt,
	}}

	bot, calls := newTelegramTestBot(t)
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil,
		activeStudentServiceForCallbackFlowTest(200, studentID),
		nil, nil, nil, service.NewHomeworkService(repository),
		callbackConfigForTest(), adminTelegramID,
	)

	err := triggerCallbackForTest(
		t, bot,
		newCallbackUpdate(adminTelegramID, "Teacher", "homework_review|73|12|5"),
	)
	if err != nil {
		t.Fatalf("review callback returned error: %v", err)
	}
	if repository.reviewCalls != 1 || repository.getHomeworksCalls != 1 {
		t.Errorf("repository calls: review=%d getHomeworks=%d, want 1 each", repository.reviewCalls, repository.getHomeworksCalls)
	}

	got := calls()
	if len(got) != 2 || got[1].method != "editMessageText" {
		t.Fatalf("Telegram API calls = %#v, want callback answer and refreshed list without notification", got)
	}
	if message := sentText(t, got[1]); !strings.Contains(message, "already changed or been reviewed") ||
		!strings.Contains(message, "Status: Reviewed by tutor") {
		t.Errorf("race-conflict response = %q, want refreshed reviewed homework", message)
	}
}

func TestTutorCanViewWrittenHomeworkAnswer(t *testing.T) {
	const adminTelegramID int64 = 100
	const studentID int64 = 42
	homework := domain.Homework{
		ID: 77, StudentID: studentID, Version: 3,
		Title: "Unit 5", Description: "Complete the exercises",
		SubmissionText: "I went to school yesterday.",
		Status: domain.HomeworkStatusSubmitted,
	}
	repository := newHomeworkStatusCallbackRepository(homework)
	homeworkService := service.NewHomeworkService(repository)
	bot, calls := newTelegramTestBot(t)
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil, nil, nil, nil, nil,
		homeworkService, callbackConfigForTest(), adminTelegramID,
	)

	update := newCallbackUpdate(adminTelegramID, "Teacher", "homework_view_answer|77|42|3")
	if err := triggerCallbackForTest(t, bot, update); err != nil {
		t.Fatalf("view homework answer callback returned error: %v", err)
	}
	got := calls()
	if len(got) != 2 {
		t.Fatalf("Telegram API calls = %d, want callback answer and answer view", len(got))
	}
	message := sentText(t, got[1])
	for _, want := range []string{"Student's answer", "Unit 5", homework.SubmissionText} {
		if !strings.Contains(message, want) {
			t.Errorf("answer view = %q, want it to contain %q", message, want)
		}
	}
}


func TestStudentCanViewTutorHomeworkFeedback(t *testing.T) {
	const studentTelegramID int64 = 200
	const studentID int64 = 42
	homework := domain.Homework{
		ID: 77, StudentID: studentID, Version: 4,
		Title: "Unit 5",
		Status: domain.HomeworkStatusReviewed,
		ReviewFeedback: "Great work. Review irregular verbs.",
	}
	repository := newHomeworkStatusCallbackRepository(homework)
	homeworkService := service.NewHomeworkService(repository)
	studentService := activeStudentServiceForCallbackFlowTest(studentTelegramID, studentID)
	bot, calls := newTelegramTestBot(t)
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil, studentService, nil, nil, nil,
		homeworkService, callbackConfigForTest(), 100,
	)

	update := newCallbackUpdate(studentTelegramID, "Alice", "homework_view_feedback|77")
	if err := triggerCallbackForTest(t, bot, update); err != nil {
		t.Fatalf("view tutor feedback callback returned error: %v", err)
	}
	got := calls()
	if len(got) != 2 || got[1].method != "editMessageText" {
		t.Fatalf("Telegram API calls = %#v, want callback answer and feedback view", got)
	}
	message := sentText(t, got[1])
	for _, want := range []string{"Tutor feedback for: Unit 5", homework.ReviewFeedback} {
		if !strings.Contains(message, want) {
			t.Errorf("feedback view = %q, want it to contain %q", message, want)
		}
	}
}

func TestStudentCannotViewAnotherStudentsHomeworkFeedback(t *testing.T) {
	const studentTelegramID int64 = 200
	const studentID int64 = 42
	repository := newHomeworkStatusCallbackRepository(domain.Homework{
		ID: 77, StudentID: 99, Version: 4,
		Title: "Unit 5", Status: domain.HomeworkStatusReviewed,
		ReviewFeedback: "Private feedback",
	})
	bot, calls := newTelegramTestBot(t)
	registerCallbackHandlerWithAllDependenciesForTest(
		bot, nil, nil,
		activeStudentServiceForCallbackFlowTest(studentTelegramID, studentID),
		nil, nil, nil,
		service.NewHomeworkService(repository), callbackConfigForTest(), 100,
	)

	update := newCallbackUpdate(studentTelegramID, "Alice", "homework_view_feedback|77")
	if err := triggerCallbackForTest(t, bot, update); err != nil {
		t.Fatalf("unauthorized feedback callback returned error: %v", err)
	}
	got := calls()
	if len(got) != 2 || !strings.Contains(sentText(t, got[1]), "not available") {
		t.Fatalf("unexpected Telegram API calls: %#v", got)
	}
	if strings.Contains(sentText(t, got[1]), "Private feedback") {
		t.Fatal("student was shown feedback belonging to another student")
	}
}
