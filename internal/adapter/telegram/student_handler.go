package telegram

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	tele "gopkg.in/telebot.v4"
)

func buildStudentListMessage(
	students []domain.Student,
	title, actionLabel, actionCallback string,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	rows := make([]tele.Row, 0, len(students)+1)
	messages := make([]string, 0, len(students))

	for _, student := range students {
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
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)

	if len(students) == 0 {
		return title + "\n\nNo students found.", menu
	}
	return title + "\n\n" + strings.Join(messages, "\n\n"), menu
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
	var builder strings.Builder
	menu := &tele.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))

	fmt.Fprintf(&builder, "My lessons\n\nTotal lessons: %d\n\nUpcoming lessons\n\n", count)
	if len(lessons) == 0 {
		builder.WriteString("You don't have any upcoming lessons")
	}
	for _, lesson := range lessons {
		fmt.Fprintf(
			&builder,
			"Date: %s\nPlatform: %s\nURL: %s\n\n",
			lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
			lesson.Platform,
			lesson.URL,
		)
	}
	return builder.String(), menu
}

func buildStudentsHomeworkMessage(
	students []domain.Student,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(students) == 0 {
		menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
		return "You don't have any students yet.", menu
	}

	rows := make([]tele.Row, 0, len(students)+1)
	messages := make([]string, 0, len(students))
	for _, student := range students {
		rows = append(rows, menu.Row(menu.Data(
			student.Name,
			"student_homework",
			strconv.FormatInt(student.ID, 10),
		)))
		messages = append(messages, fmt.Sprintf(
			"Student ID: %d\nStudent name: %s",
			student.ID,
			student.Name,
		))
	}
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)
	return "Here are your students\n\n" + strings.Join(messages, "\n\n"), menu
}
