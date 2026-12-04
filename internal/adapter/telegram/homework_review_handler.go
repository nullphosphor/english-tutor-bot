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

func (b *Bot) ReviewHomeworkHandler(
	ctx context.Context,
	studentService *service.StudentService,
	homeworkService *service.HomeworkService,
	adminTelegramID int64,
) {
	b.Handle("/review_homework", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		payload := strings.TrimSpace(c.Message().Payload)
		separator := strings.IndexFunc(payload, unicode.IsSpace)
		if separator < 0 {
			return c.Send("Usage: /review_homework <homework ID> <feedback>")
		}

		homeworkID, err := strconv.ParseInt(payload[:separator], 10, 64)
		if err != nil || homeworkID <= 0 {
			return c.Send("Homework ID must be a positive number.")
		}
		feedback := strings.TrimSpace(payload[separator:])
		feedbackLength := len([]rune(feedback))
		if feedbackLength < 1 || feedbackLength > 2000 {
			return c.Send("Feedback must contain between 1 and 2000 characters.")
		}

		homework, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return c.Send("Homework not found.")
			}
			return fmt.Errorf("get homework before review: %w", err)
		}
		if homework.Status != domain.HomeworkStatusSubmitted {
			return c.Send("Only submitted homework can be reviewed.")
		}

		reviewed, err := homeworkService.ReviewHomeworkWithFeedback(
			ctx, homework.ID, homework.Version, feedback,
		)
		if err != nil {
			if errors.Is(err, domain.ErrConflict) {
				return c.Send("This homework has already changed or been reviewed. Refresh the homework list.")
			}
			if errors.Is(err, domain.ErrInvalidArgument) {
				return c.Send("Feedback must contain between 1 and 2000 characters.")
			}
			return fmt.Errorf("review homework with feedback: %w", err)
		}

		b.notifyStudent(
			ctx,
			studentService,
			reviewed.StudentID,
			fmt.Sprintf(
				"Your tutor reviewed your homework: %s\n\nFeedback:\n%s",
				reviewed.Title,
				reviewed.ReviewFeedback,
			),
		)
		return c.Send(fmt.Sprintf(
			"Homework %d was reviewed. Feedback has been saved and is visible in the student's homework list.",
			reviewed.ID,
		))
	})
}
