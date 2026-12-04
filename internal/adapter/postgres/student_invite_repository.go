package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type StudentInviteRepository struct {
	pool *Pool
}

func NewStudentInviteRepository(pool *Pool) *StudentInviteRepository {
	return &StudentInviteRepository{pool: pool}
}

const inviteColumns = "id, token_hash, student_name, requester_telegram_id, status, expires_at, requested_at, decided_at, created_at"

func (r *StudentInviteRepository) CreateInvite(ctx context.Context, invite domain.StudentInvite) (domain.StudentInvite, error) {
	query := "INSERT INTO public.student_invites (token_hash, student_name, requester_telegram_id, status, expires_at, requested_at, decided_at) " +
		"VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING " + inviteColumns
	created, err := scanStudentInvite(r.pool.QueryRow(ctx, query,
		invite.TokenHash, invite.StudentName, invite.RequesterTelegramID,
		invite.Status, invite.ExpiresAt, invite.RequestedAt, invite.DecidedAt,
	))
	if err != nil {
		var pgError *pgconn.PgError
		if errors.As(err, &pgError) && pgError.Code == "23505" {
			return domain.StudentInvite{}, fmt.Errorf("create invite: %w", domain.ErrAlreadyExists)
		}
		return domain.StudentInvite{}, fmt.Errorf("create invite: %w", err)
	}
	return created, nil
}

func (r *StudentInviteRepository) RequestRegistration(ctx context.Context, tokenHash string, telegramID int64) (domain.StudentInvite, error) {
	query := "UPDATE public.student_invites SET requester_telegram_id=$1, status='pending', requested_at=CURRENT_TIMESTAMP " +
		"WHERE token_hash=$2 AND status='issued' AND expires_at > CURRENT_TIMESTAMP RETURNING " + inviteColumns
	invite, err := scanStudentInvite(r.pool.QueryRow(ctx, query, telegramID, tokenHash))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.StudentInvite{}, fmt.Errorf("invite operation with telegram id='%d': %w", telegramID, domain.ErrInviteUnavailable)
		}
		return domain.StudentInvite{}, fmt.Errorf("scan request registration: %w", err)
	}
	return invite, nil
}

func (r *StudentInviteRepository) GetPendingInvites(ctx context.Context) ([]domain.StudentInvite, error) {
	query := "SELECT " + inviteColumns + " FROM public.student_invites " +
		"WHERE status='pending' ORDER BY requested_at, id"
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query pending invites: %w", err)
	}
	invites, err := collectRows(rows, scanStudentInvite)
	if err != nil {
		return nil, fmt.Errorf("scan invites: %w", err)
	}
	return invites, nil
}

func (r *StudentInviteRepository) ApproveInvite(ctx context.Context, inviteID int64) (domain.Student, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Student{}, fmt.Errorf("start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const selectQuery = "SELECT student_name, requester_telegram_id FROM public.student_invites " +
		"WHERE id=$1 AND status='pending' FOR UPDATE"
	var studentName string
	var requesterTelegramID *int64
	if err := tx.QueryRow(ctx, selectQuery, inviteID).Scan(&studentName, &requesterTelegramID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Student{}, fmt.Errorf("invite operation with invite id='%d': %w", inviteID, domain.ErrInviteUnavailable)
		}
		return domain.Student{}, fmt.Errorf("select student invite: %w", err)
	}
	if requesterTelegramID == nil {
		return domain.Student{}, domain.ErrConflict
	}

	const insertQuery = "INSERT INTO public.students (telegram_id, name) VALUES ($1, $2) " +
		"RETURNING id, telegram_id, name, is_active"
	student, err := scanStudent(tx.QueryRow(ctx, insertQuery, *requesterTelegramID, studentName))
	if err != nil {
		var pgError *pgconn.PgError
		if errors.As(err, &pgError) && pgError.Code == "23505" {
			return domain.Student{}, fmt.Errorf("create student in invite: %w", domain.ErrAlreadyExists)
		}
		return domain.Student{}, fmt.Errorf("create student approve: %w", err)
	}

	const updateQuery = "UPDATE public.student_invites SET status='approved', decided_at=CURRENT_TIMESTAMP " +
		"WHERE id=$1 AND status='pending'"
	cmdTag, err := tx.Exec(ctx, updateQuery, inviteID)
	if err != nil {
		return domain.Student{}, fmt.Errorf("exec invite: %w", err)
	}
	if cmdTag.RowsAffected() != 1 {
		return domain.Student{}, fmt.Errorf("invite with id='%d': %w", inviteID, domain.ErrInviteUnavailable)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Student{}, fmt.Errorf("commit invite: %w", err)
	}
	return student, nil
}

func (r *StudentInviteRepository) RejectInvite(ctx context.Context, inviteID int64) (domain.StudentInvite, error) {
	query := "UPDATE public.student_invites SET status='rejected', decided_at=CURRENT_TIMESTAMP " +
		"WHERE id=$1 AND status='pending' RETURNING " + inviteColumns
	invite, err := scanStudentInvite(r.pool.QueryRow(ctx, query, inviteID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.StudentInvite{}, fmt.Errorf("reject invite with id='%d': %w", inviteID, domain.ErrInviteUnavailable)
		}
		return domain.StudentInvite{}, fmt.Errorf("reject invite: %w", err)
	}
	return invite, nil
}
