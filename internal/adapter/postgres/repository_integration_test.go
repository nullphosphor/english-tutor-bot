package postgres_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/adapter/postgres"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
)

// These tests use a dedicated database configured through TEST_DATABASE_URL.
// The helper drops only this application's tables and reapplies its migrations.
// Do not point TEST_DATABASE_URL at a database containing data you need to keep.

func newIntegrationPool(t *testing.T) *postgres.Pool {
	t.Helper()

	databaseURL := integrationTestDatabaseURL(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	_, err = pool.Exec(ctx, `
		DROP TABLE IF EXISTS
			public.homework_reminder_retries,
			public.lesson_reminder_retries,
			public.homeworks,
			public.student_invites,
			public.lessons,
			public.students
		CASCADE;
	`)
	if err != nil {
		t.Fatalf("drop application tables in test database: %v", err)
	}

	migrationFiles, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "*.up.sql"))
	if err != nil {
		t.Fatalf("find migrations: %v", err)
	}
	if len(migrationFiles) == 0 {
		t.Fatal("no up migrations found")
	}
	sort.Strings(migrationFiles)

	for _, migrationFile := range migrationFiles {
		migration, err := os.ReadFile(migrationFile)
		if err != nil {
			t.Fatalf("read migration %q: %v", migrationFile, err)
		}
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("apply migration %q: %v", migrationFile, err)
		}
	}

	return pool
}

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	return ctx
}

func mustCreateStudent(
	t *testing.T,
	ctx context.Context,
	repo *postgres.StudentRepository,
	telegramID int64,
	name string,
) domain.Student {
	t.Helper()

	student, err := repo.CreateStudent(ctx, domain.Student{
		TelegramID: telegramID,
		Name:       name,
	})
	if err != nil {
		t.Fatalf("create student: %v", err)
	}

	return student
}

func mustCreateLesson(
	t *testing.T,
	ctx context.Context,
	repo *postgres.LessonRepository,
	studentID int64,
	dateTime time.Time,
) domain.Lesson {
	t.Helper()

	lesson, err := repo.CreateLesson(ctx, domain.NewLesson(
		studentID,
		dateTime,
		"Zoom",
		"https://zoom.us/j/test",
	))
	if err != nil {
		t.Fatalf("create lesson: %v", err)
	}

	return lesson
}

func mustCreateInvite(
	t *testing.T,
	ctx context.Context,
	repo *postgres.StudentInviteRepository,
	tokenHash string,
	studentName string,
	expiresAt time.Time,
) domain.StudentInvite {
	t.Helper()

	invite, err := repo.CreateInvite(ctx, domain.StudentInvite{
		TokenHash:   tokenHash,
		StudentName: studentName,
		Status:      domain.StudentInviteStatusIssued,
		ExpiresAt:   expiresAt,
	})
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}

	return invite
}

func TestStudentRepositoryIntegration(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	repo := postgres.NewStudentRepository(pool)

	created, err := repo.CreateStudent(ctx, domain.Student{
		TelegramID: 10001,
		Name:       "Alice",
	})
	if err != nil {
		t.Fatalf("CreateStudent() error = %v", err)
	}
	if created.ID <= 0 {
		t.Fatalf("created student ID = %d, want positive ID", created.ID)
	}
	if created.TelegramID != 10001 || created.Name != "Alice" || !created.IsActive {
		t.Fatalf("created student = %+v, want TelegramID=10001, Name=Alice, IsActive=true", created)
	}

	byID, err := repo.GetStudentByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetStudentByID() error = %v", err)
	}
	if byID != created {
		t.Fatalf("GetStudentByID() = %+v, want %+v", byID, created)
	}

	byTelegramID, err := repo.GetStudentByTelegramID(ctx, created.TelegramID)
	if err != nil {
		t.Fatalf("GetStudentByTelegramID() error = %v", err)
	}
	if byTelegramID != created {
		t.Fatalf("GetStudentByTelegramID() = %+v, want %+v", byTelegramID, created)
	}

	if _, err := repo.CreateStudent(ctx, domain.Student{
		TelegramID: created.TelegramID,
		Name:       "Duplicate",
	}); !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("CreateStudent() duplicate error = %v, want %v", err, domain.ErrAlreadyExists)
	}

	updated, err := repo.UpdateStudentName(ctx, "Alice Cooper", created.ID)
	if err != nil {
		t.Fatalf("UpdateStudentName() error = %v", err)
	}
	if updated.Name != "Alice Cooper" || updated.ID != created.ID {
		t.Fatalf("UpdateStudentName() = %+v, unexpected updated student", updated)
	}

	deactivated, err := repo.SetStudentActive(ctx, false, created.ID)
	if err != nil {
		t.Fatalf("SetStudentActive(false) error = %v", err)
	}
	if deactivated.IsActive {
		t.Fatal("SetStudentActive(false) returned an active student")
	}

	inactiveStudents, err := repo.GetStudents(ctx, false)
	if err != nil {
		t.Fatalf("GetStudents(false) error = %v", err)
	}
	if len(inactiveStudents) != 1 || inactiveStudents[0].ID != created.ID {
		t.Fatalf("GetStudents(false) = %+v, want the deactivated student", inactiveStudents)
	}

	activeStudents, err := repo.GetStudents(ctx, true)
	if err != nil {
		t.Fatalf("GetStudents(true) error = %v", err)
	}
	if len(activeStudents) != 0 {
		t.Fatalf("GetStudents(true) = %+v, want no active students", activeStudents)
	}

	reactivated, err := repo.SetStudentActive(ctx, true, created.ID)
	if err != nil {
		t.Fatalf("SetStudentActive(true) error = %v", err)
	}
	if !reactivated.IsActive {
		t.Fatal("SetStudentActive(true) returned an inactive student")
	}

	if _, err := repo.GetStudentByID(ctx, 999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetStudentByID() missing row error = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := repo.GetStudentByTelegramID(ctx, 999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetStudentByTelegramID() missing row error = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := repo.UpdateStudentName(ctx, "Missing", 999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("UpdateStudentName() missing row error = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := repo.SetStudentActive(ctx, false, 999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("SetStudentActive() missing row error = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestLessonRepositoryCreateDuplicateAndMissing(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 20001, "Lesson Student")
	dateTime := time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC)

	created := mustCreateLesson(t, ctx, lessonRepo, student.ID, dateTime)
	if created.Status != domain.LessonStatusScheduled {
		t.Fatalf("created lesson status = %q, want %q", created.Status, domain.LessonStatusScheduled)
	}
	if created.Version != 1 {
		t.Fatalf("created lesson version = %d, want 1", created.Version)
	}

	if _, err := lessonRepo.CreateLesson(ctx, domain.NewLesson(
		student.ID,
		dateTime,
		"Zoom",
		"https://zoom.us/j/duplicate",
	)); !errors.Is(err, domain.ErrDuplicateLesson) {
		t.Fatalf("CreateLesson() duplicate error = %v, want %v", err, domain.ErrDuplicateLesson)
	}

	got, err := lessonRepo.GetLessonByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetLessonByID() error = %v", err)
	}
	if got.ID != created.ID || got.StudentID != student.ID || !got.DateTime.Equal(dateTime) {
		t.Fatalf("GetLessonByID() = %+v, unexpected lesson", got)
	}

	if _, err := lessonRepo.GetLessonByID(ctx, 999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetLessonByID() missing row error = %v, want %v", err, domain.ErrNotFound)
	}

	created.Status = domain.LessonStatusCancelled
	cancelled, err := lessonRepo.UpdateLesson(ctx, created)
	if err != nil {
		t.Fatalf("UpdateLesson(cancel) error = %v", err)
	}
	if cancelled.Status != domain.LessonStatusCancelled || cancelled.Version != 2 {
		t.Fatalf("cancelled lesson = %+v, want cancelled status and version 2", cancelled)
	}

	// The partial unique index applies only to scheduled and in-progress lessons.
	replacement := mustCreateLesson(t, ctx, lessonRepo, student.ID, dateTime)
	if replacement.ID == created.ID {
		t.Fatal("replacement lesson reused the cancelled lesson ID")
	}
}

func TestLessonRepositoryPeriodQueries(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)

	firstStudent := mustCreateStudent(t, ctx, studentRepo, 21001, "First Student")
	secondStudent := mustCreateStudent(t, ctx, studentRepo, 21002, "Second Student")

	from := time.Date(2027, time.February, 1, 8, 0, 0, 0, time.UTC)
	to := from.Add(4 * time.Hour)

	atStart := mustCreateLesson(t, ctx, lessonRepo, firstStudent.ID, from)
	firstInside := mustCreateLesson(t, ctx, lessonRepo, firstStudent.ID, from.Add(time.Hour))
	secondStudentInside := mustCreateLesson(t, ctx, lessonRepo, secondStudent.ID, from.Add(2*time.Hour))
	mustCreateLesson(t, ctx, lessonRepo, firstStudent.ID, to)
	mustCreateLesson(t, ctx, lessonRepo, firstStudent.ID, from.Add(-time.Minute))

	allLessons, err := lessonRepo.GetLessonsByPeriod(ctx, from, to)
	if err != nil {
		t.Fatalf("GetLessonsByPeriod() error = %v", err)
	}
	if len(allLessons) != 3 {
		t.Fatalf("GetLessonsByPeriod() returned %d lessons, want 3: %+v", len(allLessons), allLessons)
	}
	if allLessons[0].ID != atStart.ID ||
		allLessons[1].ID != firstInside.ID ||
		allLessons[2].ID != secondStudentInside.ID {
		t.Fatalf("GetLessonsByPeriod() IDs = [%d, %d, %d], want [%d, %d, %d]",
			allLessons[0].ID, allLessons[1].ID, allLessons[2].ID,
			atStart.ID, firstInside.ID, secondStudentInside.ID)
	}

	studentLessons, err := lessonRepo.GetStudentLessonsByPeriod(
		ctx,
		firstStudent.ID,
		from,
		to,
	)
	if err != nil {
		t.Fatalf("GetStudentLessonsByPeriod() error = %v", err)
	}
	if len(studentLessons) != 2 {
		t.Fatalf("GetStudentLessonsByPeriod() returned %d lessons, want 2", len(studentLessons))
	}
	for _, lesson := range studentLessons {
		if lesson.StudentID != firstStudent.ID {
			t.Fatalf("GetStudentLessonsByPeriod() returned lesson for student %d, want %d",
				lesson.StudentID, firstStudent.ID)
		}
	}
}

func TestLessonRepositoryCountsUpcomingAndOptimisticUpdates(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 22001, "Upcoming Student")

	now := time.Date(2027, time.March, 1, 10, 0, 0, 0, time.UTC)
	futureScheduled := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(time.Hour))
	futureCancelled := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(2*time.Hour))
	completed := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(3*time.Hour))

	futureCancelled.Status = domain.LessonStatusCancelled
	if _, err := lessonRepo.UpdateLesson(ctx, futureCancelled); err != nil {
		t.Fatalf("cancel future lesson: %v", err)
	}

	completed.Status = domain.LessonStatusCompleted
	startedAt := now.Add(2 * time.Hour)
	finishedAt := now.Add(2*time.Hour + 45*time.Minute)
	completed.StartedAt = &startedAt
	completed.FinishedAt = &finishedAt
	if _, err := lessonRepo.UpdateLesson(ctx, completed); err != nil {
		t.Fatalf("mark lesson completed: %v", err)
	}

	count, err := lessonRepo.CountStudentLessons(ctx, student.ID)
	if err != nil {
		t.Fatalf("CountStudentLessons() error = %v", err)
	}
	if count != 2 {
		t.Fatalf("CountStudentLessons() = %d, want 2 (scheduled + completed, excluding cancelled)", count)
	}

	upcoming, err := lessonRepo.GetUpcomingStudentLessons(ctx, student.ID, now)
	if err != nil {
		t.Fatalf("GetUpcomingStudentLessons() error = %v", err)
	}
	if len(upcoming) != 1 || upcoming[0].ID != futureScheduled.ID {
		t.Fatalf("GetUpcomingStudentLessons() = %+v, want only lesson %d", upcoming, futureScheduled.ID)
	}

	duplicate := domain.NewLesson(
		student.ID,
		futureScheduled.DateTime,
		"Zoom",
		"https://zoom.us/j/duplicate",
	)
	if _, err := lessonRepo.CreateLesson(ctx, duplicate); !errors.Is(err, domain.ErrDuplicateLesson) {
		t.Fatalf("CreateLesson() for an active duplicate error = %v, want %v", err, domain.ErrDuplicateLesson)
	}

	// A cancelled lesson does not reserve its former time slot.
	replacement := domain.NewLesson(
		student.ID,
		futureCancelled.DateTime,
		"Zoom",
		"https://zoom.us/j/replacement",
	)
	if _, err := lessonRepo.CreateLesson(ctx, replacement); err != nil {
		t.Fatalf("CreateLesson() at a cancelled lesson's time: %v", err)
	}

	startedAt = now
	futureScheduled.StartedAt = &startedAt
	futureScheduled.Status = domain.LessonStatusInProgress
	updated, err := lessonRepo.UpdateLesson(ctx, futureScheduled)
	if err != nil {
		t.Fatalf("UpdateLesson() error = %v", err)
	}
	if updated.Version != futureScheduled.Version+1 || updated.Status != domain.LessonStatusInProgress {
		t.Fatalf("UpdateLesson() = %+v, want version increment and in_progress status", updated)
	}

	if _, err := lessonRepo.UpdateLesson(ctx, futureScheduled); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("UpdateLesson() with stale version error = %v, want %v", err, domain.ErrConflict)
	}
}

func TestHomeworkRepositoryCRUDAndVersionConflicts(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	homeworkRepo := postgres.NewHomeworkRepository(pool)

	firstStudent := mustCreateStudent(t, ctx, studentRepo, 30001, "Homework Student")
	secondStudent := mustCreateStudent(t, ctx, studentRepo, 30002, "Another Student")

	dueAt := time.Date(2027, time.April, 1, 12, 0, 0, 0, time.UTC)
	created, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		firstStudent.ID,
		"Unit 1",
		"Complete the first set of exercises",
		&dueAt,
	))
	if err != nil {
		t.Fatalf("CreateHomework() error = %v", err)
	}
	if created.ID <= 0 || created.Version != 1 {
		t.Fatalf("created homework = %+v, want positive ID and version 1", created)
	}
	if created.DueAt == nil || !created.DueAt.Equal(dueAt) {
		t.Fatalf("created due date = %v, want %v", created.DueAt, dueAt)
	}

	_, err = homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		firstStudent.ID,
		"Unit 2",
		"Complete the second set of exercises",
		nil,
	))
	if err != nil {
		t.Fatalf("CreateHomework(second) error = %v", err)
	}
	_, err = homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		secondStudent.ID,
		"Unit 3",
		"Complete another set of exercises",
		nil,
	))
	if err != nil {
		t.Fatalf("CreateHomework(other student) error = %v", err)
	}

	got, err := homeworkRepo.GetHomeworkByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetHomeworkByID() error = %v", err)
	}
	if got.ID != created.ID || got.StudentID != firstStudent.ID || got.Title != "Unit 1" {
		t.Fatalf("GetHomeworkByID() = %+v, unexpected homework", got)
	}

	studentsHomeworks, err := homeworkRepo.GetHomeworksByStudentID(ctx, firstStudent.ID)
	if err != nil {
		t.Fatalf("GetHomeworksByStudentID() error = %v", err)
	}
	if len(studentsHomeworks) != 2 {
		t.Fatalf("GetHomeworksByStudentID() returned %d items, want 2", len(studentsHomeworks))
	}
	for _, homework := range studentsHomeworks {
		if homework.StudentID != firstStudent.ID {
			t.Fatalf("homework belongs to student %d, want %d", homework.StudentID, firstStudent.ID)
		}
	}

	created.Title = "Unit 1 revised"
	created.Description = "Complete the revised set of exercises"
	updated, err := homeworkRepo.UpdateHomework(ctx, created)
	if err != nil {
		t.Fatalf("UpdateHomework() error = %v", err)
	}
	if updated.Version != 2 || updated.Title != "Unit 1 revised" {
		t.Fatalf("UpdateHomework() = %+v, want updated title and version 2", updated)
	}

	if _, err := homeworkRepo.UpdateHomework(ctx, created); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("UpdateHomework() with stale version error = %v, want %v", err, domain.ErrConflict)
	}

	if err := homeworkRepo.DeleteHomework(ctx, updated.ID, updated.Version); err != nil {
		t.Fatalf("DeleteHomework() error = %v", err)
	}
	if _, err := homeworkRepo.GetHomeworkByID(ctx, updated.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetHomeworkByID() after delete error = %v, want %v", err, domain.ErrNotFound)
	}
	if err := homeworkRepo.DeleteHomework(ctx, updated.ID, updated.Version); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("DeleteHomework() after delete error = %v, want %v", err, domain.ErrConflict)
	}

	if _, err := homeworkRepo.GetHomeworkByID(ctx, 999999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetHomeworkByID() missing row error = %v, want %v", err, domain.ErrNotFound)
	}
}


func TestHomeworkRepositorySubmissionAndReviewLifecycle(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	homeworkRepo := postgres.NewHomeworkRepository(pool)

	student := mustCreateStudent(t, ctx, studentRepo, 32001, "Submission Student")
	otherStudent := mustCreateStudent(t, ctx, studentRepo, 32002, "Other Student")
	homework, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 4", "Complete the exercises and submit them", nil,
	))
	if err != nil { t.Fatalf("CreateHomework() error = %v", err) }
	if homework.Status != domain.HomeworkStatusPending || homework.SubmittedAt != nil || homework.ReviewedAt != nil {
		t.Fatalf("new homework state = %+v, want pending without timestamps", homework)
	}

	if _, err := homeworkRepo.SubmitHomework(ctx, homework.ID, otherStudent.ID, homework.Version); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("SubmitHomework() for another student error = %v, want %v", err, domain.ErrConflict)
	}
	const answer = "I completed the exercises: the past tense of go is went."
	submitted, err := homeworkRepo.SubmitHomeworkWithText(ctx, homework.ID, student.ID, homework.Version, answer)
	if err != nil { t.Fatalf("SubmitHomeworkWithText() error = %v", err) }
	if submitted.Status != domain.HomeworkStatusSubmitted || submitted.SubmittedAt == nil || submitted.ReviewedAt != nil || submitted.Version != homework.Version+1 {
		t.Fatalf("submitted homework = %+v, unexpected state", submitted)
	}
	if submitted.SubmissionText != answer {
		t.Fatalf("SubmissionText = %q, want %q", submitted.SubmissionText, answer)
	}
	loaded, err := homeworkRepo.GetHomeworkByID(ctx, homework.ID)
	if err != nil { t.Fatalf("GetHomeworkByID() after submission: %v", err) }
	if loaded.SubmissionText != answer {
		t.Fatalf("loaded SubmissionText = %q, want %q", loaded.SubmissionText, answer)
	}
	listed, err := homeworkRepo.GetHomeworksByStudentID(ctx, student.ID)
	if err != nil {
		t.Fatalf("GetHomeworksByStudentID() after written submission: %v", err)
	}
	foundAnswer := false
	for _, item := range listed {
		if item.ID == homework.ID && item.SubmissionText == answer {
			foundAnswer = true
		}
	}
	if !foundAnswer {
		t.Fatal("student homework list did not include the written answer")
	}
	if _, err := homeworkRepo.SubmitHomework(ctx, homework.ID, student.ID, homework.Version); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("SubmitHomework() repeated/stale error = %v, want %v", err, domain.ErrConflict)
	}
	if _, err := homeworkRepo.UpdateHomework(ctx, domain.Homework{
		ID: homework.ID, StudentID: student.ID, Version: submitted.Version,
		Title: "Changed after submission", Description: "This update must be rejected",
	}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("UpdateHomework() after submission error = %v, want %v", err, domain.ErrConflict)
	}

	const feedback = "Good work. Review the irregular verbs in exercise three."
	reviewed, err := homeworkRepo.ReviewHomeworkWithFeedback(ctx, homework.ID, submitted.Version, feedback)
	if err != nil { t.Fatalf("ReviewHomeworkWithFeedback() error = %v", err) }
	if reviewed.Status != domain.HomeworkStatusReviewed || reviewed.SubmittedAt == nil || reviewed.ReviewedAt == nil || reviewed.Version != submitted.Version+1 {
		t.Fatalf("reviewed homework = %+v, unexpected state", reviewed)
	}
	if reviewed.ReviewFeedback != feedback {
		t.Fatalf("ReviewFeedback = %q, want %q", reviewed.ReviewFeedback, feedback)
	}
	loadedAfterReview, err := homeworkRepo.GetHomeworkByID(ctx, homework.ID)
	if err != nil { t.Fatalf("GetHomeworkByID() after review: %v", err) }
	if loadedAfterReview.ReviewFeedback != feedback {
		t.Fatalf("loaded ReviewFeedback = %q, want %q", loadedAfterReview.ReviewFeedback, feedback)
	}
	if _, err := homeworkRepo.ReviewHomework(ctx, homework.ID, submitted.Version); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("ReviewHomework() repeated/stale error = %v, want %v", err, domain.ErrConflict)
	}
	if err := homeworkRepo.DeleteHomework(ctx, homework.ID, reviewed.Version); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("DeleteHomework() after review error = %v, want %v", err, domain.ErrConflict)
	}
}

func TestHomeworkRepositoryDatabaseConstraints(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	homeworkRepo := postgres.NewHomeworkRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 31001, "Constraint Student")

	_, err := homeworkRepo.CreateHomework(ctx, domain.Homework{
		StudentID:   student.ID,
		Title:       "ab",
		Description: "A valid description",
	})
	if err == nil {
		t.Fatal("CreateHomework() accepted a title shorter than the database constraint")
	}

	_, err = homeworkRepo.CreateHomework(ctx, domain.Homework{
		StudentID:   999999,
		Title:       "Valid title",
		Description: "A valid description",
	})
	if err == nil {
		t.Fatal("CreateHomework() accepted a nonexistent student foreign key")
	}
}

func TestStudentInviteRepositoryRegistrationApprovalAndRejection(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	inviteRepo := postgres.NewStudentInviteRepository(pool)
	studentRepo := postgres.NewStudentRepository(pool)

	expiresAt := time.Now().Add(time.Hour)
	created := mustCreateInvite(t, ctx, inviteRepo, "token-hash-1", "Alice", expiresAt)
	if created.Status != domain.StudentInviteStatusIssued || created.ID <= 0 {
		t.Fatalf("created invite = %+v, want issued invite with positive ID", created)
	}

	if _, err := inviteRepo.CreateInvite(ctx, domain.StudentInvite{
		TokenHash:   created.TokenHash,
		StudentName: "Duplicate",
		Status:      domain.StudentInviteStatusIssued,
		ExpiresAt:   expiresAt,
	}); !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("CreateInvite() duplicate error = %v, want %v", err, domain.ErrAlreadyExists)
	}

	pending, err := inviteRepo.RequestRegistration(ctx, created.TokenHash, 40001)
	if err != nil {
		t.Fatalf("RequestRegistration() error = %v", err)
	}
	if pending.Status != domain.StudentInviteStatusPending {
		t.Fatalf("RequestRegistration() status = %q, want pending", pending.Status)
	}
	if pending.RequesterTelegramID == nil || *pending.RequesterTelegramID != 40001 {
		t.Fatalf("RequestRegistration() requester ID = %v, want 40001", pending.RequesterTelegramID)
	}
	if pending.RequestedAt == nil {
		t.Fatal("RequestRegistration() did not set requested_at")
	}

	pendingInvites, err := inviteRepo.GetPendingInvites(ctx)
	if err != nil {
		t.Fatalf("GetPendingInvites() error = %v", err)
	}
	if len(pendingInvites) != 1 || pendingInvites[0].ID != created.ID {
		t.Fatalf("GetPendingInvites() = %+v, want the single pending invite", pendingInvites)
	}

	student, err := inviteRepo.ApproveInvite(ctx, created.ID)
	if err != nil {
		t.Fatalf("ApproveInvite() error = %v", err)
	}
	if student.TelegramID != 40001 || student.Name != "Alice" || !student.IsActive {
		t.Fatalf("ApproveInvite() student = %+v, unexpected student", student)
	}

	storedStudent, err := studentRepo.GetStudentByTelegramID(ctx, 40001)
	if err != nil {
		t.Fatalf("GetStudentByTelegramID() after approval error = %v", err)
	}
	if storedStudent.ID != student.ID {
		t.Fatalf("stored student ID = %d, want %d", storedStudent.ID, student.ID)
	}

	pendingInvites, err = inviteRepo.GetPendingInvites(ctx)
	if err != nil {
		t.Fatalf("GetPendingInvites() after approval error = %v", err)
	}
	if len(pendingInvites) != 0 {
		t.Fatalf("GetPendingInvites() after approval = %+v, want empty result", pendingInvites)
	}

	if _, err := inviteRepo.ApproveInvite(ctx, created.ID); !errors.Is(err, domain.ErrInviteUnavailable) {
		t.Fatalf("ApproveInvite() twice error = %v, want %v", err, domain.ErrInviteUnavailable)
	}

	rejectedInvite := mustCreateInvite(t, ctx, inviteRepo, "token-hash-2", "Bob", time.Now().Add(time.Hour))
	if _, err := inviteRepo.RequestRegistration(ctx, rejectedInvite.TokenHash, 40002); err != nil {
		t.Fatalf("RequestRegistration() for rejection flow error = %v", err)
	}
	rejected, err := inviteRepo.RejectInvite(ctx, rejectedInvite.ID)
	if err != nil {
		t.Fatalf("RejectInvite() error = %v", err)
	}
	if rejected.Status != domain.StudentInviteStatusRejected || rejected.DecidedAt == nil {
		t.Fatalf("RejectInvite() = %+v, want rejected status and decided_at", rejected)
	}
	if _, err := inviteRepo.RejectInvite(ctx, rejectedInvite.ID); !errors.Is(err, domain.ErrInviteUnavailable) {
		t.Fatalf("RejectInvite() twice error = %v, want %v", err, domain.ErrInviteUnavailable)
	}
}

func TestStudentInviteRepositoryUnavailableAndApprovalRollback(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	inviteRepo := postgres.NewStudentInviteRepository(pool)
	studentRepo := postgres.NewStudentRepository(pool)

	expired := mustCreateInvite(
		t,
		ctx,
		inviteRepo,
		"expired-hash",
		"Expired Student",
		time.Now().Add(-time.Minute),
	)
	if _, err := inviteRepo.RequestRegistration(ctx, expired.TokenHash, 50001); !errors.Is(err, domain.ErrInviteUnavailable) {
		t.Fatalf("RequestRegistration() for expired invite error = %v, want %v", err, domain.ErrInviteUnavailable)
	}

	existing := mustCreateStudent(t, ctx, studentRepo, 50002, "Existing Student")
	duplicateInvite := mustCreateInvite(
		t,
		ctx,
		inviteRepo,
		"duplicate-telegram-hash",
		"Another Student",
		time.Now().Add(time.Hour),
	)
	if _, err := inviteRepo.RequestRegistration(ctx, duplicateInvite.TokenHash, existing.TelegramID); err != nil {
		t.Fatalf("RequestRegistration() for duplicate Telegram ID error = %v", err)
	}

	if _, err := inviteRepo.ApproveInvite(ctx, duplicateInvite.ID); !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("ApproveInvite() duplicate Telegram ID error = %v, want %v", err, domain.ErrAlreadyExists)
	}

	pendingInvites, err := inviteRepo.GetPendingInvites(ctx)
	if err != nil {
		t.Fatalf("GetPendingInvites() after failed approval error = %v", err)
	}
	if len(pendingInvites) != 1 || pendingInvites[0].ID != duplicateInvite.ID {
		t.Fatalf("failed approval did not roll back invite status; pending = %+v", pendingInvites)
	}

	withoutRequester, err := inviteRepo.CreateInvite(ctx, domain.StudentInvite{
		TokenHash:   "missing-requester-hash",
		StudentName: "No Requester",
		Status:      domain.StudentInviteStatusPending,
		ExpiresAt:   time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateInvite() pending invite without requester error = %v", err)
	}
	if _, err := inviteRepo.ApproveInvite(ctx, withoutRequester.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("ApproveInvite() without requester error = %v, want %v", err, domain.ErrConflict)
	}
}

func TestApplicationWorkflowWithPostgreSQL(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)

	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	inviteRepo := postgres.NewStudentInviteRepository(pool)
	homeworkRepo := postgres.NewHomeworkRepository(pool)

	studentService := service.NewStudentService(studentRepo)
	lessonService := service.NewLessonService(lessonRepo)
	inviteService := service.NewStudentInviteService(inviteRepo)
	homeworkService := service.NewHomeworkService(homeworkRepo)

	invite, token, err := inviteService.CreateInvite(
		ctx,
		domain.NewStudentInvite("End-to-end Student", "", time.Time{}),
	)
	if err != nil {
		t.Fatalf("CreateInvite() error = %v", err)
	}
	if token == "" || invite.Status != domain.StudentInviteStatusIssued {
		t.Fatalf("CreateInvite() returned invite=%+v and token length=%d", invite, len(token))
	}

	request, err := inviteService.RequestRegistration(ctx, token, 60001)
	if err != nil {
		t.Fatalf("RequestRegistration() error = %v", err)
	}
	if request.Status != domain.StudentInviteStatusPending {
		t.Fatalf("registration status = %q, want pending", request.Status)
	}

	student, err := inviteService.ApproveInvite(ctx, request.ID)
	if err != nil {
		t.Fatalf("ApproveInvite() error = %v", err)
	}
	registeredStudent, err := studentService.GetStudentByTelegramID(ctx, 60001)
	if err != nil {
		t.Fatalf("GetStudentByTelegramID() error = %v", err)
	}
	if registeredStudent.ID != student.ID || !registeredStudent.IsActive {
		t.Fatalf("registered student = %+v, approval result = %+v", registeredStudent, student)
	}

	lessonDate := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Microsecond)
	lesson, err := lessonService.CreateLesson(ctx, domain.NewLesson(
		registeredStudent.ID,
		lessonDate,
		"Google Meet",
		"https://meet.google.com/test-room",
	))
	if err != nil {
		t.Fatalf("CreateLesson() error = %v", err)
	}

	dueAt := time.Now().Add(72 * time.Hour).UTC().Truncate(time.Microsecond)
	homework, err := homeworkService.CreateHomework(ctx, domain.NewHomework(
		registeredStudent.ID,
		"First assignment",
		"Complete the first set of exercises",
		&dueAt,
	))
	if err != nil {
		t.Fatalf("CreateHomework() error = %v", err)
	}

	count, err := lessonService.CountStudentLessons(ctx, registeredStudent.ID)
	if err != nil {
		t.Fatalf("CountStudentLessons() error = %v", err)
	}
	if count != 1 {
		t.Fatalf("CountStudentLessons() = %d, want 1", count)
	}

	upcoming, err := lessonService.GetUpcomingStudentLessons(
		ctx,
		registeredStudent.ID,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("GetUpcomingStudentLessons() error = %v", err)
	}
	if len(upcoming) != 1 || upcoming[0].ID != lesson.ID {
		t.Fatalf("upcoming lessons = %+v, want lesson ID %d", upcoming, lesson.ID)
	}

	studentHomeworks, err := homeworkService.GetHomeworksByStudentID(ctx, registeredStudent.ID)
	if err != nil {
		t.Fatalf("GetHomeworksByStudentID() error = %v", err)
	}
	if len(studentHomeworks) != 1 || studentHomeworks[0].ID != homework.ID {
		t.Fatalf("student homeworks = %+v, want homework ID %d", studentHomeworks, homework.ID)
	}
}


func TestLessonRepositoryDueRemindersTrackRecipientsIndependently(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 23001, "Reminder Student")
	now := time.Date(2027, time.April, 2, 10, 0, 0, 0, time.UTC)

	lesson24Hours := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(24*time.Hour))
	lesson1Hour := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(time.Hour))

	reminders, err := lessonRepo.GetDueReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueReminders() error = %v", err)
	}
	if len(reminders) != 2 {
		t.Fatalf("GetDueReminders() returned %d reminders, want 2", len(reminders))
	}
	byLesson := make(map[int64]domain.LessonReminder, len(reminders))
	for _, reminder := range reminders {
		byLesson[reminder.LessonID] = reminder
	}
	if byLesson[lesson24Hours.ID].Type != domain.LessonReminder24Hours {
		t.Fatalf("24-hour lesson reminder = %+v", byLesson[lesson24Hours.ID])
	}
	if byLesson[lesson1Hour.ID].Type != domain.LessonReminder1Hour {
		t.Fatalf("1-hour lesson reminder = %+v", byLesson[lesson1Hour.ID])
	}

	if err := lessonRepo.MarkReminderSent(
		ctx, lesson24Hours.ID, domain.LessonReminder24Hours,
		domain.LessonReminderStudent, now,
	); err != nil {
		t.Fatalf("mark 24-hour student reminder: %v", err)
	}
	reminders, err = lessonRepo.GetDueReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueReminders() after student delivery error = %v", err)
	}
	byLesson = make(map[int64]domain.LessonReminder, len(reminders))
	for _, reminder := range reminders {
		byLesson[reminder.LessonID] = reminder
	}
	partial := byLesson[lesson24Hours.ID]
	if !partial.StudentSent || partial.TutorSent {
		t.Fatalf("recipient delivery flags = student:%t tutor:%t, want true/false", partial.StudentSent, partial.TutorSent)
	}

	if err := lessonRepo.MarkReminderSent(
		ctx, lesson24Hours.ID, domain.LessonReminder24Hours,
		domain.LessonReminderTutor, now,
	); err != nil {
		t.Fatalf("mark 24-hour tutor reminder: %v", err)
	}
	if err := lessonRepo.MarkReminderSent(
		ctx, lesson24Hours.ID, domain.LessonReminder24Hours,
		domain.LessonReminderTutor, now,
	); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate reminder mark error = %v, want %v", err, domain.ErrConflict)
	}

	if err := lessonRepo.MarkReminderSent(
		ctx, lesson1Hour.ID, domain.LessonReminder1Hour,
		domain.LessonReminderStudent, now,
	); err != nil {
		t.Fatalf("mark 1-hour student reminder: %v", err)
	}
	if err := lessonRepo.MarkReminderSent(
		ctx, lesson1Hour.ID, domain.LessonReminder1Hour,
		domain.LessonReminderTutor, now,
	); err != nil {
		t.Fatalf("mark 1-hour tutor reminder: %v", err)
	}

	reminders, err = lessonRepo.GetDueReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueReminders() after all deliveries error = %v", err)
	}
	if len(reminders) != 0 {
		t.Fatalf("GetDueReminders() after all deliveries = %+v, want no pending reminders", reminders)
	}

	// Simulate the bot being offline during both nominal reminder windows.
	late24Hours := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(20*time.Hour))
	late1Hour := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(4*time.Hour))
	catchUpNow := now.Add(3*time.Hour + 20*time.Minute)
	reminders, err = lessonRepo.GetDueReminders(ctx, catchUpNow)
	if err != nil {
		t.Fatalf("GetDueReminders() after downtime error = %v", err)
	}
	byLesson = make(map[int64]domain.LessonReminder, len(reminders))
	for _, reminder := range reminders {
		byLesson[reminder.LessonID] = reminder
	}
	if byLesson[late24Hours.ID].Type != domain.LessonReminder24Hours {
		t.Fatalf("late 24-hour reminder = %+v", byLesson[late24Hours.ID])
	}
	if byLesson[late1Hour.ID].Type != domain.LessonReminder1Hour {
		t.Fatalf("late 1-hour reminder = %+v", byLesson[late1Hour.ID])
	}
}


func TestLessonRepositoryRescheduleIsOptimisticAndResetsReminders(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 24001, "Reschedule Student")
	now := time.Date(2027, time.May, 5, 10, 0, 0, 0, time.UTC)

	original := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(24*time.Hour))
	conflicting := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(36*time.Hour))

	for _, recipient := range []domain.LessonReminderRecipient{
		domain.LessonReminderStudent,
		domain.LessonReminderTutor,
	} {
		if err := lessonRepo.MarkReminderSent(
			ctx, original.ID, domain.LessonReminder24Hours, recipient, now,
		); err != nil {
			t.Fatalf("mark original reminder for %s: %v", recipient, err)
		}
	}

	original.DateTime = now.Add(48 * time.Hour)
	updated, err := lessonRepo.RescheduleLesson(ctx, original)
	if err != nil {
		t.Fatalf("RescheduleLesson() error = %v", err)
	}
	if !updated.DateTime.Equal(original.DateTime) || updated.Version != original.Version+1 {
		t.Fatalf("rescheduled lesson = %+v, want date %v and version %d", updated, original.DateTime, original.Version+1)
	}
	original.Version = updated.Version

	reminders, err := lessonRepo.GetDueReminders(ctx, now.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("GetDueReminders() after reschedule error = %v", err)
	}
	var resetReminder *domain.LessonReminder
	for i := range reminders {
		if reminders[i].LessonID == original.ID {
			resetReminder = &reminders[i]
			break
		}
	}
	if resetReminder == nil || resetReminder.StudentSent || resetReminder.TutorSent {
		t.Fatalf("rescheduled reminder flags were not reset: %+v", resetReminder)
	}

	original.DateTime = conflicting.DateTime
	if _, err := lessonRepo.RescheduleLesson(ctx, original); !errors.Is(err, domain.ErrDuplicateLesson) {
		t.Fatalf("reschedule to existing slot error = %v, want %v", err, domain.ErrDuplicateLesson)
	}

	stale := original
	stale.Version--
	stale.DateTime = now.Add(72 * time.Hour)
	if _, err := lessonRepo.RescheduleLesson(ctx, stale); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("reschedule with stale version error = %v, want %v", err, domain.ErrConflict)
	}
}

func TestHomeworkRepositoryDeadlineReminders(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	homeworkRepo := postgres.NewHomeworkRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 45001, "Deadline Student")
	now := time.Date(2027, time.April, 2, 10, 0, 0, 0, time.UTC)

	due24Hours := now.Add(24 * time.Hour)
	homework24Hours, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 24", "Complete the 24 hour exercise", &due24Hours,
	))
	if err != nil {
		t.Fatalf("create 24-hour homework: %v", err)
	}
	due1Hour := now.Add(time.Hour)
	homework1Hour, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 1", "Complete the one hour exercise", &due1Hour,
	))
	if err != nil {
		t.Fatalf("create 1-hour homework: %v", err)
	}

	reminders, err := homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() error = %v", err)
	}
	byHomework := make(map[int64]domain.HomeworkReminder, len(reminders))
	for _, reminder := range reminders {
		byHomework[reminder.HomeworkID] = reminder
	}
	if len(byHomework) != 2 {
		t.Fatalf("due reminders = %d, want 2", len(byHomework))
	}
	if byHomework[homework24Hours.ID].Type != domain.HomeworkReminder24Hours {
		t.Fatalf("24-hour reminder = %+v", byHomework[homework24Hours.ID])
	}
	if byHomework[homework1Hour.ID].Type != domain.HomeworkReminder1Hour {
		t.Fatalf("1-hour reminder = %+v", byHomework[homework1Hour.ID])
	}

	if err := homeworkRepo.MarkHomeworkReminderSent(ctx, homework24Hours.ID, domain.HomeworkReminder24Hours, domain.HomeworkReminderStudent, now); err != nil {
		t.Fatalf("mark 24-hour student reminder sent: %v", err)
	}
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() after student delivery error = %v", err)
	}
	partial := false
	for _, reminder := range reminders {
		if reminder.HomeworkID == homework24Hours.ID {
			partial = reminder.StudentSent && !reminder.TutorSent
		}
	}
	if !partial {
		t.Fatal("expected reminder to remain pending for tutor after student delivery")
	}
	if err := homeworkRepo.MarkHomeworkReminderSent(ctx, homework24Hours.ID, domain.HomeworkReminder24Hours, domain.HomeworkReminderTutor, now); err != nil {
		t.Fatalf("mark 24-hour tutor reminder sent: %v", err)
	}
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() after both deliveries error = %v", err)
	}
	for _, reminder := range reminders {
		if reminder.HomeworkID == homework24Hours.ID {
			t.Fatal("fully delivered 24-hour reminder should not be returned again")
		}
	}

	updated, err := homeworkRepo.GetHomeworkByID(ctx, homework24Hours.ID)
	if err != nil {
		t.Fatalf("get homework before deadline update: %v", err)
	}
	updated.Title = "Unit 24 updated"
	if _, err := homeworkRepo.UpdateHomework(ctx, updated); err != nil {
		t.Fatalf("update homework title: %v", err)
	}
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("get reminders after title update: %v", err)
	}
	for _, reminder := range reminders {
		if reminder.HomeworkID == homework24Hours.ID {
			t.Fatal("changing the title must not reset deadline reminder delivery")
		}
	}

	updated, err = homeworkRepo.GetHomeworkByID(ctx, homework24Hours.ID)
	if err != nil {
		t.Fatalf("get homework before changing deadline: %v", err)
	}
	newDueAt := now.Add(23 * time.Hour)
	updated.DueAt = &newDueAt
	if _, err := homeworkRepo.UpdateHomework(ctx, updated); err != nil {
		t.Fatalf("update homework deadline: %v", err)
	}
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("get reminders after deadline update: %v", err)
	}
	found := false
	for _, reminder := range reminders {
		if reminder.HomeworkID == homework24Hours.ID && reminder.Type == domain.HomeworkReminder24Hours {
			found = true
		}
	}
	if !found {
		t.Fatal("changing the deadline should make its reminder eligible again")
	}

	if err := homeworkRepo.MarkHomeworkReminderSent(ctx, homework1Hour.ID, domain.HomeworkReminder1Hour, domain.HomeworkReminderStudent, now); err != nil {
		t.Fatalf("mark 1-hour reminder sent: %v", err)
	}
	if err := homeworkRepo.MarkHomeworkReminderSent(ctx, homework1Hour.ID, domain.HomeworkReminder1Hour, domain.HomeworkReminderStudent, now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate reminder mark error = %v, want %v", err, domain.ErrConflict)
	}
}


func TestHomeworkRepositoryDueRemindersTrackRecipientsIndependently(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	homeworkRepo := postgres.NewHomeworkRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 25001, "Homework Reminder Student")
	now := time.Date(2027, time.July, 8, 10, 0, 0, 0, time.UTC)
	due24 := now.Add(24 * time.Hour)
	due1 := now.Add(time.Hour)

	homework24, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 1", "Complete the exercises", &due24,
	))
	if err != nil {
		t.Fatalf("create 24-hour homework: %v", err)
	}
	homework1, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 2", "Complete the exercises", &due1,
	))
	if err != nil {
		t.Fatalf("create 1-hour homework: %v", err)
	}

	reminders, err := homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() error = %v", err)
	}
	if len(reminders) != 2 {
		t.Fatalf("GetDueHomeworkReminders() returned %d reminders, want 2", len(reminders))
	}
	byHomework := make(map[int64]domain.HomeworkReminder, len(reminders))
	for _, reminder := range reminders {
		byHomework[reminder.HomeworkID] = reminder
	}
	if byHomework[homework24.ID].Type != domain.HomeworkReminder24Hours {
		t.Fatalf("24-hour homework reminder = %+v", byHomework[homework24.ID])
	}
	if byHomework[homework1.ID].Type != domain.HomeworkReminder1Hour {
		t.Fatalf("1-hour homework reminder = %+v", byHomework[homework1.ID])
	}

	if err := homeworkRepo.MarkHomeworkReminderSent(
		ctx, homework24.ID, domain.HomeworkReminder24Hours,
		domain.HomeworkReminderStudent, now,
	); err != nil {
		t.Fatalf("mark student 24-hour homework reminder: %v", err)
	}
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() after student delivery error = %v", err)
	}
	byHomework = make(map[int64]domain.HomeworkReminder, len(reminders))
	for _, reminder := range reminders {
		byHomework[reminder.HomeworkID] = reminder
	}
	partial := byHomework[homework24.ID]
	if !partial.StudentSent || partial.TutorSent {
		t.Fatalf("recipient delivery flags = student:%t tutor:%t, want true/false", partial.StudentSent, partial.TutorSent)
	}

	for _, homework := range []struct {
		id int64
		kind domain.HomeworkReminderType
	}{
		{id: homework24.ID, kind: domain.HomeworkReminder24Hours},
		{id: homework1.ID, kind: domain.HomeworkReminder1Hour},
	} {
		for _, recipient := range []domain.HomeworkReminderRecipient{
			domain.HomeworkReminderStudent,
			domain.HomeworkReminderTutor,
		} {
			if homework.id == homework24.ID && recipient == domain.HomeworkReminderStudent {
				continue
			}
			if err := homeworkRepo.MarkHomeworkReminderSent(ctx, homework.id, homework.kind, recipient, now); err != nil {
				t.Fatalf("mark %s reminder for homework %d: %v", recipient, homework.id, err)
			}
		}
	}

	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() after all deliveries error = %v", err)
	}
	if len(reminders) != 0 {
		t.Fatalf("GetDueHomeworkReminders() after all deliveries = %+v, want none", reminders)
	}

	// Changing a deadline clears prior reminder markers so the new due time is tracked.
	newDue := now.Add(48 * time.Hour)
	homework24.DueAt = &newDue
	updatedHomework, err := homeworkRepo.UpdateHomework(ctx, homework24)
	if err != nil {
		t.Fatalf("update homework deadline: %v", err)
	}
	newReminderNow := now.Add(24 * time.Hour)
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, newReminderNow)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() after deadline change error = %v", err)
	}
	var reset *domain.HomeworkReminder
	for i := range reminders {
		if reminders[i].HomeworkID == homework24.ID {
			reset = &reminders[i]
			break
		}
	}
	if reset == nil || reset.StudentSent || reset.TutorSent || updatedHomework.Version != homework24.Version+1 {
		t.Fatalf("deadline change did not reset recipient reminders: reminder=%+v updated=%+v", reset, updatedHomework)
	}

	// A bot restart during a reminder window should not permanently lose a notification.
	late24 := now.Add(20 * time.Hour)
	late1 := now.Add(4 * time.Hour)
	homeworkLate24, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 3", "Complete the exercises", &late24,
	))
	if err != nil {
		t.Fatalf("create late 24-hour reminder homework: %v", err)
	}
	homeworkLate1, err := homeworkRepo.CreateHomework(ctx, domain.NewHomework(
		student.ID, "Unit 4", "Complete the exercises", &late1,
	))
	if err != nil {
		t.Fatalf("create late 1-hour reminder homework: %v", err)
	}
	catchUpNow := now.Add(3*time.Hour + 20*time.Minute)
	reminders, err = homeworkRepo.GetDueHomeworkReminders(ctx, catchUpNow)
	if err != nil {
		t.Fatalf("GetDueHomeworkReminders() after downtime error = %v", err)
	}
	byHomework = make(map[int64]domain.HomeworkReminder, len(reminders))
	for _, reminder := range reminders {
		byHomework[reminder.HomeworkID] = reminder
	}
	if byHomework[homeworkLate24.ID].Type != domain.HomeworkReminder24Hours {
		t.Fatalf("late 24-hour homework reminder = %+v", byHomework[homeworkLate24.ID])
	}
	if byHomework[homeworkLate1.ID].Type != domain.HomeworkReminder1Hour {
		t.Fatalf("late 1-hour homework reminder = %+v", byHomework[homeworkLate1.ID])
	}
}


func TestLessonRepositoryOneHourReminderUsesConsistentWindowThreshold(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 46001, "Reminder Window Student")
	now := time.Date(2027, time.August, 10, 10, 0, 0, 0, time.UTC)
	lesson := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(62*time.Minute))

	// The 24-hour marker is already set, but the 1-hour reminder is still due.
	// At 62 minutes before the lesson the query classifies the reminder as "1h".
	for _, recipient := range []domain.LessonReminderRecipient{
		domain.LessonReminderStudent,
		domain.LessonReminderTutor,
	} {
		if err := lessonRepo.MarkReminderSent(
			ctx, lesson.ID, domain.LessonReminder24Hours, recipient, now,
		); err != nil {
			t.Fatalf("mark prior 24-hour reminder for %s: %v", recipient, err)
		}
	}

	reminders, err := lessonRepo.GetDueReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueReminders() at 62 minutes: %v", err)
	}
	var reminder *domain.LessonReminder
	for i := range reminders {
		if reminders[i].LessonID == lesson.ID {
			reminder = &reminders[i]
			break
		}
	}
	if reminder == nil {
		t.Fatal("expected one-hour reminder to be returned")
	}
	if reminder.Type != domain.LessonReminder1Hour {
		t.Fatalf("reminder type = %q, want %q", reminder.Type, domain.LessonReminder1Hour)
	}
	if reminder.StudentSent || reminder.TutorSent {
		t.Fatalf(
			"one-hour reminder flags = student:%t tutor:%t, want false/false even though 24-hour reminders were sent",
			reminder.StudentSent, reminder.TutorSent,
		)
	}

	if err := lessonRepo.MarkReminderSent(
		ctx, lesson.ID, domain.LessonReminder1Hour, domain.LessonReminderStudent, now,
	); err != nil {
		t.Fatalf("mark one-hour student reminder: %v", err)
	}
	reminders, err = lessonRepo.GetDueReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueReminders() after student delivery: %v", err)
	}
	for _, item := range reminders {
		if item.LessonID == lesson.ID && (!item.StudentSent || item.TutorSent) {
			t.Fatalf("one-hour partial delivery flags = student:%t tutor:%t, want true/false",
				item.StudentSent, item.TutorSent)
		}
	}
	if err := lessonRepo.MarkReminderSent(
		ctx, lesson.ID, domain.LessonReminder1Hour, domain.LessonReminderTutor, now,
	); err != nil {
		t.Fatalf("mark one-hour tutor reminder: %v", err)
	}
	reminders, err = lessonRepo.GetDueReminders(ctx, now)
	if err != nil {
		t.Fatalf("GetDueReminders() after both recipients: %v", err)
	}
	for _, item := range reminders {
		if item.LessonID == lesson.ID {
			t.Fatal("one-hour reminder should not be returned after both recipients were notified")
		}
	}
}


func TestLessonReminderRetryBackoffStopsAfterRepeatedFailures(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := testContext(t)
	studentRepo := postgres.NewStudentRepository(pool)
	lessonRepo := postgres.NewLessonRepository(pool)
	student := mustCreateStudent(t, ctx, studentRepo, 47001, "Retry Student")
	now := time.Date(2027, time.September, 10, 10, 0, 0, 0, time.UTC)
	lesson := mustCreateLesson(t, ctx, lessonRepo, student.ID, now.Add(12*time.Hour))

	// The tutor recipient is complete; the student's retry state controls the row.
	if err := lessonRepo.MarkReminderSent(ctx, lesson.ID, domain.LessonReminder24Hours, domain.LessonReminderTutor, now); err != nil {
		t.Fatalf("mark tutor reminder sent: %v", err)
	}
	if err := lessonRepo.MarkReminderFailed(ctx, lesson.ID, domain.LessonReminder24Hours, domain.LessonReminderStudent, now, "temporary Telegram error"); err != nil {
		t.Fatalf("record first delivery failure: %v", err)
	}

	reminders, err := lessonRepo.GetDueReminders(ctx, now.Add(30*time.Second))
	if err != nil {
		t.Fatalf("query before retry time: %v", err)
	}
	if len(reminders) != 0 {
		t.Fatalf("reminders before retry time = %+v, want none", reminders)
	}

	reminders, err = lessonRepo.GetDueReminders(ctx, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("query at retry time: %v", err)
	}
	if len(reminders) != 1 || reminders[0].StudentSent || !reminders[0].TutorSent {
		t.Fatalf("retry candidate = %+v, want student pending and tutor sent", reminders)
	}

	// Simulate each subsequent attempt occurring after the previous backoff.
	failureOffsets := []time.Duration{
		0,
		time.Minute,
		3 * time.Minute,
		7 * time.Minute,
		15 * time.Minute,
		31 * time.Minute,
		63 * time.Minute,
		123 * time.Minute,
	}
	for i, offset := range failureOffsets {
		if i == 0 {
			continue // First attempt was recorded above.
		}
		failedAt := now.Add(offset)
		if err := lessonRepo.MarkReminderFailed(
			ctx, lesson.ID, domain.LessonReminder24Hours,
			domain.LessonReminderStudent, failedAt, "repeated Telegram error",
		); err != nil {
			t.Fatalf("record failure %d: %v", i+1, err)
		}
	}

	reminders, err = lessonRepo.GetDueReminders(ctx, now.Add(3*time.Hour))
	if err != nil {
		t.Fatalf("query after retry limit: %v", err)
	}
	if len(reminders) != 0 {
		t.Fatalf("reminder after retry limit = %+v, want none", reminders)
	}
}
