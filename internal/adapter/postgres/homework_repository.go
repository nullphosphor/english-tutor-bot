package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type HomeworkRepository struct {
	pool *Pool
}

func NewHomeworkRepository(pool *Pool) *HomeworkRepository {
	return &HomeworkRepository{
		pool: pool,
	}
}

func (r *HomeworkRepository) CreateHomework(
	ctx context.Context,
	homework domain.Homework,
) (domain.Homework, error) {
	query := `
	INSERT INTO public.homeworks (student_id, title,
	description, due_at)
	VALUES ($1, $2, $3, $4)
	RETURNING id, student_id, version, title, description, submission_text, due_at, created_at, status, submitted_at, reviewed_at, review_feedback;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		homework.StudentID,
		homework.Title,
		homework.Description,
		homework.DueAt,
	)

	var homeworkDomain domain.Homework
	err := row.Scan(
		&homeworkDomain.ID,
		&homeworkDomain.StudentID,
		&homeworkDomain.Version,
		&homeworkDomain.Title,
		&homeworkDomain.Description,
		&homeworkDomain.SubmissionText,
		&homeworkDomain.DueAt,
		&homeworkDomain.CreatedAt,
		&homeworkDomain.Status,
		&homeworkDomain.SubmittedAt,
		&homeworkDomain.ReviewedAt,
		&homeworkDomain.ReviewFeedback,
	)
	if err != nil {
		return domain.Homework{}, fmt.Errorf("can't create homework: %w", err)
	}

	return homeworkDomain, nil
}

func (r *HomeworkRepository) GetHomeworkByID(
	ctx context.Context,
	homeworkID int64,
) (domain.Homework, error) {
	query := `
	SELECT id, student_id, version, title, description, submission_text, due_at, created_at, status, submitted_at, reviewed_at, review_feedback
	FROM public.homeworks
	WHERE id=$1;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		homeworkID,
	)

	var homeworkDomain domain.Homework
	err := row.Scan(
		&homeworkDomain.ID,
		&homeworkDomain.StudentID,
		&homeworkDomain.Version,
		&homeworkDomain.Title,
		&homeworkDomain.Description,
		&homeworkDomain.SubmissionText,
		&homeworkDomain.DueAt,
		&homeworkDomain.CreatedAt,
		&homeworkDomain.Status,
		&homeworkDomain.SubmittedAt,
		&homeworkDomain.ReviewedAt,
		&homeworkDomain.ReviewFeedback,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf(
				"homework with id='%d': %w",
				homeworkID, domain.ErrNotFound,
			)
		}
		return domain.Homework{}, fmt.Errorf("can't get homework: %w", err)
	}

	return homeworkDomain, nil
}

func (r *HomeworkRepository) GetHomeworksByStudentID(
	ctx context.Context,
	studentID int64,
) ([]domain.Homework, error) {
	query := `
	SELECT id, student_id, version, title, description, submission_text, due_at, created_at, status, submitted_at, reviewed_at, review_feedback
	FROM public.homeworks
	WHERE student_id=$1
	ORDER BY created_at DESC, id DESC;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		studentID,
	)
	if err != nil {
		return nil, fmt.Errorf("select rows: %w", err)
	}
	defer rows.Close()

	var homeworksDomain []domain.Homework
	for rows.Next() {
		var homeworkDomain domain.Homework
		err := rows.Scan(
			&homeworkDomain.ID,
			&homeworkDomain.StudentID,
			&homeworkDomain.Version,
			&homeworkDomain.Title,
			&homeworkDomain.Description,
			&homeworkDomain.SubmissionText,
			&homeworkDomain.DueAt,
			&homeworkDomain.CreatedAt,
			&homeworkDomain.Status,
			&homeworkDomain.SubmittedAt,
			&homeworkDomain.ReviewedAt,
		&homeworkDomain.ReviewFeedback,
		)
		if err != nil {
			return nil, fmt.Errorf("scan rows: %w", err)
		}
		homeworksDomain = append(homeworksDomain, homeworkDomain)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	return homeworksDomain, nil
}

func (r *HomeworkRepository) UpdateHomework(
	ctx context.Context,
	homework domain.Homework,
) (domain.Homework, error) {
	query := `
	WITH previous AS MATERIALIZED (
		SELECT id, due_at
		FROM public.homeworks
		WHERE id=$4 AND version=$5 AND status='pending'
	),
	updated AS (
		UPDATE public.homeworks AS h
		SET title=$1,
			description=$2,
			due_at=$3,
			version=h.version+1,
			reminder_24h_student_sent_at = CASE WHEN h.due_at IS DISTINCT FROM $3 THEN NULL ELSE h.reminder_24h_student_sent_at END,
			reminder_24h_tutor_sent_at = CASE WHEN h.due_at IS DISTINCT FROM $3 THEN NULL ELSE h.reminder_24h_tutor_sent_at END,
			reminder_1h_student_sent_at = CASE WHEN h.due_at IS DISTINCT FROM $3 THEN NULL ELSE h.reminder_1h_student_sent_at END,
			reminder_1h_tutor_sent_at = CASE WHEN h.due_at IS DISTINCT FROM $3 THEN NULL ELSE h.reminder_1h_tutor_sent_at END
		FROM previous p
		WHERE h.id=p.id
		RETURNING h.id, h.student_id, h.version, h.title, h.description,
			h.submission_text, h.due_at, h.created_at, h.status,
			h.submitted_at, h.reviewed_at, h.review_feedback
	),
	cleared AS (
		DELETE FROM public.homework_reminder_retries r
		USING previous p, updated u
		WHERE r.homework_id=u.id AND p.due_at IS DISTINCT FROM u.due_at
		RETURNING r.homework_id
	)
	SELECT id, student_id, version, title, description, submission_text,
		due_at, created_at, status, submitted_at, reviewed_at, review_feedback
	FROM updated;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		homework.Title,
		homework.Description,
		homework.DueAt,
		homework.ID,
		homework.Version,
	)

	var homeworkDomain domain.Homework
	err := row.Scan(
		&homeworkDomain.ID,
		&homeworkDomain.StudentID,
		&homeworkDomain.Version,
		&homeworkDomain.Title,
		&homeworkDomain.Description,
		&homeworkDomain.SubmissionText,
		&homeworkDomain.DueAt,
		&homeworkDomain.CreatedAt,
		&homeworkDomain.Status,
		&homeworkDomain.SubmittedAt,
		&homeworkDomain.ReviewedAt,
		&homeworkDomain.ReviewFeedback,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf(
				"homework with id='%d': %w",
				homework.ID, domain.ErrConflict,
			)
		}
		return domain.Homework{}, fmt.Errorf("can't update homework: %w", err)
	}

	return homeworkDomain, nil
}

func (r *HomeworkRepository) DeleteHomework(
	ctx context.Context,
	homeworkID int64,
	version int64,
) error {
	query := `
	DELETE FROM public.homeworks
	WHERE id=$1 AND version=$2 AND status='pending';
	`

	cmdTag, err := r.pool.Exec(
		ctx,
		query,
		homeworkID,
		version,
	)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"homework with id='%d': %w",
			homeworkID, domain.ErrConflict,
		)
	}

	return nil
}

func (r *HomeworkRepository) SubmitHomework(
	ctx context.Context,
	homeworkID, studentID, version int64,
) (domain.Homework, error) {
	return r.SubmitHomeworkWithText(ctx, homeworkID, studentID, version, "")
}

func (r *HomeworkRepository) SubmitHomeworkWithText(
	ctx context.Context,
	homeworkID, studentID, version int64,
	submissionText string,
) (domain.Homework, error) {
	query := `
	UPDATE public.homeworks
	SET status='submitted',
		submitted_at=CURRENT_TIMESTAMP,
		submission_text=$4,
		version=version+1
	WHERE id=$1 AND student_id=$2 AND version=$3 AND status='pending'
	RETURNING id, student_id, version, title, description, submission_text, due_at, created_at, status, submitted_at, reviewed_at, review_feedback;
	`
	row := r.pool.QueryRow(ctx, query, homeworkID, studentID, version, submissionText)
	var homework domain.Homework
	err := row.Scan(
		&homework.ID, &homework.StudentID, &homework.Version,
		&homework.Title, &homework.Description, &homework.SubmissionText,
		&homework.DueAt, &homework.CreatedAt, &homework.Status,
		&homework.SubmittedAt, &homework.ReviewedAt,
		&homework.ReviewFeedback,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf("submit homework with id='%d': %w", homeworkID, domain.ErrConflict)
		}
		return domain.Homework{}, fmt.Errorf("can't submit homework: %w", err)
	}
	return homework, nil
}

func (r *HomeworkRepository) ReviewHomework(
	ctx context.Context,
	homeworkID, version int64,
) (domain.Homework, error) {
	return r.ReviewHomeworkWithFeedback(ctx, homeworkID, version, "")
}

func (r *HomeworkRepository) ReviewHomeworkWithFeedback(
	ctx context.Context,
	homeworkID, version int64,
	feedback string,
) (domain.Homework, error) {
	query := `
	UPDATE public.homeworks
	SET status='reviewed',
		reviewed_at=CURRENT_TIMESTAMP,
		review_feedback=$3,
		version=version+1
	WHERE id=$1 AND version=$2 AND status='submitted'
	RETURNING id, student_id, version, title, description, submission_text, due_at, created_at, status, submitted_at, reviewed_at, review_feedback;
	`
	row := r.pool.QueryRow(ctx, query, homeworkID, version, feedback)
	var homework domain.Homework
	err := row.Scan(
		&homework.ID,
		&homework.StudentID,
		&homework.Version,
		&homework.Title,
		&homework.Description,
		&homework.SubmissionText,
		&homework.DueAt,
		&homework.CreatedAt,
		&homework.Status,
		&homework.SubmittedAt,
		&homework.ReviewedAt,
		&homework.ReviewFeedback,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf("review homework with id='%d': %w", homeworkID, domain.ErrConflict)
		}
		return domain.Homework{}, fmt.Errorf("can't review homework: %w", err)
	}
	return homework, nil
}

func (r *HomeworkRepository) GetDueHomeworkReminders(
	ctx context.Context,
	now time.Time,
) ([]domain.HomeworkReminder, error) {
	query := `
		SELECT
			h.id,
			h.student_id,
			s.telegram_id,
			s.name,
			h.title,
			h.due_at,
			CASE
				WHEN h.due_at <= $1::timestamptz + INTERVAL '65 minutes' THEN '1h'
				ELSE '24h'
			END AS reminder_type,
			(
				CASE
					WHEN h.due_at <= $1::timestamptz + INTERVAL '65 minutes'
						THEN h.reminder_1h_student_sent_at IS NOT NULL
					ELSE h.reminder_24h_student_sent_at IS NOT NULL
				END
				OR COALESCE(student_retry.stopped_at IS NOT NULL, FALSE)
				OR COALESCE(student_retry.next_attempt_at > $1, FALSE)
			) AS student_sent,
			(
				CASE
					WHEN h.due_at <= $1::timestamptz + INTERVAL '65 minutes'
						THEN h.reminder_1h_tutor_sent_at IS NOT NULL
					ELSE h.reminder_24h_tutor_sent_at IS NOT NULL
				END
				OR COALESCE(tutor_retry.stopped_at IS NOT NULL, FALSE)
				OR COALESCE(tutor_retry.next_attempt_at > $1, FALSE)
			) AS tutor_sent
		FROM public.homeworks h
		JOIN public.students s ON s.id = h.student_id
		LEFT JOIN public.homework_reminder_retries student_retry
			ON student_retry.homework_id = h.id
			AND student_retry.reminder_type = CASE
				WHEN h.due_at <= $1::timestamptz + INTERVAL '65 minutes' THEN '1h'
				ELSE '24h'
			END
			AND student_retry.recipient = 'student'
		LEFT JOIN public.homework_reminder_retries tutor_retry
			ON tutor_retry.homework_id = h.id
			AND tutor_retry.reminder_type = CASE
				WHEN h.due_at <= $1::timestamptz + INTERVAL '65 minutes' THEN '1h'
				ELSE '24h'
			END
			AND tutor_retry.recipient = 'tutor'
		WHERE s.is_active = TRUE
			AND h.status = 'pending'
			AND h.due_at > $1
			AND (
				(
					h.due_at > $1::timestamptz + INTERVAL '65 minutes'
					AND h.due_at <= $1::timestamptz + INTERVAL '24 hours'
					AND (
						(h.reminder_24h_student_sent_at IS NULL AND
							(student_retry.homework_id IS NULL OR
								(student_retry.stopped_at IS NULL AND student_retry.next_attempt_at <= $1)))
						OR
						(h.reminder_24h_tutor_sent_at IS NULL AND
							(tutor_retry.homework_id IS NULL OR
								(tutor_retry.stopped_at IS NULL AND tutor_retry.next_attempt_at <= $1)))
					)
				)
				OR
				(
					h.due_at <= $1::timestamptz + INTERVAL '65 minutes'
					AND (
						(h.reminder_1h_student_sent_at IS NULL AND
							(student_retry.homework_id IS NULL OR
								(student_retry.stopped_at IS NULL AND student_retry.next_attempt_at <= $1)))
						OR
						(h.reminder_1h_tutor_sent_at IS NULL AND
							(tutor_retry.homework_id IS NULL OR
								(tutor_retry.stopped_at IS NULL AND tutor_retry.next_attempt_at <= $1)))
					)
				)
			)
		ORDER BY h.due_at ASC, h.id ASC;
	`

	rows, err := r.pool.Query(ctx, query, now)
	if err != nil {
		return nil, fmt.Errorf("query due homework reminders: %w", err)
	}
	defer rows.Close()

	reminders := make([]domain.HomeworkReminder, 0)
	for rows.Next() {
		var reminder domain.HomeworkReminder
		if err := rows.Scan(
			&reminder.HomeworkID,
			&reminder.StudentID,
			&reminder.StudentTelegramID,
			&reminder.StudentName,
			&reminder.Title,
			&reminder.DueAt,
			&reminder.Type,
			&reminder.StudentSent,
			&reminder.TutorSent,
		); err != nil {
			return nil, fmt.Errorf("scan due homework reminder: %w", err)
		}
		reminders = append(reminders, reminder)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due homework reminders: %w", err)
	}
	return reminders, nil
}


func (r *HomeworkRepository) MarkReminderFailed(
	ctx context.Context,
	homeworkID int64,
	reminderType domain.HomeworkReminderType,
	recipient domain.HomeworkReminderRecipient,
	failedAt time.Time,
	lastError string,
) error {
	if homeworkID <= 0 || failedAt.IsZero() || strings.TrimSpace(lastError) == "" {
		return domain.ErrInvalidArgument
	}
	var query string
	switch {
	case reminderType == domain.HomeworkReminder24Hours && recipient == domain.HomeworkReminderStudent,
		reminderType == domain.HomeworkReminder1Hour && recipient == domain.HomeworkReminderStudent,
		reminderType == domain.HomeworkReminder24Hours && recipient == domain.HomeworkReminderTutor,
		reminderType == domain.HomeworkReminder1Hour && recipient == domain.HomeworkReminderTutor:
		query = `
			INSERT INTO public.homework_reminder_retries (
				homework_id, reminder_type, recipient, attempts,
				next_attempt_at, last_error, updated_at
			)
			VALUES ($1, $2, $3, 1, $4::timestamptz + INTERVAL '1 minute', LEFT($5, 2000), $4)
			ON CONFLICT (homework_id, reminder_type, recipient) DO UPDATE
			SET attempts = homework_reminder_retries.attempts + 1,
				next_attempt_at = CASE
					WHEN homework_reminder_retries.attempts + 1 >= 8 THEN homework_reminder_retries.next_attempt_at
					ELSE $4::timestamptz + make_interval(secs => LEAST(
						3600.0,
						60.0 * POWER(2.0, homework_reminder_retries.attempts::double precision)
					))
				END,
				stopped_at = CASE
					WHEN homework_reminder_retries.attempts + 1 >= 8 THEN $4
					ELSE NULL
				END,
				last_error = LEFT(EXCLUDED.last_error, 2000),
				updated_at = $4;
		`
	default:
		return domain.ErrInvalidArgument
	}
	if _, err := r.pool.Exec(ctx, query, homeworkID, reminderType, recipient, failedAt, lastError); err != nil {
		return fmt.Errorf("record homework reminder failure: %w", err)
	}
	return nil
}

func (r *HomeworkRepository) MarkHomeworkReminderSent(
	ctx context.Context,
	homeworkID int64,
	reminderType domain.HomeworkReminderType,
	recipient domain.HomeworkReminderRecipient,
	sentAt time.Time,
) error {
	var query string
	switch {
	case reminderType == domain.HomeworkReminder24Hours && recipient == domain.HomeworkReminderStudent:
		query = `
			UPDATE public.homeworks
			SET reminder_24h_student_sent_at = $1
			WHERE id = $2 AND status = 'pending' AND reminder_24h_student_sent_at IS NULL;
		`
	case reminderType == domain.HomeworkReminder24Hours && recipient == domain.HomeworkReminderTutor:
		query = `
			UPDATE public.homeworks
			SET reminder_24h_tutor_sent_at = $1
			WHERE id = $2 AND status = 'pending' AND reminder_24h_tutor_sent_at IS NULL;
		`
	case reminderType == domain.HomeworkReminder1Hour && recipient == domain.HomeworkReminderStudent:
		query = `
			UPDATE public.homeworks
			SET reminder_1h_student_sent_at = $1
			WHERE id = $2 AND status = 'pending' AND reminder_1h_student_sent_at IS NULL;
		`
	case reminderType == domain.HomeworkReminder1Hour && recipient == domain.HomeworkReminderTutor:
		query = `
			UPDATE public.homeworks
			SET reminder_1h_tutor_sent_at = $1
			WHERE id = $2 AND status = 'pending' AND reminder_1h_tutor_sent_at IS NULL;
		`
	default:
		return domain.ErrInvalidArgument
	}

	tag, err := r.pool.Exec(ctx, query, sentAt, homeworkID)
	if err != nil {
		return fmt.Errorf("mark homework reminder sent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	if _, err := r.pool.Exec(ctx, `
		DELETE FROM public.homework_reminder_retries
		WHERE homework_id = $1 AND reminder_type = $2 AND recipient = $3;
	`, homeworkID, reminderType, recipient); err != nil {
		return fmt.Errorf("clear homework reminder retry state: %w", err)
	}
	return nil
}


// GetTutorHomeworkStats aggregates homework counters in PostgreSQL instead of
// issuing one query per active student.
func (r *HomeworkRepository) GetTutorHomeworkStats(
	ctx context.Context,
	now time.Time,
) (domain.HomeworkStats, error) {
	const query = `
		SELECT
			COUNT(*) FILTER (WHERE h.status = 'pending'),
			COUNT(*) FILTER (WHERE h.status = 'submitted'),
			COUNT(*) FILTER (WHERE h.status = 'reviewed'),
			COUNT(*) FILTER (
				WHERE h.status = 'pending' AND h.due_at IS NOT NULL AND h.due_at < $1
			)
		FROM public.homeworks h
		JOIN public.students s ON s.id = h.student_id
		WHERE s.is_active = TRUE;
	`
	var stats domain.HomeworkStats
	if err := r.pool.QueryRow(ctx, query, now).Scan(
		&stats.Pending,
		&stats.Submitted,
		&stats.Reviewed,
		&stats.Overdue,
	); err != nil {
		return domain.HomeworkStats{}, fmt.Errorf("query tutor homework statistics: %w", err)
	}
	return stats, nil
}
