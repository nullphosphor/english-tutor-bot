package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"unicode"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) SubmitHomeworkAnswerHandler(
	ctx context.Context,
	studentService *service.StudentService,
	homeworkService *service.HomeworkService,
	adminTelegramID int64,
) {
	b.Handle("/submit_homework", func(c tele.Context) error {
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
			return c.Send("Usage: /submit_homework <homework ID> <your written answer>")
		}
		homeworkID, err := strconv.ParseInt(payload[:separator], 10, 64)
		if err != nil || homeworkID <= 0 {
			return c.Send("Homework ID must be a positive number.")
		}
		answer := strings.TrimSpace(payload[separator:])
		if length := len([]rune(answer)); length < 1 || length > 3500 {
			return c.Send("Your answer must contain between 1 and 3500 characters.")
		}

		current, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return c.Send("Homework not found.")
			}
			return fmt.Errorf("get homework before submission: %w", err)
		}
		if current.StudentID != student.ID {
			return c.Send("Homework not found.")
		}
		if current.Status != domain.HomeworkStatusPending {
			return c.Send("This homework has already been submitted or reviewed.")
		}

		submitted, err := homeworkService.SubmitHomeworkWithText(
			ctx, homeworkID, student.ID, current.Version, answer,
		)
		if err != nil {
			if errors.Is(err, domain.ErrConflict) {
				return c.Send("This homework has changed. Open your homework list and try again.")
			}
			if errors.Is(err, domain.ErrInvalidArgument) {
				return c.Send("Your answer must contain between 1 and 3500 characters.")
			}
			return fmt.Errorf("submit written homework answer: %w", err)
		}

		menu := &tele.ReplyMarkup{}
		menu.Inline(menu.Row(menu.Data(
			"View answer",
			"homework_view_answer",
			strconv.FormatInt(submitted.ID, 10),
			strconv.FormatInt(submitted.StudentID, 10),
			strconv.FormatInt(submitted.Version, 10),
		)))
		if _, notifyErr := b.Send(
			tele.ChatID(adminTelegramID),
			fmt.Sprintf("Student %s submitted a written answer for homework: %s", student.Name, submitted.Title),
			menu,
		); notifyErr != nil {
			log.Printf("notify tutor about written homework answer %d: %v", submitted.ID, notifyErr)
		}

		return c.Send("Your written answer was submitted successfully. Your tutor has been notified.")
	})
}
