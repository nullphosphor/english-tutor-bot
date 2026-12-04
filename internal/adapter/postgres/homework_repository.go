package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type HomeworkRepository struct {
	pool *Pool
}

func NewHomeworkRepository(pool *Pool) *HomeworkRepository {
	return &HomeworkRepository{pool: pool}
}

const homeworkColumns = "id, student_id, version, title, description, due_at, created_at, status, submitted_at, reviewed_at"

func (r *HomeworkRepository) CreateHomework(ctx context.Context, homework domain.Homework) (domain.Homework, error) {
	query := "INSERT INTO public.homeworks (student_id, title, description, due_at) " +
		"VALUES ($1, $2, $3, $4) RETURNING " + homeworkColumns
	created, err := scanHomework(r.pool.QueryRow(ctx, query,
		homework.StudentID, homework.Title, homework.Description, homework.DueAt,
	))
	if err != nil {
		return domain.Homework{}, fmt.Errorf("can't create homework: %w", err)
	}
	return created, nil
}

func (r *HomeworkRepository) GetHomeworkByID(ctx context.Context, homeworkID int64) (domain.Homework, error) {
	query := "SELECT " + homeworkColumns + " FROM public.homeworks WHERE id=$1"
	homework, err := scanHomework(r.pool.QueryRow(ctx, query, homeworkID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf("homework with id='%d': %w", homeworkID, domain.ErrNotFound)
		}
		return domain.Homework{}, fmt.Errorf("can't get homework: %w", err)
	}
	return homework, nil
}

func (r *HomeworkRepository) GetHomeworksByStudentID(ctx context.Context, studentID int64) ([]domain.Homework, error) {
	query := "SELECT " + homeworkColumns + " FROM public.homeworks " +
		"WHERE student_id=$1 ORDER BY created_at DESC, id DESC"
	rows, err := r.pool.Query(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("select rows: %w", err)
	}
	homeworks, err := collectRows(rows, scanHomework)
	if err != nil {
		return nil, fmt.Errorf("scan rows: %w", err)
	}
	return homeworks, nil
}

func (r *HomeworkRepository) UpdateHomework(ctx context.Context, homework domain.Homework) (domain.Homework, error) {
	query := "UPDATE public.homeworks SET title=$1, description=$2, due_at=$3, version=version+1 " +
		"WHERE id=$4 AND version=$5 AND status='pending' RETURNING " + homeworkColumns
	updated, err := scanHomework(r.pool.QueryRow(ctx, query,
		homework.Title, homework.Description, homework.DueAt, homework.ID, homework.Version,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf("homework with id='%d': %w", homework.ID, domain.ErrConflict)
		}
		return domain.Homework{}, fmt.Errorf("can't update homework: %w", err)
	}
	return updated, nil
}

func (r *HomeworkRepository) DeleteHomework(ctx context.Context, homeworkID, version int64) error {
	query := "DELETE FROM public.homeworks WHERE id=$1 AND version=$2 AND status='pending'"
	cmdTag, err := r.pool.Exec(ctx, query, homeworkID, version)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("homework with id='%d': %w", homeworkID, domain.ErrConflict)
	}
	return nil
}

func (r *HomeworkRepository) SubmitHomework(ctx context.Context, homeworkID, studentID, version int64) (domain.Homework, error) {
	query := "UPDATE public.homeworks SET status='submitted', submitted_at=CURRENT_TIMESTAMP, version=version+1 " +
		"WHERE id=$1 AND student_id=$2 AND version=$3 AND status='pending' RETURNING " + homeworkColumns
	updated, err := scanHomework(r.pool.QueryRow(ctx, query, homeworkID, studentID, version))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf("submit homework with id='%d': %w", homeworkID, domain.ErrConflict)
		}
		return domain.Homework{}, fmt.Errorf("can't submit homework: %w", err)
	}
	return updated, nil
}

func (r *HomeworkRepository) ReviewHomework(ctx context.Context, homeworkID, version int64) (domain.Homework, error) {
	query := "UPDATE public.homeworks SET status='reviewed', reviewed_at=CURRENT_TIMESTAMP, version=version+1 " +
		"WHERE id=$1 AND version=$2 AND status='submitted' RETURNING " + homeworkColumns
	updated, err := scanHomework(r.pool.QueryRow(ctx, query, homeworkID, version))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Homework{}, fmt.Errorf("review homework with id='%d': %w", homeworkID, domain.ErrConflict)
		}
		return domain.Homework{}, fmt.Errorf("can't review homework: %w", err)
	}
	return updated, nil
}
