package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) RenameStudentHandler(
	ctx context.Context,
	studentService *service.StudentService,
	adminTelegramID int64,
) {
	b.Handle("/rename_student", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		payload := strings.TrimSpace(c.Message().Payload)
		separator := strings.IndexFunc(payload, unicode.IsSpace)
		if separator < 0 {
			return c.Send("Usage: /rename_student <student ID> <new name>")
		}

		studentID, err := strconv.ParseInt(payload[:separator], 10, 64)
		if err != nil || studentID <= 0 {
			return c.Send("Student ID must be a positive number.")
		}
		name := strings.TrimSpace(payload[separator:])
		student, err := studentService.UpdateStudentName(ctx, name, studentID)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidArgument) {
				return c.Send("Student name must contain between 1 and 100 characters.")
			}
			if errors.Is(err, domain.ErrNotFound) {
				return c.Send("Student not found.")
			}
			return fmt.Errorf("rename student: %w", err)
		}
		return c.Send(fmt.Sprintf("Student name updated successfully.\n\nStudent ID: %d\nNew name: %s", student.ID, student.Name))
	})
}

func (b *Bot) SubmitHomeworkAnswerHandler(
	ctx context.Context,
	studentService *service.StudentService,
	homeworkService *service.HomeworkService,
	adminTelegramID int64,
) {
	b.Handle("/submit_answer", func(c tele.Context) error {
		student, err := studentService.GetStudentByTelegramID(ctx, c.Sender().ID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return c.Send("You are not registered. Please contact your tutor.")
			}
			return fmt.Errorf("get student for homework submission: %w", err)
		}
		if !student.IsActive {
			return c.Send("Your account is inactive. Please contact your tutor.")
		}

		payload := strings.TrimSpace(c.Message().Payload)
		separator := strings.IndexFunc(payload, unicode.IsSpace)
		if separator < 0 {
			return c.Send("Usage: /submit_answer <homework ID> <your answer>")
		}
		homeworkID, err := strconv.ParseInt(payload[:separator], 10, 64)
		if err != nil || homeworkID <= 0 {
			return c.Send("Homework ID must be a positive number.")
		}
		answer := strings.TrimSpace(payload[separator:])
		if length := len([]rune(answer)); length < 1 || length > 3500 {
			return c.Send("Your answer must contain between 1 and 3500 characters.")
		}

		homework, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return c.Send("Homework not found.")
			}
			return fmt.Errorf("get homework for submission: %w", err)
		}
		if homework.StudentID != student.ID {
			return c.Send("This homework is not assigned to your account.")
		}
		if homework.Status != domain.HomeworkStatusPending {
			return c.Send("This homework has already been submitted or reviewed.")
		}

		submitted, err := homeworkService.SubmitHomeworkWithText(
			ctx, homework.ID, student.ID, homework.Version, answer,
		)
		if err != nil {
			if errors.Is(err, domain.ErrConflict) {
				return c.Send("This homework has changed. Refresh your homework list and try again.")
			}
			if errors.Is(err, domain.ErrInvalidArgument) {
				return c.Send("Your answer must contain between 1 and 3500 characters.")
			}
			return fmt.Errorf("submit written homework answer: %w", err)
		}

		if _, notifyErr := b.Send(
			tele.ChatID(adminTelegramID),
			fmt.Sprintf(
				"Student %s submitted an answer for homework: %s\n\n%s",
				student.Name, submitted.Title, submitted.SubmissionText,
			),
		); notifyErr != nil {
			return fmt.Errorf("notify tutor about written homework answer: %w", notifyErr)
		}
		return c.Send(fmt.Sprintf("Your answer for \"%s\" was submitted successfully.", submitted.Title))
	})
}
