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
