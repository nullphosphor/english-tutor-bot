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

const (
	homeworkPageMaxRunes = 3800
	homeworkPageMaxItems = 8
)

func homeworkStatusLabel(status domain.HomeworkStatus) string {
	switch status {
	case "", domain.HomeworkStatusPending:
		return "Not completed"
	case domain.HomeworkStatusSubmitted:
		return "Submitted — awaiting tutor review"
	case domain.HomeworkStatusReviewed:
		return "Reviewed by tutor"
	default:
		return "Unknown status"
	}
}

func homeworkTimestampLabel(cfg config.Config, value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.In(cfg.TimeZone).Format("02-01-2006 15:04")
}

func homeworkDeadlineLabel(cfg config.Config, value *time.Time) string {
	if value == nil {
		return "Not specified"
	}
	return homeworkTimestampLabel(cfg, value)
}

func buildHomeworkDetails(cfg config.Config, hw domain.Homework) string {
	var builder strings.Builder
	status := homeworkStatusLabel(hw.Status)
	if (hw.Status == "" || hw.Status == domain.HomeworkStatusPending) &&
		hw.DueAt != nil && hw.DueAt.Before(time.Now()) {
		status = "Overdue — not completed"
	}
	fmt.Fprintf(&builder,
		"Homework ID: %d\nTitle: %s\nDescription: %s\nDeadline: %s\nStatus: %s",
		hw.ID,
		hw.Title,
		hw.Description,
		homeworkDeadlineLabel(cfg, hw.DueAt),
		status,
	)
	if submitted := homeworkTimestampLabel(cfg, hw.SubmittedAt); submitted != "" {
		fmt.Fprintf(&builder, "\nSubmitted: %s", submitted)
	}
	if reviewed := homeworkTimestampLabel(cfg, hw.ReviewedAt); reviewed != "" {
		fmt.Fprintf(&builder, "\nReviewed: %s", reviewed)
	}
	return builder.String()
}

func splitHomeworkPages(cfg config.Config, homework []domain.Homework) [][]domain.Homework {
	const header = "Here are your homework assignments\n\n"
	pages := make([][]domain.Homework, 0, (len(homework)+homeworkPageMaxItems-1)/homeworkPageMaxItems)
	var current []domain.Homework
	currentRunes := utf8.RuneCountInString(header)

	for _, hw := range homework {
		detailsRunes := utf8.RuneCountInString(buildHomeworkDetails(cfg, hw))
		separatorRunes := 0
		if len(current) > 0 {
			separatorRunes = 2
		}
		if len(current) > 0 && (len(current) >= homeworkPageMaxItems ||
			currentRunes+separatorRunes+detailsRunes > homeworkPageMaxRunes) {
			pages = append(pages, current)
			current = nil
			currentRunes = utf8.RuneCountInString(header)
			separatorRunes = 0
		}

		current = append(current, hw)
		currentRunes += separatorRunes + detailsRunes
	}
	if len(current) > 0 {
		pages = append(pages, current)
	}
	return pages
}

func normalizeHomeworkPage(page, pageCount int) int {
	if page < 0 || page >= pageCount {
		return 0
	}
	return page
}

func addHomeworkPageNavigation(
	menu *tele.ReplyMarkup,
	page, pageCount int,
	callback string,
	extra ...string,
) []tele.Row {
	if pageCount <= 1 {
		return nil
	}

	var rows []tele.Row
	if page > 0 {
		args := append(append([]string(nil), extra...), strconv.Itoa(page-1))
		rows = append(rows, menu.Row(menu.Data("← Previous", callback, args...)))
	}
	if page+1 < pageCount {
		args := append(append([]string(nil), extra...), strconv.Itoa(page+1))
		rows = append(rows, menu.Row(menu.Data("Next →", callback, args...)))
	}
	return rows
}

func buildStudentHomeworkMessage(
	cfg config.Config,
	homework []domain.Homework,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	return buildStudentHomeworkMessageAtPage(cfg, homework, 0, backButtonText, backCallback)
}

func buildStudentHomeworkMessageAtPage(
	cfg config.Config,
	homework []domain.Homework,
	page int,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(homework) == 0 {
		menu.Inline(menu.Row(menu.Data(backButtonText, backCallback)))
		return "You don't have any homework yet.", menu
	}

	pages := splitHomeworkPages(cfg, homework)
	page = normalizeHomeworkPage(page, len(pages))
	current := pages[page]
	messages := make([]string, 0, len(current))
	rows := make([]tele.Row, 0, len(current)+2)
	for _, hw := range current {
		messages = append(messages, buildHomeworkDetails(cfg, hw))
		homeworkID := strconv.FormatInt(hw.ID, 10)
		if hw.Status == "" || hw.Status == domain.HomeworkStatusPending {
			rows = append(rows, menu.Row(
				menu.Data("Write answer", "homework_submit_text", homeworkID),
				menu.Data("Mark completed", "homework_submit", homeworkID, strconv.FormatInt(hw.Version, 10)),
			))
		} else if hw.Status == domain.HomeworkStatusReviewed && strings.TrimSpace(hw.ReviewFeedback) != "" {
			rows = append(rows, menu.Row(menu.Data("View tutor feedback", "homework_view_feedback", homeworkID)))
		}
	}
	rows = append(rows, addHomeworkPageNavigation(menu, page, len(pages), "homework_page")...)
	rows = append(rows, menu.Row(menu.Data(backButtonText, backCallback)))
	menu.Inline(rows...)

	return "Here are your homework assignments\n\n" + strings.Join(messages, "\n\n"), menu
}

func buildAdminStudentHomeworkMessage(
	cfg config.Config,
	homework []domain.Homework,
) (string, *tele.ReplyMarkup) {
	return buildAdminStudentHomeworkMessageAtPage(cfg, homework, 0)
}

func buildAdminStudentHomeworkMessageAtPage(
	cfg config.Config,
	homework []domain.Homework,
	page int,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	backButton := menu.Data("Back to students", "manage_homework")
	if len(homework) == 0 {
		menu.Inline(menu.Row(backButton))
		return "This student doesn't have any homework yet.", menu
	}

	pages := splitHomeworkPages(cfg, homework)
	page = normalizeHomeworkPage(page, len(pages))
	current := pages[page]
	messages := make([]string, 0, len(current))
	rows := make([]tele.Row, 0, len(current)+2)
	for _, hw := range current {
		messages = append(messages, buildHomeworkDetails(cfg, hw))

		id := strconv.FormatInt(hw.ID, 10)
		studentID := strconv.FormatInt(hw.StudentID, 10)
		version := strconv.FormatInt(hw.Version, 10)
		switch hw.Status {
		case "", domain.HomeworkStatusPending:
			rows = append(rows, menu.Row(
				menu.Data("Edit", "homework_edit", id, studentID, version),
				menu.Data("Delete", "homework_delete", id, studentID, version),
			))
		case domain.HomeworkStatusSubmitted:
			rows = append(rows, menu.Row(
				menu.Data("View answer", "homework_view_answer", id, studentID, version),
				menu.Data("Confirm review", "homework_review", id, studentID, version),
			))
		}
	}
	rows = append(rows, addHomeworkPageNavigation(
		menu, page, len(pages), "admin_homework_page",
		strconv.FormatInt(current[0].StudentID, 10),
	)...)
	rows = append(rows, menu.Row(backButton))
	menu.Inline(rows...)

	return "Here are your homework assignments\n\n" + strings.Join(messages, "\n\n"), menu
}

func buildAdminHomeworkEditMenu(
	cfg config.Config,
	state HomeworkCreationState,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("Change title", "homework_edit_title")),
		menu.Row(menu.Data("Change description", "homework_edit_description")),
		menu.Row(menu.Data("Change deadline", "homework_edit_due")),
		menu.Row(menu.Data("Review changes", "homework_review_changes")),
		menu.Row(menu.Data("Cancel", "homework_cancel")),
	)

	message := fmt.Sprintf(
		"Edit homework\n\nTitle: %s\nDescription: %s\nDeadline: %s",
		state.Title,
		state.Description,
		homeworkDeadlineLabel(cfg, state.DueAt),
	)
	return message, menu
}

func buildHomeworkSubmissionMessage(homework domain.Homework) (string, *tele.ReplyMarkup) {
	answer := homework.SubmissionText
	if answer == "" {
		answer = "No written answer was provided. The student marked this assignment as completed."
	}
	menu := &tele.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data(
		"Back to student's homework",
		"student_homework",
		strconv.FormatInt(homework.StudentID, 10),
	)))
	return fmt.Sprintf(
		"Student's answer\n\nHomework: %s\n\n%s",
		homework.Title,
		answer,
	), menu
}

func buildHomeworkFeedbackMessage(homework domain.Homework) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	menu.Inline(menu.Row(menu.Data("Back to my homework", "my_homework")))
	return fmt.Sprintf(
		"Tutor feedback for: %s\n\n%s",
		homework.Title,
		homework.ReviewFeedback,
	), menu
}
