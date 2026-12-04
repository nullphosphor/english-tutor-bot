package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) TodayLessonsHandler(
	ctx context.Context,
	lessonService *service.LessonService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle("/today", func(c tele.Context) error {
		id := c.Sender().ID

		if id != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		lessons, err := getTodayLessons(ctx, lessonService, cfg, time.Now())
		if err != nil {
			return fmt.Errorf("get lessons: %w", err)
		}

		msg, menu := buildLessonsMessage(lessons, cfg)

		return c.Send(msg, menu)
	})
}

func timeZone(cfg config.Config) *time.Location {
	if cfg.TimeZone == nil {
		return time.UTC
	}
	return cfg.TimeZone
}

func getTodayLessons(ctx context.Context, lessonService *service.LessonService, cfg config.Config, now time.Time) ([]domain.Lesson, error) {
	location := timeZone(cfg)
	local := now.In(location)
	from := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	return lessonService.GetLessonsByPeriod(ctx, from, from.AddDate(0, 0, 1))
}

func editTodayLessons(ctx context.Context, c tele.Context, lessonService *service.LessonService, cfg config.Config) error {
	lessons, err := getTodayLessons(ctx, lessonService, cfg, time.Now())
	if err != nil {
		return fmt.Errorf("get lessons: %w", err)
	}
	message, menu := buildLessonsMessage(lessons, cfg)
	return c.Edit(message, menu)
}

func buildLessonsMessage(
	lessons []domain.Lesson,
	cfg config.Config,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}

	mainMenuBtn := menu.Data("Back to main menu", "main_menu")
	result := make([]string, 0, len(lessons))
	lessonRows := make([]tele.Row, 0, len(lessons))
	for _, lesson := range lessons {
		start := lesson.StartedAt
		finish := lesson.FinishedAt

		var duration time.Duration
		var durationText string = "Not started"

		if start != nil && finish != nil {
			duration = finish.Sub(*start)
			durationText = duration.String()
		} else if start != nil && finish == nil {
			now := time.Now()
			duration = now.Sub(*start)
			durationText = duration.String()
		}

		lesson.DateTime = lesson.DateTime.In(timeZone(cfg))

		switch lesson.Status {
		case domain.LessonStatusScheduled:
			id := lesson.ID
			lessonID := strconv.FormatInt(id, 10)

			startBtn := menu.Data("Start", "start_confirm", lessonID)
			cancelBtn := menu.Data("Cancel", "cancel_confirm", lessonID)

			row := menu.Row(
				startBtn, cancelBtn,
			)

			lessonRows = append(lessonRows, row)
		case domain.LessonStatusInProgress:
			id := lesson.ID
			lessonID := strconv.FormatInt(id, 10)

			finishBtn := menu.Data("Finish", "finish_confirm", lessonID)
			cancelBtn := menu.Data("Cancel", "cancel_confirm", lessonID)

			row := menu.Row(
				finishBtn, cancelBtn,
			)

			lessonRows = append(lessonRows, row)
		}
		msg := fmt.Sprintf(

			"Student ID: %d\n"+
				"Date: %s\n"+
				"Duration: %s\n"+
				"Platform: %s\n"+
				"URL: %s\n"+
				"Status: %s\n",
			lesson.StudentID,
			lesson.DateTime.Format("02-01-2006 15:04"),
			durationText,
			lesson.Platform,
			lesson.URL,
			lesson.Status,
		)
		result = append(result, msg)
	}
	lessonRows = append(lessonRows, menu.Row(mainMenuBtn))

	response := []string{"There are your lessons today:\n"}
	response = append(response, result...)
	message := strings.Join(response, "\n")

	menu.Inline(
		lessonRows...,
	)

	if len(lessons) == 0 {
		return "Enjoy your day off! :) You don't have any lessons today", menu
	}

	return message, menu
}
