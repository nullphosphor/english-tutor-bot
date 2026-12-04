package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

const (
	lessonListPageMaxItems = 5
	lessonListPageMaxRunes = 3500
)

func (b *Bot) TodayLessonsHandler(
	ctx context.Context,
	lessonService *service.LessonService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle("/today", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		today, tomorrow := todayPeriod(cfg)
		lessons, err := lessonService.GetLessonsByPeriod(ctx, today, tomorrow)
		if err != nil {
			return fmt.Errorf("get today's lessons: %w", err)
		}
		message, menu := buildLessonsMessage(lessons, cfg)
		return c.Send(message, menu)
	})
}

func (b *Bot) WeekLessonsHandler(
	ctx context.Context,
	lessonService *service.LessonService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle("/week", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		from, to := weekPeriod(cfg)
		lessons, err := lessonService.GetLessonsByPeriod(ctx, from, to)
		if err != nil {
			return fmt.Errorf("get upcoming lessons: %w", err)
		}
		message, menu := buildLessonsMessageAtPage(
			lessons, cfg, 0,
			"Upcoming lessons for the next 7 days:",
			"There are no scheduled lessons in the next 7 days.",
			"week_lessons_page",
		)
		return c.Send(message, menu)
	})
}

func lessonDurationLabel(lesson domain.Lesson, now time.Time) string {
	switch {
	case lesson.StartedAt == nil:
		return "Not started"
	case lesson.FinishedAt != nil:
		return lesson.FinishedAt.Sub(*lesson.StartedAt).Round(time.Second).String()
	default:
		return now.Sub(*lesson.StartedAt).Round(time.Second).String()
	}
}

func buildLessonDetails(cfg config.Config, lesson domain.Lesson) string {
	return fmt.Sprintf(
		"Student ID: %d\nDate: %s\nDuration: %s\nPlatform: %s\nURL: %s\nStatus: %s",
		lesson.StudentID,
		lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
		lessonDurationLabel(lesson, time.Now()),
		lesson.Platform,
		lesson.URL,
		lesson.Status,
	)
}

func splitLessonPages(lessons []domain.Lesson, cfg config.Config) [][]domain.Lesson {
	pages := make([][]domain.Lesson, 0, (len(lessons)+lessonListPageMaxItems-1)/lessonListPageMaxItems)
	var current []domain.Lesson
	currentRunes := 0

	for _, lesson := range lessons {
		detailsRunes := utf8.RuneCountInString(buildLessonDetails(cfg, lesson))
		separatorRunes := 0
		if len(current) > 0 {
			separatorRunes = 2
		}
		if len(current) > 0 && (len(current) >= lessonListPageMaxItems ||
			currentRunes+separatorRunes+detailsRunes > lessonListPageMaxRunes) {
			pages = append(pages, current)
			current = nil
			currentRunes = 0
			separatorRunes = 0
		}
		current = append(current, lesson)
		currentRunes += separatorRunes + detailsRunes
	}
	if len(current) > 0 {
		pages = append(pages, current)
	}
	return pages
}

func buildLessonsMessage(
	lessons []domain.Lesson,
	cfg config.Config,
) (string, *tele.ReplyMarkup) {
	return buildLessonsMessageAtPage(
		lessons, cfg, 0,
		"There are your lessons today:",
		"Enjoy your day off! :) You don't have any lessons today",
		"today_lessons_page",
	)
}

func buildLessonsMessageAtPage(
	lessons []domain.Lesson,
	cfg config.Config,
	page int,
	title, emptyMessage, pageCallback string,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(lessons) == 0 {
		menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
		return emptyMessage, menu
	}

	pages := splitLessonPages(lessons, cfg)
	if page < 0 || page >= len(pages) {
		page = 0
	}
	current := pages[page]
	messages := make([]string, 0, len(current))
	rows := make([]tele.Row, 0, len(current)+2)

	for _, lesson := range current {
		messages = append(messages, buildLessonDetails(cfg, lesson))
		lessonID := strconv.FormatInt(lesson.ID, 10)
		switch lesson.Status {
		case domain.LessonStatusScheduled:
			rows = append(rows, menu.Row(
				menu.Data("Start", "start_confirm", lessonID),
				menu.Data("Cancel", "cancel_confirm", lessonID),
			))
		case domain.LessonStatusInProgress:
			rows = append(rows, menu.Row(
				menu.Data("Finish", "finish_confirm", lessonID),
				menu.Data("Cancel", "cancel_confirm", lessonID),
			))
		}
	}

	if len(pages) > 1 {
		rows = append(rows, addStudentPageNavigation(menu, page, len(pages), pageCallback)...)
	}
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)

	if len(pages) > 1 {
		title = fmt.Sprintf("%s (page %d/%d)", title, page+1, len(pages))
	}
	return title + "\n\n" + strings.Join(messages, "\n\n"), menu
}

func todayPeriod(cfg config.Config) (time.Time, time.Time) {
	now := time.Now().In(cfg.TimeZone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, cfg.TimeZone)
	return today, today.AddDate(0, 0, 1)
}

func weekPeriod(cfg config.Config) (time.Time, time.Time) {
	from, _ := todayPeriod(cfg)
	return from, from.AddDate(0, 0, 7)
}

func (b *Bot) editTodayLessons(
	ctx context.Context,
	c tele.Context,
	lessonService *service.LessonService,
	cfg config.Config,
) error {
	return b.editLessonScheduleAtPage(
		ctx, c, lessonService, cfg, 0,
		today_lessons_page_marker,
		"There are your lessons today:",
		"Enjoy your day off! :) You don't have any lessons today",
		todayPeriod,
	)
}

func (b *Bot) editWeekLessons(
	ctx context.Context,
	c tele.Context,
	lessonService *service.LessonService,
	cfg config.Config,
	page int,
) error {
	return b.editLessonScheduleAtPage(
		ctx, c, lessonService, cfg, page,
		"week_lessons_page",
		"Upcoming lessons for the next 7 days:",
		"There are no scheduled lessons in the next 7 days.",
		weekPeriod,
	)
}

const today_lessons_page_marker = "today_lessons_page"

func (b *Bot) editTodayLessonsAtPage(
	ctx context.Context,
	c tele.Context,
	lessonService *service.LessonService,
	cfg config.Config,
	page int,
) error {
	return b.editLessonScheduleAtPage(
		ctx, c, lessonService, cfg, page,
		today_lessons_page_marker,
		"There are your lessons today:",
		"Enjoy your day off! :) You don't have any lessons today",
		todayPeriod,
	)
}

func (b *Bot) editLessonScheduleAtPage(
	ctx context.Context,
	c tele.Context,
	lessonService *service.LessonService,
	cfg config.Config,
	page int,
	pageCallback string,
	title, emptyMessage string,
	period func(config.Config) (time.Time, time.Time),
) error {
	from, to := period(cfg)
	lessons, err := lessonService.GetLessonsByPeriod(ctx, from, to)
	if err != nil {
		return fmt.Errorf("get lessons: %w", err)
	}
	message, menu := buildLessonsMessageAtPage(lessons, cfg, page, title, emptyMessage, pageCallback)
	return c.Edit(message, menu)
}
