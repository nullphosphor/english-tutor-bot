package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) RescheduleLessonHandler(
	ctx context.Context,
lessonService *service.LessonRescheduleService,
	studentService *service.StudentService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle("/reschedule_lesson", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		payload := strings.TrimSpace(c.Message().Payload)
		separator := strings.IndexFunc(payload, unicode.IsSpace)
		if separator < 0 {
			return c.Send("Usage: /reschedule_lesson <lesson ID> <DD-MM-YYYY HH:MM>")
		}

		lessonID, err := strconv.ParseInt(payload[:separator], 10, 64)
		if err != nil || lessonID <= 0 {
			return c.Send("Lesson ID must be a positive number.")
		}
		dateText := strings.TrimSpace(payload[separator:])
		newDateTime, err := time.ParseInLocation("02-01-2006 15:04", dateText, cfg.TimeZone)
		if err != nil {
			return c.Send("Please use the date format DD-MM-YYYY HH:MM.")
		}

		lesson, err := lessonService.RescheduleLesson(ctx, lessonID, newDateTime)
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrNotFound):
				return c.Send("Lesson not found.")
			case errors.Is(err, domain.ErrDuplicateLesson):
				return c.Send("This student already has an active lesson at that time.")
			case errors.Is(err, domain.ErrConflict):
				return c.Send("This lesson has changed. Refresh today's schedule and try again.")
			case errors.Is(err, domain.ErrInvalidArgument):
				return c.Send("Only scheduled lessons can be moved to a future date.")
			default:
				return fmt.Errorf("reschedule lesson command: %w", err)
			}
		}

		b.notifyStudent(
			ctx,
			studentService,
			lesson.StudentID,
			fmt.Sprintf(
				"Your English lesson has been rescheduled by your tutor.\n\nNew date: %s\nPlatform: %s\nMeeting URL: %s",
				lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
				lesson.Platform,
				lesson.URL,
			),
		)

		return c.Send(fmt.Sprintf(
			"Lesson #%d was rescheduled successfully.\n\nNew date: %s\nStudent ID: %d",
			lesson.ID,
			lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
			lesson.StudentID,
		))
	})
}
