package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type LessonRepository struct {
	pool *Pool
}

func NewLessonRepository(pool *Pool) *LessonRepository {
	return &LessonRepository{
		pool: pool,
	}
}

func (r *LessonRepository) CreateLesson(
	ctx context.Context,
	lesson domain.Lesson,
) (domain.Lesson, error) {
	query := `
		INSERT INTO public.lessons (student_id, date_time,
		meeting_app, meeting_url)
		VALUES ($1, $2, $3, $4)
		RETURNING id, student_id, date_time, started_at, finished_at,
		meeting_app, meeting_url, status, created_at, version;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		lesson.StudentID,
		lesson.DateTime,
		lesson.Platform,
		lesson.URL,
	)

	var lessonDomain domain.Lesson
	err := row.Scan(
		&lessonDomain.ID,
		&lessonDomain.StudentID,
		&lessonDomain.DateTime,
		&lessonDomain.StartedAt,
		&lessonDomain.FinishedAt,
		&lessonDomain.Platform,
		&lessonDomain.URL,
		&lessonDomain.Status,
		&lessonDomain.CreatedAt,
		&lessonDomain.Version,
	)

	pgError := &pgconn.PgError{}
	if err != nil {
		if errors.As(err, &pgError) {
			if pgError.Code == "23505" &&
				pgError.ConstraintName == "lessons_active_student_datetime_uidx" {
				return domain.Lesson{}, fmt.Errorf("pgx query: %w", domain.ErrDuplicateLesson)
			}
		}
		return domain.Lesson{}, fmt.Errorf("can't create lesson: %w", err)
	}

	return lessonDomain, nil
}

func (r *LessonRepository) GetLessonByID(
	ctx context.Context,
	id int64,
) (domain.Lesson, error) {
	query := `
		SELECT id, student_id, date_time, started_at, finished_at, 
		meeting_app, meeting_url, status, created_at, version 
		FROM public.lessons
		WHERE id=$1	
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		id,
	)

	var lessonDomain domain.Lesson
	err := row.Scan(
		&lessonDomain.ID,
		&lessonDomain.StudentID,
		&lessonDomain.DateTime,
		&lessonDomain.StartedAt,
		&lessonDomain.FinishedAt,
		&lessonDomain.Platform,
		&lessonDomain.URL,
		&lessonDomain.Status,
		&lessonDomain.CreatedAt,
		&lessonDomain.Version,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Lesson{}, fmt.Errorf(
				"lesson with id='%d': %w",
				id, domain.ErrNotFound,
			)
		}
		return domain.Lesson{}, fmt.Errorf("can't get lesson by id: %w", err)
	}

	return lessonDomain, nil
}

func (r *LessonRepository) GetLessonsByPeriod(
	ctx context.Context,
	from, to time.Time,
) ([]domain.Lesson, error) {
	query := `
		SELECT id, student_id, date_time, started_at, finished_at,
		meeting_app, meeting_url, status, created_at, version
		FROM public.lessons
		WHERE date_time >= $1 AND date_time < $2
		ORDER BY date_time ASC, id ASC;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		from,
		to,
	)
	if err != nil {
		return []domain.Lesson{}, fmt.Errorf("select lessons: %w", err)
	}
	defer rows.Close()

	var lessonDomains []domain.Lesson
	for rows.Next() {
		var lessonDomain domain.Lesson
		err := rows.Scan(
			&lessonDomain.ID,
			&lessonDomain.StudentID,
			&lessonDomain.DateTime,
			&lessonDomain.StartedAt,
			&lessonDomain.FinishedAt,
			&lessonDomain.Platform,
			&lessonDomain.URL,
			&lessonDomain.Status,
			&lessonDomain.CreatedAt,
			&lessonDomain.Version,
		)
		if err != nil {
			return []domain.Lesson{}, fmt.Errorf("scan lessons: %w", err)
		}

		lessonDomains = append(lessonDomains, lessonDomain)
	}

	if err := rows.Err(); err != nil {
		return []domain.Lesson{}, fmt.Errorf("rows err: %w", err)
	}

	return lessonDomains, nil
}

func (r *LessonRepository) GetStudentLessonsByPeriod(
	ctx context.Context,
	studentID int64,
	from, to time.Time,
) ([]domain.Lesson, error) {
	query := `
		SELECT id, student_id, date_time, started_at, finished_at,
		meeting_app, meeting_url, status, created_at, version
		FROM public.lessons
		WHERE student_id=$1 AND date_time >= $2 AND date_time < $3
		ORDER BY date_time ASC, id ASC;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		studentID,
		from,
		to,
	)
	if err != nil {
		return []domain.Lesson{}, fmt.Errorf("select lessons: %w", err)
	}
	defer rows.Close()

	var lessonsDomains []domain.Lesson
	for rows.Next() {
		var lessonDomain domain.Lesson
		err := rows.Scan(
			&lessonDomain.ID,
			&lessonDomain.StudentID,
			&lessonDomain.DateTime,
			&lessonDomain.StartedAt,
			&lessonDomain.FinishedAt,
			&lessonDomain.Platform,
			&lessonDomain.URL,
			&lessonDomain.Status,
			&lessonDomain.CreatedAt,
			&lessonDomain.Version,
		)
		if err != nil {
			return []domain.Lesson{}, fmt.Errorf("scan lessons: %w", err)
		}

		lessonsDomains = append(lessonsDomains, lessonDomain)
	}

	if err := rows.Err(); err != nil {
		return []domain.Lesson{}, fmt.Errorf("rows err: %w", err)
	}

	return lessonsDomains, nil
}

func (r *LessonRepository) CountStudentLessons(
	ctx context.Context,
	studentID int64,
) (int64, error) {
	query := `
	SELECT COUNT(*)
	FROM public.lessons
	WHERE student_id=$1 AND status IN ('scheduled', 'in_progress', 'completed');
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		studentID,
	)

	var count int64
	err := row.Scan(
		&count,
	)
	if err != nil {
		return 0, fmt.Errorf("scan count student lessons: %w", err)
	}

	return count, nil
}

func (r *LessonRepository) GetUpcomingStudentLessons(
	ctx context.Context,
	studentID int64,
	now time.Time,
) ([]domain.Lesson, error) {
	query := `
	SELECT id, student_id, date_time, started_at, finished_at,
	meeting_app, meeting_url, status, created_at, version
	FROM public.lessons
	WHERE student_id=$1 AND (status='scheduled' AND date_time > $2)
	ORDER BY date_time ASC, id ASC;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		studentID,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("select lessons: %w", err)
	}
	defer rows.Close()

	var lessonsDomains []domain.Lesson
	for rows.Next() {
		var lessonDomain domain.Lesson
		err := rows.Scan(
			&lessonDomain.ID,
			&lessonDomain.StudentID,
			&lessonDomain.DateTime,
			&lessonDomain.StartedAt,
			&lessonDomain.FinishedAt,
			&lessonDomain.Platform,
			&lessonDomain.URL,
			&lessonDomain.Status,
			&lessonDomain.CreatedAt,
			&lessonDomain.Version,
		)
		if err != nil {
			return []domain.Lesson{}, fmt.Errorf("scan lessons: %w", err)
		}

		lessonsDomains = append(lessonsDomains, lessonDomain)
	}

	if err := rows.Err(); err != nil {
		return []domain.Lesson{}, fmt.Errorf("rows err: %w", err)
	}

	return lessonsDomains, nil
}

func (r *LessonRepository) UpdateLesson(
	ctx context.Context,
	lesson domain.Lesson,
) (domain.Lesson, error) {
	query := `
		UPDATE public.lessons
		SET	started_at=$1, finished_at=$2, status=$3, version=version+1
		WHERE id=$4 AND version=$5
		RETURNING id, student_id, date_time, started_at, finished_at,
		meeting_app, meeting_url, status, created_at, version;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		lesson.StartedAt,
		lesson.FinishedAt,
		lesson.Status,
		lesson.ID,
		lesson.Version,
	)

	var lessonDomain domain.Lesson
	err := row.Scan(
		&lessonDomain.ID,
		&lessonDomain.StudentID,
		&lessonDomain.DateTime,
		&lessonDomain.StartedAt,
		&lessonDomain.FinishedAt,
		&lessonDomain.Platform,
		&lessonDomain.URL,
		&lessonDomain.Status,
		&lessonDomain.CreatedAt,
		&lessonDomain.Version,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Lesson{}, fmt.Errorf(
				"lesson with id=%d concurrently accessed:: %w",
				lesson.ID,
				domain.ErrConflict,
			)
		}
		return domain.Lesson{}, fmt.Errorf("can't update lesson: %w", err)
	}

	return lessonDomain, nil
}

func (r *LessonRepository) GetDueReminders(
	ctx context.Context,
	now time.Time,
) ([]domain.LessonReminder, error) {
	query := `
		SELECT
			l.id,
			l.student_id,
			s.telegram_id,
			s.name,
			l.date_time,
			l.meeting_app,
			l.meeting_url,
			CASE
				WHEN l.date_time <= $1::timestamptz + INTERVAL '65 minutes' THEN '1h'
				ELSE '24h'
			END AS reminder_type,
			(
				CASE
					WHEN l.date_time <= $1::timestamptz + INTERVAL '65 minutes'
						THEN l.reminder_1h_student_sent_at IS NOT NULL
					ELSE l.reminder_24h_student_sent_at IS NOT NULL
				END
				OR COALESCE(student_retry.stopped_at IS NOT NULL, FALSE)
				OR COALESCE(student_retry.next_attempt_at > $1, FALSE)
			) AS student_sent,
			(
				CASE
					WHEN l.date_time <= $1::timestamptz + INTERVAL '65 minutes'
						THEN l.reminder_1h_tutor_sent_at IS NOT NULL
					ELSE l.reminder_24h_tutor_sent_at IS NOT NULL
				END
				OR COALESCE(tutor_retry.stopped_at IS NOT NULL, FALSE)
				OR COALESCE(tutor_retry.next_attempt_at > $1, FALSE)
			) AS tutor_sent
		FROM public.lessons l
		JOIN public.students s ON s.id = l.student_id
		LEFT JOIN public.lesson_reminder_retries student_retry
			ON student_retry.lesson_id = l.id
			AND student_retry.reminder_type = CASE
				WHEN l.date_time <= $1::timestamptz + INTERVAL '65 minutes' THEN '1h'
				ELSE '24h'
			END
			AND student_retry.recipient = 'student'
		LEFT JOIN public.lesson_reminder_retries tutor_retry
			ON tutor_retry.lesson_id = l.id
			AND tutor_retry.reminder_type = CASE
				WHEN l.date_time <= $1::timestamptz + INTERVAL '65 minutes' THEN '1h'
				ELSE '24h'
			END
			AND tutor_retry.recipient = 'tutor'
		WHERE s.is_active = TRUE
			AND l.status = 'scheduled'
			AND (
				(
					l.date_time > $1::timestamptz + INTERVAL '65 minutes'
					AND l.date_time <= $1::timestamptz + INTERVAL '24 hours'
					AND (
						(l.reminder_24h_student_sent_at IS NULL AND
							(student_retry.lesson_id IS NULL OR
								(student_retry.stopped_at IS NULL AND student_retry.next_attempt_at <= $1)))
						OR
						(l.reminder_24h_tutor_sent_at IS NULL AND
							(tutor_retry.lesson_id IS NULL OR
								(tutor_retry.stopped_at IS NULL AND tutor_retry.next_attempt_at <= $1)))
					)
				)
				OR
				(
					l.date_time > $1::timestamptz
					AND l.date_time <= $1::timestamptz + INTERVAL '65 minutes'
					AND (
						(l.reminder_1h_student_sent_at IS NULL AND
							(student_retry.lesson_id IS NULL OR
								(student_retry.stopped_at IS NULL AND student_retry.next_attempt_at <= $1)))
						OR
						(l.reminder_1h_tutor_sent_at IS NULL AND
							(tutor_retry.lesson_id IS NULL OR
								(tutor_retry.stopped_at IS NULL AND tutor_retry.next_attempt_at <= $1)))
					)
				)
			)
		ORDER BY l.date_time ASC, l.id ASC;
	`

	rows, err := r.pool.Query(ctx, query, now)
	if err != nil {
		return nil, fmt.Errorf("query due lesson reminders: %w", err)
	}
	defer rows.Close()

	reminders := make([]domain.LessonReminder, 0)
	for rows.Next() {
		var reminder domain.LessonReminder
		if err := rows.Scan(
			&reminder.LessonID,
			&reminder.StudentID,
			&reminder.StudentTelegramID,
			&reminder.StudentName,
			&reminder.DateTime,
			&reminder.Platform,
			&reminder.URL,
			&reminder.Type,
			&reminder.StudentSent,
			&reminder.TutorSent,
		); err != nil {
			return nil, fmt.Errorf("scan due lesson reminder: %w", err)
		}
		reminders = append(reminders, reminder)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due lesson reminders: %w", err)
	}
	return reminders, nil
}


func (r *LessonRepository) MarkReminderFailed(
	ctx context.Context,
	lessonID int64,
	reminderType domain.LessonReminderType,
	recipient domain.LessonReminderRecipient,
	failedAt time.Time,
	lastError string,
) error {
	if lessonID <= 0 || failedAt.IsZero() || strings.TrimSpace(lastError) == "" {
		return domain.ErrInvalidArgument
	}
	var query string
	switch {
	case reminderType == domain.LessonReminder24Hours && recipient == domain.LessonReminderStudent,
		reminderType == domain.LessonReminder1Hour && recipient == domain.LessonReminderStudent,
		reminderType == domain.LessonReminder24Hours && recipient == domain.LessonReminderTutor,
		reminderType == domain.LessonReminder1Hour && recipient == domain.LessonReminderTutor:
		query = `
			INSERT INTO public.lesson_reminder_retries (
				lesson_id, reminder_type, recipient, attempts,
				next_attempt_at, last_error, updated_at
			)
			VALUES ($1, $2, $3, 1, $4::timestamptz + INTERVAL '1 minute', LEFT($5, 2000), $4)
			ON CONFLICT (lesson_id, reminder_type, recipient) DO UPDATE
			SET attempts = lesson_reminder_retries.attempts + 1,
				next_attempt_at = CASE
					WHEN lesson_reminder_retries.attempts + 1 >= 8 THEN lesson_reminder_retries.next_attempt_at
					ELSE $4::timestamptz + make_interval(secs => LEAST(
						3600.0,
						60.0 * POWER(2.0, lesson_reminder_retries.attempts::double precision)
					))
				END,
				stopped_at = CASE
					WHEN lesson_reminder_retries.attempts + 1 >= 8 THEN $4
					ELSE NULL
				END,
				last_error = LEFT(EXCLUDED.last_error, 2000),
				updated_at = $4;
		`
	default:
		return domain.ErrInvalidArgument
	}
	if _, err := r.pool.Exec(ctx, query, lessonID, reminderType, recipient, failedAt, lastError); err != nil {
		return fmt.Errorf("record lesson reminder failure: %w", err)
	}
	return nil
}

func (r *LessonRepository) MarkReminderSent(
	ctx context.Context,
	lessonID int64,
	reminderType domain.LessonReminderType,
	recipient domain.LessonReminderRecipient,
	sentAt time.Time,
) error {
	var query string
	switch {
	case reminderType == domain.LessonReminder24Hours && recipient == domain.LessonReminderStudent:
		query = `
			UPDATE public.lessons
			SET reminder_24h_student_sent_at = $1
			WHERE id = $2 AND status = 'scheduled' AND reminder_24h_student_sent_at IS NULL;
		`
	case reminderType == domain.LessonReminder24Hours && recipient == domain.LessonReminderTutor:
		query = `
			UPDATE public.lessons
			SET reminder_24h_tutor_sent_at = $1
			WHERE id = $2 AND status = 'scheduled' AND reminder_24h_tutor_sent_at IS NULL;
		`
	case reminderType == domain.LessonReminder1Hour && recipient == domain.LessonReminderStudent:
		query = `
			UPDATE public.lessons
			SET reminder_1h_student_sent_at = $1
			WHERE id = $2 AND status = 'scheduled' AND reminder_1h_student_sent_at IS NULL;
		`
	case reminderType == domain.LessonReminder1Hour && recipient == domain.LessonReminderTutor:
		query = `
			UPDATE public.lessons
			SET reminder_1h_tutor_sent_at = $1
			WHERE id = $2 AND status = 'scheduled' AND reminder_1h_tutor_sent_at IS NULL;
		`
	default:
		return domain.ErrInvalidArgument
	}

	tag, err := r.pool.Exec(ctx, query, sentAt, lessonID)
	if err != nil {
		return fmt.Errorf("mark lesson reminder sent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrConflict
	}
	if _, err := r.pool.Exec(ctx, `
		DELETE FROM public.lesson_reminder_retries
		WHERE lesson_id = $1 AND reminder_type = $2 AND recipient = $3;
	`, lessonID, reminderType, recipient); err != nil {
		return fmt.Errorf("clear lesson reminder retry state: %w", err)
	}
	return nil
}

func (r *LessonRepository) RescheduleLesson(
	ctx context.Context,
	lesson domain.Lesson,
) (domain.Lesson, error) {
	query := `
	WITH updated AS (
		UPDATE public.lessons
		SET date_time = $1,
			version = version + 1,
			reminder_24h_student_sent_at = NULL,
			reminder_24h_tutor_sent_at = NULL,
			reminder_1h_student_sent_at = NULL,
			reminder_1h_tutor_sent_at = NULL
		WHERE id = $2 AND version = $3 AND status = 'scheduled'
		RETURNING id, student_id, date_time, started_at, finished_at,
			meeting_app, meeting_url, status, created_at, version
	),
	cleared AS (
		DELETE FROM public.lesson_reminder_retries r
		USING updated u
		WHERE r.lesson_id = u.id
		RETURNING r.lesson_id
	)
	SELECT id, student_id, date_time, started_at, finished_at,
		meeting_app, meeting_url, status, created_at, version
	FROM updated;
	`

	var updated domain.Lesson
	err := r.pool.QueryRow(
		ctx,
		query,
		lesson.DateTime,
		lesson.ID,
		lesson.Version,
	).Scan(
		&updated.ID,
		&updated.StudentID,
		&updated.DateTime,
		&updated.StartedAt,
		&updated.FinishedAt,
		&updated.Platform,
		&updated.URL,
		&updated.Status,
		&updated.CreatedAt,
		&updated.Version,
	)
	if err != nil {
		pgError := &pgconn.PgError{}
		if errors.As(err, &pgError) &&
			pgError.Code == "23505" &&
			pgError.ConstraintName == "lessons_active_student_datetime_uidx" {
			return domain.Lesson{}, fmt.Errorf("reschedule lesson: %w", domain.ErrDuplicateLesson)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Lesson{}, fmt.Errorf("reschedule lesson with id=%d: %w", lesson.ID, domain.ErrConflict)
		}
		return domain.Lesson{}, fmt.Errorf("reschedule lesson: %w", err)
	}
	return updated, nil
}

