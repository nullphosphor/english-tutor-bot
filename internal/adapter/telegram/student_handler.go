package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	tele "gopkg.in/telebot.v4"
)

const studentListPageSize = 8

func studentPageBounds(total, page, pageSize int) (start, end, normalizedPage int) {
	pageCount := (total + pageSize - 1) / pageSize
	if page < 0 || page >= pageCount {
		page = 0
	}
	start = page * pageSize
	end = start + pageSize
	if end > total {
		end = total
	}
	return start, end, page
}

func studentButtonLabel(name string) string {
	runes := []rune(name)
	if len(runes) <= 32 {
		return name
	}
	return string(runes[:29]) + "..."
}

func addStudentPageNavigation(
	menu *tele.ReplyMarkup,
	page, pageCount int,
	callback string,
) []tele.Row {
	var rows []tele.Row
	if page > 0 {
		rows = append(rows, menu.Row(menu.Data("← Previous", callback, strconv.Itoa(page-1))))
	}
	if page+1 < pageCount {
		rows = append(rows, menu.Row(menu.Data("Next →", callback, strconv.Itoa(page+1))))
	}
	return rows
}

func buildStudentListMessage(
	students []domain.Student,
	title, actionLabel, actionCallback string,
) (string, *tele.ReplyMarkup) {
	pageCallback := "students_active_page"
	if actionCallback == "student_activate" {
		pageCallback = "students_inactive_page"
	}
	return buildStudentListMessageAtPage(students, 0, title, actionLabel, actionCallback, pageCallback)
}

func buildStudentListMessageAtPage(
	students []domain.Student,
	page int,
	title, actionLabel, actionCallback, pageCallback string,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(students) == 0 {
		menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
		return title + "\n\nNo students found.", menu
	}

	start, end, page := studentPageBounds(len(students), page, studentListPageSize)
	pageCount := (len(students) + studentListPageSize - 1) / studentListPageSize
	rows := make([]tele.Row, 0, end-start+2)
	messages := make([]string, 0, end-start)

	for _, student := range students[start:end] {
		rows = append(rows, menu.Row(menu.Data(
			actionLabel,
			actionCallback,
			strconv.FormatInt(student.ID, 10),
		)))
		messages = append(messages, fmt.Sprintf(
			"Student ID: %d\nTelegram ID: %d\nStudent name: %s\nActive: %t",
			student.ID,
			student.TelegramID,
			student.Name,
			student.IsActive,
		))
	}
	rows = append(rows, addStudentPageNavigation(menu, page, pageCount, pageCallback)...)
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)

	header := fmt.Sprintf("%s (page %d/%d)", title, page+1, pageCount)
	return header + "\n\n" + strings.Join(messages, "\n\n"), menu
}

func buildStudentsMessage(students []domain.Student) (string, *tele.ReplyMarkup) {
	return buildStudentListMessage(
		students,
		"Here are your active students",
		"Deactivate",
		"student_deactivate",
	)
}

func buildStudentsActivateMessage(students []domain.Student) (string, *tele.ReplyMarkup) {
	return buildStudentListMessage(
		students,
		"Here are your inactive students",
		"Activate",
		"student_activate",
	)
}

func buildStudentLessonsMessage(
	count int64,
	lessons []domain.Lesson,
	cfg config.Config,
) (string, *tele.ReplyMarkup) {
	return buildStudentLessonsMessageAtPage(count, lessons, cfg, 0)
}

func splitStudentLessonPages(lessons []domain.Lesson, cfg config.Config) [][]domain.Lesson {
	pages := make([][]domain.Lesson, 0, (len(lessons)+studentListPageSize-1)/studentListPageSize)
	var current []domain.Lesson
	currentRunes := 0

	for _, lesson := range lessons {
		details := fmt.Sprintf(
			"Date: %s\nPlatform: %s\nURL: %s",
			lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
			lesson.Platform,
			lesson.URL,
		)
		detailsRunes := utf8.RuneCountInString(details)
		separator := 0
		if len(current) > 0 {
			separator = 2
		}
		if len(current) > 0 && (len(current) >= studentListPageSize ||
			currentRunes+separator+detailsRunes > 3500) {
			pages = append(pages, current)
			current = nil
			currentRunes = 0
			separator = 0
		}
		current = append(current, lesson)
		currentRunes += separator + detailsRunes
	}
	if len(current) > 0 {
		pages = append(pages, current)
	}
	return pages
}

func buildStudentLessonsMessageAtPage(
	count int64,
	lessons []domain.Lesson,
	cfg config.Config,
	page int,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(lessons) == 0 {
		menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
		return fmt.Sprintf("My lessons\n\nTotal lessons: %d\n\nUpcoming lessons\n\nYou don't have any upcoming lessons", count), menu
	}

	pages := splitStudentLessonPages(lessons, cfg)
	if page < 0 || page >= len(pages) {
		page = 0
	}
	current := pages[page]
	messages := make([]string, 0, len(current))
	for _, lesson := range current {
		messages = append(messages, fmt.Sprintf(
			"Date: %s\nPlatform: %s\nURL: %s",
			lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
			lesson.Platform,
			lesson.URL,
		))
	}

	rows := make([]tele.Row, 0, 3)
	if len(pages) > 1 {
		rows = append(rows, addStudentPageNavigation(menu, page, len(pages), "student_lessons_page")...)
	}
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)

	pageLabel := ""
	if len(pages) > 1 {
		pageLabel = fmt.Sprintf(" (page %d/%d)", page+1, len(pages))
	}
	message := fmt.Sprintf(
		"My lessons\n\nTotal lessons: %d\n\nUpcoming lessons%s\n\n%s",
		count, pageLabel, strings.Join(messages, "\n\n"),
	)
	return message, menu
}

func buildStudentsHomeworkMessage(students []domain.Student) (string, *tele.ReplyMarkup) {
	return buildStudentsHomeworkMessageAtPage(students, 0)
}

func buildStudentsHomeworkMessageAtPage(
	students []domain.Student,
	page int,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(students) == 0 {
		menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
		return "You don't have any students yet.", menu
	}

	start, end, page := studentPageBounds(len(students), page, studentListPageSize)
	pageCount := (len(students) + studentListPageSize - 1) / studentListPageSize
	rows := make([]tele.Row, 0, end-start+2)
	messages := make([]string, 0, end-start)
	for _, student := range students[start:end] {
		rows = append(rows, menu.Row(menu.Data(
			studentButtonLabel(student.Name),
			"student_homework",
			strconv.FormatInt(student.ID, 10),
		)))
		messages = append(messages, fmt.Sprintf(
			"Student ID: %d\nStudent name: %s",
			student.ID,
			student.Name,
		))
	}
	rows = append(rows, addStudentPageNavigation(menu, page, pageCount, "students_homework_page")...)
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)
	return fmt.Sprintf("Here are your students (page %d/%d)\n\n%s", page+1, pageCount, strings.Join(messages, "\n\n")), menu
}

func buildStudentProgressMessage(lessonCount int64, homeworks []domain.Homework, now time.Time) string {
	pending, submitted, reviewed, overdue := 0, 0, 0, 0
	for _, homework := range homeworks {
		switch homework.Status {
		case "", domain.HomeworkStatusPending:
			pending++
			if homework.DueAt != nil && homework.DueAt.Before(now) {
				overdue++
			}
		case domain.HomeworkStatusSubmitted:
			submitted++
		case domain.HomeworkStatusReviewed:
			reviewed++
		}
	}

	return fmt.Sprintf(
		"My progress\n\nLessons in your record: %d\n\n"+
			"Homework assignments: %d\nWaiting to be completed: %d\nSubmitted for review: %d\nReviewed by tutor: %d\nOverdue: %d",
		lessonCount,
		len(homeworks),
		pending,
		submitted,
		reviewed,
		overdue,
	)
}
