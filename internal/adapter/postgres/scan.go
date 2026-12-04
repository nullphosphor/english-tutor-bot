package postgres

import (
	"github.com/jackc/pgx/v5"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStudent(row rowScanner) (domain.Student, error) {
	var student domain.Student
	err := row.Scan(&student.ID, &student.TelegramID, &student.Name, &student.IsActive)
	return student, err
}

func scanLesson(row rowScanner) (domain.Lesson, error) {
	var lesson domain.Lesson
	err := row.Scan(
		&lesson.ID,
		&lesson.StudentID,
		&lesson.DateTime,
		&lesson.StartedAt,
		&lesson.FinishedAt,
		&lesson.Platform,
		&lesson.URL,
		&lesson.Status,
		&lesson.CreatedAt,
		&lesson.Version,
	)
	return lesson, err
}

func scanHomework(row rowScanner) (domain.Homework, error) {
	var homework domain.Homework
	err := row.Scan(
		&homework.ID,
		&homework.StudentID,
		&homework.Version,
		&homework.Title,
		&homework.Description,
		&homework.DueAt,
		&homework.CreatedAt,
		&homework.Status,
		&homework.SubmittedAt,
		&homework.ReviewedAt,
	)
	return homework, err
}

func scanStudentInvite(row rowScanner) (domain.StudentInvite, error) {
	var invite domain.StudentInvite
	err := row.Scan(
		&invite.ID,
		&invite.TokenHash,
		&invite.StudentName,
		&invite.RequesterTelegramID,
		&invite.Status,
		&invite.ExpiresAt,
		&invite.RequestedAt,
		&invite.DecidedAt,
		&invite.CreatedAt,
	)
	return invite, err
}

func collectRows[T any](rows pgx.Rows, scan func(rowScanner) (T, error)) ([]T, error) {
	defer rows.Close()

	var items []T
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
