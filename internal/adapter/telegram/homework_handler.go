package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	tele "gopkg.in/telebot.v4"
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
	fmt.Fprintf(&builder,
		"Title: %s\nDescription: %s\nDeadline: %s\nStatus: %s",
		hw.Title,
		hw.Description,
		homeworkDeadlineLabel(cfg, hw.DueAt),
		homeworkStatusLabel(hw.Status),
	)
	if submitted := homeworkTimestampLabel(cfg, hw.SubmittedAt); submitted != "" {
		fmt.Fprintf(&builder, "\nSubmitted: %s", submitted)
	}
	if reviewed := homeworkTimestampLabel(cfg, hw.ReviewedAt); reviewed != "" {
		fmt.Fprintf(&builder, "\nReviewed: %s", reviewed)
	}
	return builder.String()
}

func buildStudentHomeworkMessage(
	cfg config.Config,
	homework []domain.Homework,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(homework) == 0 {
		menu.Inline(menu.Row(menu.Data(backButtonText, backCallback)))
		return "You don't have any homework yet.", menu
	}

	messages := make([]string, 0, len(homework))
	rows := make([]tele.Row, 0, len(homework)+1)
	for _, hw := range homework {
		messages = append(messages, buildHomeworkDetails(cfg, hw))
		if hw.Status == "" || hw.Status == domain.HomeworkStatusPending {
			rows = append(rows, menu.Row(menu.Data(
				"Mark as completed",
				"homework_submit",
				strconv.FormatInt(hw.ID, 10),
				strconv.FormatInt(hw.Version, 10),
			)))
		}
	}
	rows = append(rows, menu.Row(menu.Data(backButtonText, backCallback)))
	menu.Inline(rows...)

	return "Here are your homework assignments\n\n" + strings.Join(messages, "\n\n"), menu
}

func buildAdminStudentHomeworkMessage(
	cfg config.Config,
	homework []domain.Homework,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	backButton := menu.Data("Back to students", "manage_homework")
	if len(homework) == 0 {
		menu.Inline(menu.Row(backButton))
		return "This student doesn't have any homework yet.", menu
	}

	messages := make([]string, 0, len(homework))
	rows := make([]tele.Row, 0, len(homework)+1)
	for _, hw := range homework {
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
			rows = append(rows, menu.Row(menu.Data(
				"Confirm review", "homework_review", id, studentID, version,
			)))
		}
	}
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
